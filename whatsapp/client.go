package whatsapp

import (
	"context"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func initializeWhatsApp() (*whatsmeow.Client, *sqlstore.Container, error) {
	return initializeWhatsAppAt("file:whatsapp.db?_foreign_keys=on")
}

func initializeWhatsAppAt(databaseURI string) (*whatsmeow.Client, *sqlstore.Container, error) {
	ctx := context.Background()

	container, err := sqlstore.New(
		ctx,
		"sqlite3",
		databaseURI,
		waLog.Noop,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("database initialization failed: %w", err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		container.Close()
		return nil, nil, fmt.Errorf("device initialization failed: %w", err)
	}

	client := whatsmeow.NewClient(deviceStore, waLog.Noop)
	return client, container, nil
}

func handleQRChannel(qrChannel <-chan whatsmeow.QRChannelItem) {
	for item := range qrChannel {
		switch item.Event {
		case "code":
			fmt.Println("\nScan this QR code using WhatsApp:")
			qrterminal.GenerateHalfBlock(item.Code, qrterminal.L, os.Stdout)
			fmt.Println("QR expires after:", item.Timeout)

		case "success":
			fmt.Println("WhatsApp pairing successful!")
			return

		case "timeout":
			fmt.Println("QR pairing timed out.")
			return

		case "error":
			fmt.Println("QR pairing error:", item.Error)
			return

		case "err-unexpected-state":
			fmt.Println("Unexpected WhatsApp connection state.")
			return

		case "err-client-outdated":
			fmt.Println("WhatsApp client is outdated.")
			return

		case "err-scanned-without-multidevice":
			fmt.Println("The scanned account does not support multi-device pairing.")
			return

		default:
			fmt.Println("Other QR event:", item.Event)
		}
	}

	fmt.Println("QR channel closed.")
}

func connectWhatsApp(
	ctx context.Context,
	client *whatsmeow.Client,
) (<-chan whatsmeow.QRChannelItem, error) {

	// 1. Prepare the QR event channel before connecting.
	qrChannel, err := client.GetQRChannel(ctx)
	if err != nil {
		return nil, fmt.Errorf("QR channel initialization failed: %w", err)
	}

	// 2. Establish the WhatsApp connection.
	if err := client.ConnectContext(ctx); err != nil {
		return nil, fmt.Errorf("WhatsApp connection failed: %w", err)
	}

	// 3. Return the channel that will receive QR events.
	return qrChannel, nil
}

func closeWhatsApp(
	client *whatsmeow.Client,
	container *sqlstore.Container,
) error {

	if client != nil {
		client.Disconnect()
	}

	if container != nil {
		if err := container.Close(); err != nil {
			return fmt.Errorf("database shutdown failed: %w", err)
		}
	}

	return nil
}

func registerWhatsAppEvents(client *whatsmeow.Client) {
	client.AddEventHandler(func(evt interface{}) {
		switch event := evt.(type) {
		case *events.Connected:
			fmt.Println("WhatsApp connected!")

		case *events.Disconnected:
			fmt.Println("WhatsApp disconnected.")

		case *events.LoggedOut:
			fmt.Println("WhatsApp logged out.")

		case *events.PairSuccess:
			fmt.Println("WhatsApp pairing successful!")

		case *events.StreamError:
			fmt.Println("WhatsApp stream error:", event)
		}
	})
}

func uploadMedia(
	ctx context.Context,
	client *whatsmeow.Client,
	filePath string,
	mediaType whatsmeow.MediaType,
) (whatsmeow.UploadResponse, error) {

	data, err := os.ReadFile(filePath)
	if err != nil {
		return whatsmeow.UploadResponse{}, fmt.Errorf("failed to read media file: %w", err)
	}

	response, err := client.Upload(ctx, data, mediaType)
	if err != nil {
		return whatsmeow.UploadResponse{}, fmt.Errorf("media upload failed: %w", err)
	}

	return response, nil
}

func buildAudioStickerMessage(
	stickerUpload whatsmeow.UploadResponse,
	audioUpload whatsmeow.UploadResponse,
	durationSeconds uint32,
) *waE2E.Message {

	now := time.Now().Unix()

	// Audio attachment metadata.
	audioMessage := &waE2E.AudioMessage{
		URL:               stringPtr(audioUpload.URL),
		Mimetype:          stringPtr("audio/ogg; codecs=opus"),
		FileSHA256:        audioUpload.FileSHA256,
		FileLength:        uint64Ptr(audioUpload.FileLength),
		Seconds:           uint32Ptr(durationSeconds),
		PTT:               boolPtr(false),
		MediaKey:          audioUpload.MediaKey,
		FileEncSHA256:     audioUpload.FileEncSHA256,
		DirectPath:        stringPtr(audioUpload.DirectPath),
		MediaKeyTimestamp: int64Ptr(now),
	}

	// Sticker attachment metadata, including embedded audio.
	stickerMessage := &waE2E.StickerMessage{
		URL:               stringPtr(stickerUpload.URL),
		FileSHA256:        stickerUpload.FileSHA256,
		FileEncSHA256:     stickerUpload.FileEncSHA256,
		MediaKey:          stickerUpload.MediaKey,
		Mimetype:          stringPtr("image/webp"),
		Height:            uint32Ptr(512),
		Width:             uint32Ptr(512),
		DirectPath:        stringPtr(stickerUpload.DirectPath),
		FileLength:        uint64Ptr(stickerUpload.FileLength),
		MediaKeyTimestamp: int64Ptr(now),
		IsAnimated:        boolPtr(true),
		Emojis:            stringPtr("🔊"),

		Audio: &waE2E.StickerMessage_AudioMessage{
			AudioMessage: audioMessage,
		},
	}

	// Wrap StickerMessage inside FutureProofMessage.
	innerMessage := &waE2E.Message{
		StickerMessage: stickerMessage,
	}

	return &waE2E.Message{
		AudioStickerMessage: &waE2E.FutureProofMessage{
			Message: innerMessage,
		},
	}
}

func sendAudioSticker(
	ctx context.Context,
	client *whatsmeow.Client,
	recipient types.JID,
	stickerPath string,
	audioPath string,
	durationSeconds uint32,
) error {

	// Upload the sticker artwork.
	stickerUpload, err := uploadMedia(
		ctx,
		client,
		stickerPath,
		whatsmeow.MediaImage,
	)
	if err != nil {
		return fmt.Errorf("sticker upload failed: %w", err)
	}

	// Upload the audio.
	audioUpload, err := uploadMedia(
		ctx,
		client,
		audioPath,
		whatsmeow.MediaAudio,
	)
	if err != nil {
		return fmt.Errorf("audio upload failed: %w", err)
	}

	// Construct the nested audio-sticker message.
	message := buildAudioStickerMessage(
		stickerUpload,
		audioUpload,
		durationSeconds,
	)

	// Send the message.
	_, err = client.SendMessage(ctx, recipient, message)
	if err != nil {
		return fmt.Errorf("audio sticker send failed: %w", err)
	}

	fmt.Println("Audio sticker sent successfully!")
	return nil
}

func stringPtr(value string) *string {
	return &value
}

func uint32Ptr(value uint32) *uint32 {
	return &value
}

func uint64Ptr(value uint64) *uint64 {
	return &value
}

func int64Ptr(value int64) *int64 {
	return &value
}

func boolPtr(value bool) *bool {
	return &value
}
func parseRecipient(phone string) (types.JID, error) {
	phone = strings.TrimSpace(phone)
	phone = strings.TrimPrefix(phone, "+")

	if phone == "" {
		return types.JID{}, fmt.Errorf("phone number cannot be empty")
	}

	for _, char := range phone {
		if char < '0' || char > '9' {
			return types.JID{}, fmt.Errorf(
				"phone number must contain digits only, with optional leading +",
			)
		}
	}

	return types.NewJID(phone, types.DefaultUserServer), nil
}

func RunWhatsAppConnection() error {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	client, container, err := initializeWhatsApp()
	if err != nil {
		return err
	}
	defer closeWhatsApp(client, container)

	registerWhatsAppEvents(client)

	// An existing device ID means a session was previously paired.
	if client.Store.ID != nil {
		fmt.Println("Existing WhatsApp session found.")
		fmt.Println("Connecting...")

		if err := client.ConnectContext(ctx); err != nil {
			return fmt.Errorf("connection failed: %w", err)
		}
	} else {
		fmt.Println("No paired device found.")
		fmt.Println("Preparing QR pairing...")

		qrChannel, err := connectWhatsApp(ctx, client)
		if err != nil {
			return err
		}

		go handleQRChannel(qrChannel)
	}

	fmt.Println("WhatsApp connection running.")
	fmt.Println("Press Ctrl+C to disconnect.")

	<-ctx.Done()

	fmt.Println("\nShutting down WhatsApp connection...")
	return nil
}
func validateAudioSize(audioPath string) error {
	info, err := os.Stat(audioPath)
	if err != nil {
		return fmt.Errorf("failed to inspect audio file: %w", err)
	}

	if info.Size() > 950_000 {
		return fmt.Errorf("audio file exceeds the 950 KB WhatsApp limit")
	}

	return nil
}
func RunWhatsAppSend(
	phone string,
	stickerPath string,
	audioPath string,
	duration uint32,
) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	recipient, err := parseRecipient(phone)
	if err != nil {
		return err
	}

	if duration == 0 || duration > 10 {
		return fmt.Errorf("duration must be between 1 and 10 seconds")
	}

	stickerInfo, err := os.Stat(stickerPath)
	if err != nil {
		return fmt.Errorf("sticker file unavailable: %w", err)
	}
	if stickerInfo.IsDir() {
		return fmt.Errorf("sticker path must be a file")
	}

	audioInfo, err := os.Stat(audioPath)
	if err != nil {
		return fmt.Errorf("audio file unavailable: %w", err)
	}
	if audioInfo.IsDir() {
		return fmt.Errorf("audio path must be a file")
	}

	if err := validateAudioSize(audioPath); err != nil {
		return fmt.Errorf("audio validation failed: %w", err)
	}

	client, container, err := initializeWhatsApp()
	if err != nil {
		return err
	}
	defer closeWhatsApp(client, container)

	if client.Store.ID == nil {
		return fmt.Errorf("WhatsApp is not paired; run 'go run . connect' first")
	}

	fmt.Println("Connecting to WhatsApp...")

	if err := client.ConnectContext(ctx); err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}

	// Wait until the connection is established.
	for !client.IsConnected() {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timed out waiting for WhatsApp connection")
		case <-time.After(250 * time.Millisecond):
		}
	}

	fmt.Println("Connected. Sending audio sticker...")

	return sendAudioSticker(
		ctx,
		client,
		recipient,
		stickerPath,
		audioPath,
		duration,
	)
}
