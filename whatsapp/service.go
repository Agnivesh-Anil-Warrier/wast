package whatsapp

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
)

type EventCallback func(name string, data interface{})

type Service struct {
	ctx       context.Context
	client    *whatsmeow.Client
	container *sqlstore.Container
	emit      EventCallback

	mu        sync.Mutex
	connected bool
	closed    bool
}

func NewService(ctx context.Context, databasePath string, emit EventCallback) (*Service, error) {
	absolutePath, err := filepath.Abs(databasePath)
	if err != nil {
		return nil, fmt.Errorf("invalid WhatsApp database path: %w", err)
	}

	databaseURI := "file:" + filepath.ToSlash(absolutePath) + "?_foreign_keys=on"

	client, container, err := initializeWhatsAppAt(databaseURI)
	if err != nil {
		return nil, err
	}

	service := &Service{
		ctx:       ctx,
		client:    client,
		container: container,
		emit:      emit,
	}

	client.AddEventHandler(func(evt interface{}) {
		switch event := evt.(type) {
		case *events.Connected:
			service.mu.Lock()
			service.connected = true
			service.mu.Unlock()
			service.emitEvent("whatsapp:status", "connected")

		case *events.Disconnected:
			service.mu.Lock()
			service.connected = false
			service.mu.Unlock()
			service.emitEvent("whatsapp:status", "disconnected")

		case *events.LoggedOut:
			service.mu.Lock()
			service.connected = false
			service.mu.Unlock()
			service.emitEvent("whatsapp:status", "logged-out")

		case *events.PairSuccess:
			service.emitEvent("whatsapp:status", "paired")

		case *events.StreamError:
			service.emitEvent("whatsapp:error", fmt.Sprint(event))
		}
	})

	return service, nil
}

func (s *Service) emitEvent(name string, data interface{}) {
	if s.emit != nil {
		s.emit(name, data)
	}
}

func (s *Service) Connect() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return fmt.Errorf("WhatsApp service is closed")
	}

	if s.client.IsConnected() {
		return nil
	}

	s.emitEvent("whatsapp:status", "connecting")

	if s.client.Store.ID != nil {
		if err := s.client.ConnectContext(s.ctx); err != nil {
			s.emitEvent("whatsapp:error", err.Error())
			return fmt.Errorf("WhatsApp connection failed: %w", err)
		}

		return nil
	}

	qrChannel, err := s.client.GetQRChannel(s.ctx)
	if err != nil {
		return fmt.Errorf("QR channel initialization failed: %w", err)
	}

	if err := s.client.ConnectContext(s.ctx); err != nil {
		return fmt.Errorf("WhatsApp connection failed: %w", err)
	}

	s.emitEvent("whatsapp:status", "waiting-for-qr")

	go s.handleQRChannel(qrChannel)

	return nil
}

func (s *Service) handleQRChannel(qrChannel <-chan whatsmeow.QRChannelItem) {
	for {
		select {
		case <-s.ctx.Done():
			return

		case item, ok := <-qrChannel:
			if !ok {
				return
			}

			switch item.Event {
			case "code":
				s.emitEvent("whatsapp:qr", map[string]interface{}{
					"code":    item.Code,
					"timeout": item.Timeout.String(),
				})

			case "success":
				s.emitEvent("whatsapp:status", "paired")

			case "timeout":
				s.emitEvent("whatsapp:status", "qr-expired")

			case "error", "err-unexpected-state",
				"err-client-outdated", "err-scanned-without-multidevice":
				s.emitEvent("whatsapp:error", item.Error)
				return
			}
		}
	}
}

func (s *Service) Status() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return "closed"
	}

	if s.client.IsConnected() {
		return "connected"
	}

	if s.client.Store.ID == nil {
		return "not-paired"
	}

	return "disconnected"
}

func (s *Service) SendAudioSticker(
	phone string,
	stickerPath string,
	audioPath string,
	duration uint32,
) error {
	if duration == 0 || duration > 10 {
		return fmt.Errorf("duration must be between 1 and 10 seconds")
	}

	recipient, err := parseRecipient(phone)
	if err != nil {
		return err
	}

	if strings.TrimSpace(stickerPath) == "" || strings.TrimSpace(audioPath) == "" {
		return fmt.Errorf("sticker and audio paths are required")
	}

	if err := validateAudioSize(audioPath); err != nil {
		return fmt.Errorf("audio validation failed: %w", err)
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return fmt.Errorf("WhatsApp service is closed")
	}

	client := s.client
	connected := client.IsConnected()
	s.mu.Unlock()

	if !connected {
		return fmt.Errorf("WhatsApp is not connected")
	}

	s.emitEvent("whatsapp:status", "sending")

	err = sendAudioSticker(
		s.ctx,
		client,
		recipient,
		stickerPath,
		audioPath,
		duration,
	)

	if err != nil {
		s.emitEvent("whatsapp:error", err.Error())
		return err
	}

	s.emitEvent("whatsapp:status", "connected")
	s.emitEvent("whatsapp:sent", "Audio sticker sent successfully")

	return nil
}

func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	s.closed = true

	return closeWhatsApp(s.client, s.container)
}
