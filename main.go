package main

import (
	"audio-sticker-studio/whatsapp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

type WebPChunk struct {
	FourCC string
	Data   []byte
}
type StickerMetadata struct {
	StickerPackID        string   `json:"sticker-pack-id"`
	StickerPackName      string   `json:"sticker-pack-name"`
	StickerPackPublisher string   `json:"sticker-pack-publisher"`
	Emojis               []string `json:"emojis"`
	SoundSHA256          string   `json:"sound-sha256,omitempty"`
}

func readWebPChunks(data []byte) ([]WebPChunk, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("file is too small to be a WebP container")
	}

	if string(data[0:4]) != "RIFF" {
		return nil, fmt.Errorf("missing RIFF header")
	}

	if string(data[8:12]) != "WEBP" {
		return nil, fmt.Errorf("missing WEBP identifier")
	}

	var chunks []WebPChunk
	offset := 12

	for offset+8 <= len(data) {
		fourCC := string(data[offset : offset+4])

		size := binary.LittleEndian.Uint32(
			data[offset+4 : offset+8],
		)

		dataStart := offset + 8
		dataEnd := dataStart + int(size)

		if dataEnd > len(data) {
			return nil, fmt.Errorf(
				"truncated WebP chunk: %s",
				fourCC,
			)
		}

		chunk := WebPChunk{
			FourCC: fourCC,
			Data:   data[dataStart:dataEnd],
		}

		chunks = append(chunks, chunk)

		// RIFF chunks with odd-sized data have one padding byte.
		offset = dataEnd + int(size%2)
	}

	if offset != len(data) {
		return nil, fmt.Errorf("invalid trailing WebP data")
	}

	return chunks, nil
}
func makeWebPChunk(fourCC string, data []byte) ([]byte, error) {
	if len(fourCC) != 4 {
		return nil, fmt.Errorf("FourCC must be exactly 4 characters")
	}

	if uint64(len(data)) > uint64(^uint32(0)) {
		return nil, fmt.Errorf("chunk is too large")
	}

	header := make([]byte, 8)

	copy(header[0:4], fourCC)

	binary.LittleEndian.PutUint32(
		header[4:8],
		uint32(len(data)),
	)

	chunk := append(header, data...)

	// RIFF requires padding when the data length is odd.
	if len(data)%2 != 0 {
		chunk = append(chunk, 0)
	}

	return chunk, nil
}
func rebuildWebP(chunks []WebPChunk) ([]byte, error) {
	var body []byte

	for _, chunk := range chunks {
		encoded, err := makeWebPChunk(chunk.FourCC, chunk.Data)
		if err != nil {
			return nil, err
		}

		body = append(body, encoded...)
	}

	// RIFF size = 4 bytes for "WEBP" + all chunk bytes.
	riffSize := 4 + len(body)

	if uint64(riffSize) > uint64(^uint32(0)) {
		return nil, fmt.Errorf("WebP file is too large")
	}

	header := make([]byte, 12)

	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], uint32(riffSize))
	copy(header[8:12], "WEBP")

	result := append(header, body...)

	return result, nil
}

func buildVP8XChunk(width, height uint32) ([]byte, error) {
	if width == 0 || height == 0 ||
		width > 16384 || height > 16384 {
		return nil, fmt.Errorf("invalid WebP dimensions")
	}

	data := make([]byte, 10)

	// EXIF metadata flag: bit 3.
	data[0] = 0x08

	// Canvas width minus one: 24-bit little-endian.
	w := width - 1
	data[4] = byte(w)
	data[5] = byte(w >> 8)
	data[6] = byte(w >> 16)

	// Canvas height minus one: 24-bit little-endian.
	h := height - 1
	data[7] = byte(h)
	data[8] = byte(h >> 8)
	data[9] = byte(h >> 16)

	return makeWebPChunk("VP8X", data)
}
func injectWhatsAppEXIF(
	original []byte,
	exif []byte,
	width uint32,
	height uint32,
) ([]byte, error) {

	chunks, err := readWebPChunks(original)
	if err != nil {
		return nil, err
	}

	vp8x, err := buildVP8XChunk(width, height)
	if err != nil {
		return nil, err
	}

	// Start with the new VP8X chunk.
	var newChunks [][]byte
	newChunks = append(newChunks, vp8x)

	// Preserve the original image data.
	for _, chunk := range chunks {
		if chunk.FourCC == "VP8X" || chunk.FourCC == "EXIF" {
			continue
		}

		encoded, err := makeWebPChunk(chunk.FourCC, chunk.Data)
		if err != nil {
			return nil, err
		}

		newChunks = append(newChunks, encoded)
	}

	// Add the EXIF metadata chunk.
	exifChunk, err := makeWebPChunk("EXIF", exif)
	if err != nil {
		return nil, err
	}

	newChunks = append(newChunks, exifChunk)

	// Assemble the WebP body.
	var body []byte
	for _, chunk := range newChunks {
		body = append(body, chunk...)
	}

	riffSize := 4 + len(body)

	if uint64(riffSize) > uint64(^uint32(0)) {
		return nil, fmt.Errorf("WebP file is too large")
	}

	header := make([]byte, 12)
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], uint32(riffSize))
	copy(header[8:12], "WEBP")

	return append(header, body...), nil
}

func makeSingleFrameAnimatedWebP(
	original []byte,
	width, height uint32,
	durationMs uint32,
) ([]byte, error) {
	chunks, err := readWebPChunks(original)
	if err != nil {
		return nil, err
	}

	var imageChunks []WebPChunk
	var exifData []byte

	for _, chunk := range chunks {
		switch chunk.FourCC {
		case "VP8 ", "VP8L", "ALPH":
			imageChunks = append(imageChunks, chunk)
		case "EXIF":
			exifData = chunk.Data
		}
	}

	if len(imageChunks) == 0 {
		return nil, fmt.Errorf("no image frame found")
	}

	if len(exifData) == 0 {
		return nil, fmt.Errorf("no EXIF metadata found")
	}

	vp8xBytes, err := buildVP8XChunk(width, height)
	if err != nil {
		return nil, err
	}

	vp8xChunks, err := readWebPChunks(
		append([]byte("RIFF\x00\x00\x00\x00WEBP"), vp8xBytes...),
	)
	if err != nil {
		return nil, err
	}

	vp8xData := vp8xChunks[0].Data
	vp8xData[0] |= 0x02 // Animation flag

	// ANIM: transparent background, infinite loop.
	animData := make([]byte, 6)

	// ANMF frame header.
	frameData := make([]byte, 16)

	// Frame width and height are stored as value minus one.
	write24(frameData[6:9], width-1)
	write24(frameData[9:12], height-1)
	write24(frameData[12:15], durationMs)

	// Append the image chunks inside the frame.
	for _, chunk := range imageChunks {
		encoded, err := makeWebPChunk(chunk.FourCC, chunk.Data)
		if err != nil {
			return nil, err
		}
		frameData = append(frameData, encoded...)
	}

	outputChunks := []WebPChunk{
		{FourCC: "VP8X", Data: vp8xData},
		{FourCC: "ANIM", Data: animData},
		{FourCC: "ANMF", Data: frameData},
		{FourCC: "EXIF", Data: exifData},
	}

	return rebuildWebP(outputChunks)
}

func injectEXIFIntoAnimatedWebP(original []byte, exif []byte) ([]byte, error) {
	chunks, err := readWebPChunks(original)
	if err != nil {
		return nil, err
	}

	vp8xFound := false
	animFound := false

	for i := range chunks {
		switch chunks[i].FourCC {
		case "VP8X":
			if len(chunks[i].Data) < 10 {
				return nil, fmt.Errorf("invalid VP8X chunk")
			}

			// Preserve animation and other flags; enable EXIF.
			chunks[i].Data[0] |= 0x08
			vp8xFound = true

		case "ANIM":
			animFound = true

		case "EXIF":
			// Remove any old EXIF chunk.
			chunks[i].FourCC = ""
		}
	}

	if !vp8xFound {
		return nil, fmt.Errorf("animated WebP has no VP8X chunk")
	}

	if !animFound {
		return nil, fmt.Errorf("WebP does not contain animation")
	}

	// Remove old EXIF chunks.
	filtered := make([]WebPChunk, 0, len(chunks)+1)
	for _, chunk := range chunks {
		if chunk.FourCC != "" {
			filtered = append(filtered, chunk)
		}
	}

	// Add EXIF after the image data.
	filtered = append(filtered, WebPChunk{
		FourCC: "EXIF",
		Data:   exif,
	})

	return rebuildWebP(filtered)
}

func write24(destination []byte, value uint32) {
	destination[0] = byte(value)
	destination[1] = byte(value >> 8)
	destination[2] = byte(value >> 16)
}
func testEXIFInjection() {
	original, err := os.ReadFile(".\\test-media\\sticker.webp")
	if err != nil {
		fmt.Println("Could not read original:", err)
		return
	}

	metadata := StickerMetadata{
		StickerPackID:        "audio-sticker-studio",
		StickerPackName:      "Audio Sticker Studio",
		StickerPackPublisher: "Local User",
		Emojis:               []string{"🔊"},
		SoundSHA256:          "example-audio-hash",
	}

	exif, err := buildWhatsAppEXIF(metadata)
	if err != nil {
		fmt.Println("Could not build EXIF:", err)
		return
	}

	result, err := injectWhatsAppEXIF(
		original,
		exif,
		512,
		512,
	)
	if err != nil {
		fmt.Println("EXIF injection failed:", err)
		return
	}

	err = os.WriteFile(
		".\\test-media\\sticker-with-exif.webp",
		result,
		0644,
	)
	if err != nil {
		fmt.Println("Could not save result:", err)
		return
	}

	fmt.Println("Original size:", len(original))
	fmt.Println("Modified size:", len(result))
	fmt.Println("EXIF injection successful!")
}

const maxAudioBytes int64 = 950_000
const maxDuration = 10.0

func calculateAudioHash(filePath string) (string, error) {
	audioBytes, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(audioBytes)

	return base64.StdEncoding.EncodeToString(hash[:]), nil
}
func createStickerMetadata(audioPath string) (StickerMetadata, error) {
	audioHash, err := calculateAudioHash(audioPath)
	if err != nil {
		return StickerMetadata{}, err
	}

	metadata := StickerMetadata{
		StickerPackID:        "audio-sticker-studio",
		StickerPackName:      "Maximillion",
		StickerPackPublisher: "Crawford",
		Emojis:               []string{"🔊"},
		SoundSHA256:          audioHash,
	}

	return metadata, nil
}

func transcodeAudio(inputPath, outputPath string, start, duration float64) error {
	args := []string{
		"-y",
		"-i", inputPath,
		"-ss", strconv.FormatFloat(start, 'f', 3, 64),
		"-t", strconv.FormatFloat(duration, 'f', 3, 64),
		"-vn",
		"-map", "0:a:0",
		"-ac", "1",
		"-ar", "48000",
		"-c:a", "libopus",
		"-b:a", "24k",
		"-f", "ogg",
		outputPath,
	}

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func transcodeImage(inputPath, outputPath string) error {
	args := []string{
		"-y",
		"-i", inputPath,
		"-frames:v", "1",
		"-vf", "scale=512:512:force_original_aspect_ratio=decrease,pad=512:512:(ow-iw)/2:(oh-ih)/2:color=0x00000000",
		"-c:v", "libwebp",
		"-quality", "80",
		"-compression_level", "6",
		"-f", "webp",
		outputPath,
	}

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func validateAudioSize(filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	size := info.Size()

	fmt.Printf("Audio file size: %d bytes\n", size)

	if size > maxAudioBytes {
		return fmt.Errorf(
			"audio file exceeds the %d-byte limit",
			maxAudioBytes,
		)
	}

	return nil
}

func buildWhatsAppEXIF(metadata StickerMetadata) ([]byte, error) {
	// Convert metadata into JSON.
	jsonData, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}

	// Create the 26-byte TIFF header.
	tiff := make([]byte, 26)

	// TIFF byte order: big-endian.
	copy(tiff[0:2], "MM")

	// TIFF magic number: 42.
	binary.BigEndian.PutUint16(tiff[2:4], 42)

	// Offset to the first Image File Directory (IFD).
	binary.BigEndian.PutUint32(tiff[4:8], 8)

	// Number of IFD entries.
	binary.BigEndian.PutUint16(tiff[8:10], 1)

	// Custom WhatsApp metadata tag: 0x5741 ("WA").
	binary.BigEndian.PutUint16(tiff[10:12], 0x5741)

	// Data type: UNDEFINED (7).
	binary.BigEndian.PutUint16(tiff[12:14], 7)

	// Length of the JSON data.
	binary.BigEndian.PutUint32(
		tiff[14:18],
		uint32(len(jsonData)),
	)

	// Offset to JSON data, measured from the beginning of TIFF.
	binary.BigEndian.PutUint32(tiff[18:22], 26)

	// No next IFD.
	binary.BigEndian.PutUint32(tiff[22:26], 0)

	// Append JSON after the TIFF header.
	result := append(tiff, jsonData...)

	return result, nil
}

func testImageConversion() {
	err := transcodeImage(
		".\\test-media\\sample.jpg",
		".\\test-media\\sticker.webp",
	)

	if err != nil {
		fmt.Println("Image conversion failed:", err)
		return
	}

	fmt.Println("Image conversion completed.")
}
func testWebPReader() {
	data, err := os.ReadFile(".\\test-media\\sticker.webp")
	if err != nil {
		fmt.Println("Could not read WebP:", err)
		return
	}

	chunks, err := readWebPChunks(data)
	if err != nil {
		fmt.Println("WebP parsing failed:", err)
		return
	}

	fmt.Println("WebP chunks:")

	for _, chunk := range chunks {
		fmt.Printf(
			"%-4s %d bytes\n",
			chunk.FourCC,
			len(chunk.Data),
		)
	}
}
func testWebPRebuild() {
	original, err := os.ReadFile(".\\test-media\\sticker.webp")
	if err != nil {
		fmt.Println("Could not read original:", err)
		return
	}

	chunks, err := readWebPChunks(original)
	if err != nil {
		fmt.Println("Could not parse original:", err)
		return
	}

	rebuilt, err := rebuildWebP(chunks)
	if err != nil {
		fmt.Println("Could not rebuild WebP:", err)
		return
	}

	err = os.WriteFile(
		".\\test-media\\rebuilt.webp",
		rebuilt,
		0644,
	)
	if err != nil {
		fmt.Println("Could not write rebuilt WebP:", err)
		return
	}

	fmt.Println("Original size:", len(original))
	fmt.Println("Rebuilt size:", len(rebuilt))
	fmt.Println("WebP rebuild successful!")
}
func testWhatsAppEXIF() {
	metadata := StickerMetadata{
		StickerPackID:        "audio-sticker-studio",
		StickerPackName:      "Audio Sticker Studio",
		StickerPackPublisher: "Local User",
		Emojis:               []string{"🔊"},
		SoundSHA256:          "example-audio-hash",
	}

	exif, err := buildWhatsAppEXIF(metadata)
	if err != nil {
		fmt.Println("EXIF generation failed:", err)
		return
	}

	fmt.Println("EXIF size:", len(exif))
	fmt.Println("TIFF header:", exif[:26])
	fmt.Println("EXIF generation successful!")
}
func testVP8XChunk() {
	chunk, err := buildVP8XChunk(512, 512)
	if err != nil {
		fmt.Println("VP8X generation failed:", err)
		return
	}

	fmt.Println("VP8X chunk size:", len(chunk))
	fmt.Println("VP8X FourCC:", string(chunk[:4]))
	fmt.Println("VP8X payload:", chunk[8:])
	fmt.Println("VP8X generation successful!")
}
func testEXIFReading() {
	data, err := os.ReadFile(".\\test-media\\sticker-with-exif.webp")
	if err != nil {
		fmt.Println("Read error:", err)
		return
	}

	chunks, err := readWebPChunks(data)
	if err != nil {
		fmt.Println("Chunk error:", err)
		return
	}

	for _, chunk := range chunks {
		fmt.Println("Found chunk:", chunk.FourCC)

		if chunk.FourCC == "EXIF" {
			fmt.Println("EXIF JSON:")
			fmt.Println(string(chunk.Data[26:]))
		}
	}
}
func testMetadataFromAudio() {
	metadata, err := createStickerMetadata(".\\test-media\\output.ogg")
	if err != nil {
		fmt.Println("Metadata error:", err)
		return
	}

	fmt.Println("Generated metadata:")
	fmt.Printf("%+v\n", metadata)
}
func testCompleteSticker() {
	imageData, err := os.ReadFile(".\\test-media\\sticker.webp")
	if err != nil {
		fmt.Println("Image read error:", err)
		return
	}

	metadata, err := createStickerMetadata(".\\test-media\\output.ogg")
	if err != nil {
		fmt.Println("Metadata error:", err)
		return
	}

	exif, err := buildWhatsAppEXIF(metadata)
	if err != nil {
		fmt.Println("EXIF error:", err)
		return
	}

	finalSticker, err := injectWhatsAppEXIF(
		imageData,
		exif,
		512,
		512,
	)
	if err != nil {
		fmt.Println("Injection error:", err)
		return
	}

	err = os.WriteFile(
		".\\test-media\\final-sticker.webp",
		finalSticker,
		0644,
	)
	if err != nil {
		fmt.Println("Write error:", err)
		return
	}

	fmt.Println("Complete sticker created!")
	fmt.Println("Image size:", len(finalSticker))
	fmt.Println("Audio hash:", metadata.SoundSHA256)
}

// /////////////////////
func verifyAudioHash() {
	metadata, err := createStickerMetadata(".\\test-media\\final-audio.ogg")
	if err != nil {
		fmt.Println("Audio hash error:", err)
		return
	}

	data, err := os.ReadFile(".\\test-media\\final-audio-sticker.webp")
	if err != nil {
		fmt.Println("Sticker read error:", err)
		return
	}

	chunks, err := readWebPChunks(data)
	if err != nil {
		fmt.Println("WebP error:", err)
		return
	}

	for _, chunk := range chunks {
		if chunk.FourCC != "EXIF" {
			continue
		}

		var embedded StickerMetadata

		err := json.Unmarshal(chunk.Data[26:], &embedded)
		if err != nil {
			fmt.Println("EXIF JSON error:", err)
			return
		}

		fmt.Println("Calculated hash:", metadata.SoundSHA256)
		fmt.Println("Embedded hash: ", embedded.SoundSHA256)

		if metadata.SoundSHA256 == embedded.SoundSHA256 {
			fmt.Println("SUCCESS: Audio hashes match!")
		} else {
			fmt.Println("FAILURE: Audio hashes do not match!")
		}

		return
	}

	fmt.Println("FAILURE: No EXIF chunk found!")
}

// /////////////////////
func testAnimatedWebP() {
	original, err := os.ReadFile(".\\test-media\\final-sticker.webp")
	if err != nil {
		fmt.Println("Read error:", err)
		return
	}

	animated, err := makeSingleFrameAnimatedWebP(
		original,
		512,
		512,
		1000,
	)
	if err != nil {
		fmt.Println("Animation error:", err)
		return
	}

	err = os.WriteFile(
		".\\test-media\\animated-sticker.webp",
		animated,
		0644,
	)
	if err != nil {
		fmt.Println("Write error:", err)
		return
	}

	fmt.Println("Animated WebP created!")
	fmt.Println("Original size:", len(original))
	fmt.Println("Animated size:", len(animated))
}

func extractVideoFrames(videoPath string, outputPath string, start float64, duration float64) error {

	args := []string{
		"-y",
		"-i", videoPath,
		"-ss", strconv.FormatFloat(start, 'f', 3, 64),
		"-t", strconv.FormatFloat(duration, 'f', 3, 64),
		"-an",
		"-vf", "fps=12,scale=512:512:force_original_aspect_ratio=decrease,pad=512:512:(ow-iw)/2:(oh-ih)/2",
		"-c:v", "libwebp",
		"-quality", "22",
		"-compression_level", "6",
		"-loop", "0",
		"-fps_mode", "passthrough",
		"-f", "webp",
		outputPath,
	}

	cmd := exec.Command("ffmpeg", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("video frame extraction failed: %w: %s", err, string(output))
	}

	return nil
}
func verifyGeneratedVideoSticker(audioPath, stickerPath string) error {
	// Verify the audio file exists and calculate its SHA-256.
	audioData, err := os.ReadFile(audioPath)
	if err != nil {
		return fmt.Errorf("cannot read audio: %w", err)
	}

	audioHash := sha256.Sum256(audioData)
	expectedHash := base64.StdEncoding.EncodeToString(audioHash[:])

	// Read the generated WebP.
	stickerData, err := os.ReadFile(stickerPath)
	if err != nil {
		return fmt.Errorf("cannot read sticker: %w", err)
	}

	chunks, err := readWebPChunks(stickerData)
	if err != nil {
		return fmt.Errorf("invalid WebP: %w", err)
	}

	// Check animation and EXIF metadata.
	animationFound := false
	frameCount := 0
	embeddedHash := ""

	for _, chunk := range chunks {
		switch chunk.FourCC {
		case "ANIM":
			animationFound = true
		case "ANMF":
			frameCount++
		case "EXIF":
			// Our custom WhatsApp EXIF contains JSON after its TIFF header.
			if len(chunk.Data) < 26 {
				return fmt.Errorf("invalid EXIF metadata")
			}

			var metadata StickerMetadata
			if err := json.Unmarshal(chunk.Data[26:], &metadata); err != nil {
				return fmt.Errorf("cannot parse sticker metadata: %w", err)
			}

			embeddedHash = metadata.SoundSHA256
		}
	}

	if !animationFound || frameCount < 2 {
		return fmt.Errorf("sticker is not animated: found %d frames", frameCount)
	}

	if embeddedHash == "" {
		return fmt.Errorf("sticker has no embedded audio hash")
	}

	if embeddedHash != expectedHash {
		return fmt.Errorf("audio hash mismatch: embedded audio does not match OGG")
	}

	fmt.Println("Verification successful!")
	fmt.Println("Animation frames:", frameCount)
	fmt.Println("Audio SHA-256:", expectedHash)

	return nil
}
func main() {
	// WhatsApp connection command.
	if len(os.Args) == 2 && os.Args[1] == "connect" {
		if err := whatsapp.RunWhatsAppConnection(); err != nil {
			fmt.Println("WhatsApp connection failed:", err)
			os.Exit(1)
		}
		return
	}

	if len(os.Args) == 7 && os.Args[1] == "video" {
		videoPath := os.Args[2]
		outputAudioPath := os.Args[3]
		outputStickerPath := os.Args[4]

		start, err := strconv.ParseFloat(os.Args[5], 64)
		if err != nil {
			fmt.Println("Invalid start time:", err)
			os.Exit(1)
		}

		duration, err := strconv.ParseFloat(os.Args[6], 64)
		if err != nil || duration <= 0 || duration > maxDuration {
			fmt.Println("Duration must be greater than 0 and at most 10 seconds.")
			os.Exit(1)
		}

		err = createSoundStickerFromVideo(
			videoPath,
			outputAudioPath,
			outputStickerPath,
			start,
			duration,
		)

		if err != nil {
			fmt.Println("Video packaging failed:", err)
			os.Exit(1)
		}

		return
	}

	if len(os.Args) == 6 && os.Args[1] == "send" {
		duration, err := strconv.ParseFloat(os.Args[5], 64)
		if err != nil || duration <= 0 || duration > maxDuration {
			fmt.Println("Invalid duration. Must be greater than 0 and at most 10 seconds.")
			os.Exit(1)
		}

		if err := whatsapp.RunWhatsAppSend(
			os.Args[2],
			os.Args[3],
			os.Args[4],
			uint32(duration),
		); err != nil {
			fmt.Println("Send failed:", err)
			os.Exit(1)
		}
		return
	}

	// Existing media-generation command.
	if len(os.Args) != 7 {
		fmt.Println("Usage:")
		fmt.Println("  go run . connect")
		fmt.Println("  go run . <image> <input-audio> <output-audio.ogg> <output-sticker.webp> <start-seconds> <duration-seconds>")
		return
	}

	imagePath := os.Args[1]
	audioPath := os.Args[2]
	outputAudioPath := os.Args[3]
	outputStickerPath := os.Args[4]

	start, err := strconv.ParseFloat(os.Args[5], 64)
	if err != nil {
		fmt.Println("Invalid start time:", err)
		return
	}

	duration, err := strconv.ParseFloat(os.Args[6], 64)
	if err != nil {
		fmt.Println("Invalid duration:", err)
		return
	}

	if err := createSoundSticker(
		imagePath,
		audioPath,
		outputAudioPath,
		outputStickerPath,
		start,
		duration,
	); err != nil {
		fmt.Println("Packaging failed:", err)
		os.Exit(1)
	}
}

func createSoundSticker(
	imagePath string,
	audioPath string,
	outputAudioPath string,
	outputStickerPath string,
	start float64,
	duration float64,
) error {

	// 1. Convert audio to OGG/Opus.
	if err := transcodeAudio(
		audioPath,
		outputAudioPath,
		start,
		duration,
	); err != nil {
		return fmt.Errorf("audio conversion failed: %w", err)
	}

	// 2. Validate audio size.
	if err := validateAudioSize(outputAudioPath); err != nil {
		os.Remove(outputAudioPath)
		return fmt.Errorf("audio validation failed: %w", err)
	}

	// 3. Convert image to WebP.
	tempWebP := outputStickerPath + ".temp.webp"

	if err := transcodeImage(imagePath, tempWebP); err != nil {
		return fmt.Errorf("image conversion failed: %w", err)
	}
	defer os.Remove(tempWebP)

	// 4. Generate metadata using the audio hash.
	metadata, err := createStickerMetadata(outputAudioPath)
	if err != nil {
		return fmt.Errorf("metadata generation failed: %w", err)
	}

	// 5. Build EXIF.
	exif, err := buildWhatsAppEXIF(metadata)
	if err != nil {
		return fmt.Errorf("EXIF generation failed: %w", err)
	}

	// 6. Inject EXIF into WebP.
	imageData, err := os.ReadFile(tempWebP)
	if err != nil {
		return err
	}

	stickerWithEXIF, err := injectWhatsAppEXIF(
		imageData,
		exif,
		512,
		512,
	)
	if err != nil {
		return fmt.Errorf("EXIF injection failed: %w", err)
	}

	// 7. Convert to single-frame animated WebP.
	finalSticker, err := makeSingleFrameAnimatedWebP(
		stickerWithEXIF,
		512,
		512,
		1000,
	)
	if err != nil {
		return fmt.Errorf("animation generation failed: %w", err)
	}

	// 8. Save final sticker.
	if err := os.WriteFile(outputStickerPath, finalSticker, 0644); err != nil {
		return err
	}

	fmt.Println("Sound sticker packaging successful!")
	fmt.Println("Audio:", outputAudioPath)
	fmt.Println("Sticker:", outputStickerPath)
	fmt.Println("Audio hash:", metadata.SoundSHA256)

	return nil
}

func createSoundStickerFromVideo(
	videoPath string,
	outputAudioPath string,
	outputStickerPath string,
	start float64,
	duration float64,
) error {
	if start < 0 || duration <= 0 || duration > maxDuration {
		return fmt.Errorf("invalid start or duration")
	}

	if _, err := os.Stat(videoPath); err != nil {
		return fmt.Errorf("video file unavailable: %w", err)
	}

	// 1. Extract audio from the selected section.
	if err := transcodeAudio(
		videoPath,
		outputAudioPath,
		start,
		duration,
	); err != nil {
		return fmt.Errorf("audio extraction failed: %w", err)
	}

	// 2. Validate audio size.
	if err := validateAudioSize(outputAudioPath); err != nil {
		return fmt.Errorf("audio validation failed: %w", err)
	}

	// 3. Extract the matching animated video section.
	tempWebP := outputStickerPath + ".frames.webp"
	defer os.Remove(tempWebP)

	if err := extractVideoFrames(
		videoPath,
		tempWebP,
		start,
		duration,
	); err != nil {
		return fmt.Errorf("animation extraction failed: %w", err)
	}

	// 4. Generate metadata using the extracted audio hash.
	metadata, err := createStickerMetadata(outputAudioPath)
	if err != nil {
		return fmt.Errorf("metadata generation failed: %w", err)
	}

	// 5. Build WhatsApp EXIF metadata.
	exif, err := buildWhatsAppEXIF(metadata)
	if err != nil {
		return fmt.Errorf("EXIF generation failed: %w", err)
	}

	// 6. Read the animated WebP.
	animatedData, err := os.ReadFile(tempWebP)
	if err != nil {
		return fmt.Errorf("could not read animated WebP: %w", err)
	}

	// 7. Inject metadata without destroying animation.
	finalSticker, err := injectEXIFIntoAnimatedWebP(
		animatedData,
		exif,
	)
	if err != nil {
		return fmt.Errorf("animated WebP metadata injection failed: %w", err)
	}

	// Verify the final WebP and its matching audio.
	tempFinalSticker := outputStickerPath + ".verify.webp"

	if err := os.WriteFile(tempFinalSticker, finalSticker, 0644); err != nil {
		return err
	}
	defer os.Remove(tempFinalSticker)

	if err := verifyGeneratedVideoSticker(outputAudioPath, tempFinalSticker); err != nil {
		return fmt.Errorf("sticker verification failed: %w", err)
	}

	// 8. Save the final sticker.
	if err := os.WriteFile(outputStickerPath, finalSticker, 0644); err != nil {
		return fmt.Errorf("could not save sticker: %w", err)
	}

	fmt.Println("Animated sound sticker created successfully!")
	fmt.Println("Audio:", outputAudioPath)
	fmt.Println("Sticker:", outputStickerPath)
	fmt.Println("Audio hash:", metadata.SoundSHA256)

	return nil
}
