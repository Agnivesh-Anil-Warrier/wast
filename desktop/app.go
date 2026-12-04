package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context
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
		if _, err := os.Stat(filepath.Join(dir, "main.go")); err == nil {
			if _, err := os.Stat(filepath.Join(dir, "whatsapp.go")); err == nil {
				return dir, nil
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
