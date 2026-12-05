package main

import (
	"audio-sticker-studio/whatsapp"
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context

	previewMu       sync.RWMutex
	previewPath     string
	previewURL      string
	previewServer   *http.Server
	whatsappService *whatsapp.Service
}
type GenerationResult struct {
	StickerPath    string `json:"stickerPath"`
	AudioPath      string `json:"audioPath"`
	StickerDataURL string `json:"stickerDataURL"`
	AudioDataURL   string `json:"audioDataURL"`
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("Video preview server failed:", err)
		return
	}

	a.previewURL = "http://" + listener.Addr().String() + "/video"

	a.previewServer = &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/video" {
				http.NotFound(w, r)
				return
			}

			a.previewMu.RLock()
			path := a.previewPath
			a.previewMu.RUnlock()

			if path == "" {
				http.NotFound(w, r)
				return
			}

			http.ServeFile(w, r, path)
		}),
	}

	go func() {
		if err := a.previewServer.Serve(listener); err != nil &&
			err != http.ErrServerClosed {
			fmt.Println("Preview server error:", err)
		}
	}()

	go func() {
		<-ctx.Done()
		a.previewServer.Close()
	}()

	projectRoot, err := findProjectRoot()
	if err != nil {
		fmt.Println("WhatsApp project directory unavailable:", err)
		return
	}

	databasePath := filepath.Join(projectRoot, "whatsapp.db")

	service, err := whatsapp.NewService(
		ctx,
		databasePath,
		func(name string, data interface{}) {
			wailsruntime.EventsEmit(ctx, name, data)
		},
	)
	if err != nil {
		fmt.Println("WhatsApp initialization failed:", err)
		wailsruntime.EventsEmit(ctx, "whatsapp:error", err.Error())
		return
	}

	a.whatsappService = service

	go func() {
		<-ctx.Done()
		if err := service.Close(); err != nil {
			fmt.Println("WhatsApp shutdown error:", err)
		}
	}()
}

func (a *App) SelectVideo() (string, error) {
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Select a video",
		Filters: []wailsruntime.FileFilter{
			{
				DisplayName: "Video files (*.mp4;*.mov;*.mkv)",
				Pattern:     "*.mp4;*.mov;*.mkv",
			},
		},
	})
}
func (a *App) SelectImage() (string, error) {
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Select an image",
		Filters: []wailsruntime.FileFilter{
			{
				DisplayName: "Image files (*.jpg;*.jpeg;*.png;*.webp)",
				Pattern:     "*.jpg;*.jpeg;*.png;*.webp",
			},
		},
	})
}

func (a *App) SelectAudioOrVideo() (string, error) {
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Select audio or video",
		Filters: []wailsruntime.FileFilter{
			{
				DisplayName: "Audio and video files",
				Pattern:     "*.mp3;*.wav;*.m4a;*.aac;*.ogg;*.opus;*.mp4;*.mov;*.mkv;*.webm",
			},
		},
	})
}

func (a *App) SelectOutputFolder() (string, error) {
	return wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Choose output folder",
	})
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		mainFile := filepath.Join(dir, "main.go")
		moduleFile := filepath.Join(dir, "go.mod")
		whatsappFile := filepath.Join(dir, "whatsapp", "client.go")

		if _, err := os.Stat(mainFile); err == nil {
			if _, err := os.Stat(moduleFile); err == nil {
				if _, err := os.Stat(whatsappFile); err == nil {
					return dir, nil
				}
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("could not locate the existing Go backend project")
}
func (a *App) GetVideoPreviewURL(path string) (string, error) {
	if a.previewServer == nil {
		return "", fmt.Errorf("video preview server is unavailable")
	}

	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("video file not found: %w", err)
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("selected path is not a regular file")
	}

	a.previewMu.Lock()
	a.previewPath = path
	a.previewMu.Unlock()

	return a.previewURL, nil
}
func (a *App) GenerateSticker(
	videoPath string,
	outputDir string,
	start float64,
	duration float64,
) (*GenerationResult, error) {
	if strings.TrimSpace(videoPath) == "" {
		return nil, fmt.Errorf("select a video first")
	}
	if strings.TrimSpace(outputDir) == "" {
		return nil, fmt.Errorf("select an output folder first")
	}
	if start < 0 {
		return nil, fmt.Errorf("start time cannot be negative")
	}
	if duration <= 0 || duration > 10 {
		return nil, fmt.Errorf("duration must be greater than 0 and at most 10 seconds")
	}

	videoPath, err := filepath.Abs(videoPath)
	if err != nil {
		return nil, err
	}

	outputDir, err = filepath.Abs(outputDir)
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(videoPath); err != nil {
		return nil, fmt.Errorf("video file not found: %w", err)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("cannot create output folder: %w", err)
	}

	projectRoot, err := findProjectRoot()
	if err != nil {
		return nil, err
	}

	baseName := strings.TrimSuffix(
		filepath.Base(videoPath),
		filepath.Ext(videoPath),
	)

	audioPath := filepath.Join(outputDir, baseName+"-audio.ogg")
	stickerPath := filepath.Join(outputDir, baseName+"-sticker.webp")

	args := []string{
		"run", ".", "video",
		videoPath,
		audioPath,
		stickerPath,
		strconv.FormatFloat(start, 'f', 3, 64),
		strconv.FormatFloat(duration, 'f', 3, 64),
	}

	cmd := exec.CommandContext(a.ctx, "go", args...)
	cmd.Dir = projectRoot

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("sticker generation failed:\n%s\n%w", string(output), err)
	}

	stickerBytes, err := os.ReadFile(stickerPath)
	if err != nil {
		return nil, fmt.Errorf("could not read generated sticker: %w", err)
	}

	audioBytes, err := os.ReadFile(audioPath)
	if err != nil {
		return nil, fmt.Errorf("could not read generated audio: %w", err)
	}

	result := &GenerationResult{
		StickerPath:    stickerPath,
		AudioPath:      audioPath,
		StickerDataURL: "data:image/webp;base64," + base64.StdEncoding.EncodeToString(stickerBytes),
		AudioDataURL:   "data:audio/ogg;base64," + base64.StdEncoding.EncodeToString(audioBytes),
	}

	return result, nil
}
func (a *App) GenerateImageSticker(
	imagePath string,
	mediaPath string,
	outputDir string,
	start float64,
	duration float64,
) (*GenerationResult, error) {
	if strings.TrimSpace(imagePath) == "" {
		return nil, fmt.Errorf("select an image first")
	}
	if strings.TrimSpace(mediaPath) == "" {
		return nil, fmt.Errorf("select audio or video first")
	}
	if strings.TrimSpace(outputDir) == "" {
		return nil, fmt.Errorf("select an output folder first")
	}
	if start < 0 {
		return nil, fmt.Errorf("start time cannot be negative")
	}
	if duration <= 0 || duration > 10 {
		return nil, fmt.Errorf("duration must be greater than 0 and at most 10 seconds")
	}

	imagePath, err := filepath.Abs(imagePath)
	if err != nil {
		return nil, err
	}

	mediaPath, err = filepath.Abs(mediaPath)
	if err != nil {
		return nil, err
	}

	outputDir, err = filepath.Abs(outputDir)
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(imagePath); err != nil {
		return nil, fmt.Errorf("image file not found: %w", err)
	}
	if _, err := os.Stat(mediaPath); err != nil {
		return nil, fmt.Errorf("audio/video file not found: %w", err)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("cannot create output folder: %w", err)
	}

	projectRoot, err := findProjectRoot()
	if err != nil {
		return nil, err
	}

	baseName := strings.TrimSuffix(filepath.Base(imagePath), filepath.Ext(imagePath))

	audioPath := filepath.Join(outputDir, baseName+"-audio.ogg")
	stickerPath := filepath.Join(outputDir, baseName+"-sticker.webp")

	args := []string{
		"run", ".",
		imagePath,
		mediaPath,
		audioPath,
		stickerPath,
		strconv.FormatFloat(start, 'f', 3, 64),
		strconv.FormatFloat(duration, 'f', 3, 64),
	}

	cmd := exec.CommandContext(a.ctx, "go", args...)
	cmd.Dir = projectRoot

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("image sticker generation failed:\n%s\n%w", string(output), err)
	}

	stickerBytes, err := os.ReadFile(stickerPath)
	if err != nil {
		return nil, fmt.Errorf("could not read generated sticker: %w", err)
	}

	audioBytes, err := os.ReadFile(audioPath)
	if err != nil {
		return nil, fmt.Errorf("could not read generated audio: %w", err)
	}

	return &GenerationResult{
		StickerPath:    stickerPath,
		AudioPath:      audioPath,
		StickerDataURL: "data:image/webp;base64," + base64.StdEncoding.EncodeToString(stickerBytes),
		AudioDataURL:   "data:audio/ogg;base64," + base64.StdEncoding.EncodeToString(audioBytes),
	}, nil
}
func (a *App) ConnectWhatsApp() error {
	if a.whatsappService == nil {
		return fmt.Errorf("WhatsApp service is unavailable")
	}

	return a.whatsappService.Connect()
}

func (a *App) GetWhatsAppStatus() string {
	if a.whatsappService == nil {
		return "unavailable"
	}

	return a.whatsappService.Status()
}

func (a *App) SendWhatsAppSticker(
	phone string,
	stickerPath string,
	audioPath string,
	duration float64,
) error {
	if a.whatsappService == nil {
		return fmt.Errorf("WhatsApp service is unavailable")
	}

	if duration <= 0 || duration > 10 {
		return fmt.Errorf("duration must be greater than 0 and at most 10 seconds")
	}

	seconds := uint32(duration)
	if float64(seconds) < duration {
		seconds++
	}

	return a.whatsappService.SendAudioSticker(
		phone,
		stickerPath,
		audioPath,
		seconds,
	)
}
