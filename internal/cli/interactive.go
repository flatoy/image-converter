package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"image-converter/internal/convert"
	"image-converter/internal/ffmpeg"
	"image-converter/internal/formats"
	"image-converter/internal/tui"

	"golang.org/x/term"
)

func RunInteractive(ctx context.Context, cfg Config) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("interactive mode requires a TTY; use flags for non-interactive usage")
	}

	items, err := scanCurrentDir()
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return errors.New("no supported media files found in current directory")
	}

	selected, err := tui.PickFiles(items)
	if err != nil {
		return err
	}
	if len(selected) == 0 {
		return errors.New("no files selected")
	}

	format, err := tui.PickFormat(formats.All())
	if err != nil {
		return err
	}

	fps := cfg.FPS
	duration := cfg.Duration
	maxDim := cfg.MaxDim

	if format.Animated && containsVideo(selected) {
		videoItem := firstVideo(selected)
		for {
			fps, err = tui.PromptInt("Frames per second", convert.DefaultFPS)
			if err != nil {
				return err
			}
			duration, err = tui.PromptInt("Duration in seconds", convert.DefaultDuration)
			if err != nil {
				return err
			}
			maxDim, err = tui.PromptInt("Max dimension (pixels)", convert.DefaultMaxDim)
			if err != nil {
				return err
			}

			estimate, err := convert.EstimateAnimatedSize(ctx, convert.Request{
				InputPath: videoItem.Path,
				OutputDir: "",
				Format:    format,
				Quality:   cfg.Quality,
				Mode:      convert.ModeAnimated,
				InputKind: videoItem.Kind,
				FPS:       fps,
				Duration:  duration,
				MaxDim:    maxDim,
			}, 2)
			if err != nil {
				fmt.Fprintf(os.Stderr, "estimate failed: %v\n", err)
				break
			}

			fmt.Printf("Estimated size for %ds: %s\n", duration, tui.FormatBytes(estimate))
			ok, err := tui.Confirm("Proceed with these settings?")
			if err != nil {
				return err
			}
			if ok {
				break
			}
		}
	}

	for _, item := range selected {
		mode := modeForInteractive(item.Kind, format)
		result, err := convert.Convert(ctx, convert.Request{
			InputPath:        item.Path,
			OutputDir:        cfg.OutputDir,
			Format:           format,
			Quality:          cfg.Quality,
			Mode:             mode,
			InputKind:        item.Kind,
			InputDurationSec: item.DurationSec,
			FPS:              fps,
			Duration:         duration,
			MaxDim:           maxDim,
			ShowProgress:     true,
		})
		if err != nil {
			return err
		}
		fmt.Printf("created %s\n", result.OutputPath)
	}

	return nil
}

func scanCurrentDir() ([]tui.FileItem, error) {
	entries, err := os.ReadDir(".")
	if err != nil {
		return nil, err
	}

	var items []tui.FileItem
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(".", entry.Name())
		probe, err := ffmpeg.Probe(path)
		if err != nil {
			continue
		}
		media := ffmpeg.Classify(probe)
		if media.Kind == ffmpeg.MediaUnknown {
			continue
		}
		items = append(items, tui.FileItem{Path: path, Kind: media.Kind, DurationSec: media.DurationSec})
	}

	return items, nil
}

func containsVideo(items []tui.FileItem) bool {
	for _, item := range items {
		if item.Kind == ffmpeg.MediaVideo {
			return true
		}
	}
	return false
}

func firstVideo(items []tui.FileItem) tui.FileItem {
	for _, item := range items {
		if item.Kind == ffmpeg.MediaVideo {
			return item
		}
	}
	return items[0]
}

func modeForInteractive(kind ffmpeg.MediaKind, format formats.Format) convert.Mode {
	if format.Animated {
		if kind == ffmpeg.MediaVideo || kind == ffmpeg.MediaAnimatedImage {
			return convert.ModeAnimated
		}
	}
	return convert.ModeStill
}
