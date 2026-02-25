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

	quality := cfg.Quality
	fps := cfg.FPS
	duration := cfg.Duration
	maxDim := cfg.MaxDim
	targetSize := cfg.TargetSize

	if targetSize == 0 {
		input, err := tui.PromptString("Target size (e.g. 1.5MB, blank to skip)")
		if err != nil {
			return err
		}
		if input != "" {
			size, err := ParseSize(input)
			if err != nil {
				return err
			}
			targetSize = size
		}
	}

	hasVideo := containsVideo(selected)
	if format.Animated && hasVideo {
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

			sample := sampleForEstimate(selected, format)
			req := convert.Request{
				InputPath:        sample.Path,
				OutputDir:        "",
				Format:           format,
				Quality:          quality,
				Mode:             convert.ModeAnimated,
				InputKind:        sample.Kind,
				InputDurationSec: sample.DurationSec,
				InputWidth:       sample.Width,
				InputHeight:      sample.Height,
				FPS:              fps,
				Duration:         duration,
				MaxDim:           maxDim,
			}

			previewReq, estimate, err := previewEstimate(ctx, req, targetSize)
			if err != nil {
				fmt.Fprintf(os.Stderr, "estimate failed: %v\n", err)
				break
			}

			quality = previewReq.Quality
			maxDim = previewReq.MaxDim

			printEstimate(sample.Path, estimate, targetSize, format, quality, fps, duration, maxDim)
			ok, err := tui.Confirm("Proceed with these settings?")
			if err != nil {
				return err
			}
			if ok {
				break
			}
		}
	} else {
		for {
			if !format.Animated {
				maxDim, err = tui.PromptInt("Max dimension (0 for original)", 0)
				if err != nil {
					return err
				}
			}

			sample := sampleForEstimate(selected, format)
			req := convert.Request{
				InputPath:        sample.Path,
				OutputDir:        "",
				Format:           format,
				Quality:          quality,
				Mode:             modeForInteractive(sample.Kind, format),
				InputKind:        sample.Kind,
				InputDurationSec: sample.DurationSec,
				InputWidth:       sample.Width,
				InputHeight:      sample.Height,
				FPS:              fps,
				Duration:         duration,
				MaxDim:           maxDim,
			}

			previewReq, estimate, err := previewEstimate(ctx, req, targetSize)
			if err != nil {
				fmt.Fprintf(os.Stderr, "estimate failed: %v\n", err)
				break
			}

			quality = previewReq.Quality
			maxDim = previewReq.MaxDim

			printEstimate(sample.Path, estimate, targetSize, format, quality, fps, duration, maxDim)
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
			Quality:          quality,
			Mode:             mode,
			InputKind:        item.Kind,
			InputDurationSec: item.DurationSec,
			InputWidth:       item.Width,
			InputHeight:      item.Height,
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
		items = append(items, tui.FileItem{
			Path:        path,
			Kind:        media.Kind,
			DurationSec: media.DurationSec,
			Width:       media.Width,
			Height:      media.Height,
		})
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

func sampleForEstimate(items []tui.FileItem, format formats.Format) tui.FileItem {
	if format.Animated && containsVideo(items) {
		return firstVideo(items)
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

func previewEstimate(ctx context.Context, req convert.Request, targetSize int64) (convert.Request, int64, error) {
	if targetSize > 0 {
		adjusted, estimate, err := applyTargetSize(req, targetSize)
		if err != nil {
			return req, 0, err
		}
		return adjusted, estimate, nil
	}
	fmt.Fprintln(os.Stderr, "Estimating size...")
	estimate, err := estimateSize(ctx, req)
	return req, estimate, err
}

func printEstimate(path string, estimate int64, targetSize int64, format formats.Format, quality int, fps int, duration int, maxDim int) {
	if estimate > 0 {
		fmt.Printf("Estimated size for %s: %s\n", path, formatBytes(estimate))
	}
	if targetSize > 0 {
		fmt.Printf("Target size: %s\n", formatBytes(targetSize))
	}
	fmt.Printf("Settings: %s, quality %d", format.ID, quality)
	if format.Animated {
		fmt.Printf(", %d fps, %ds, max-dim %d\n", fps, duration, maxDim)
	} else if maxDim > 0 {
		fmt.Printf(", max-dim %d\n", maxDim)
	} else {
		fmt.Printf(", original size\n")
	}
}
