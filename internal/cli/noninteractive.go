package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"image-converter/internal/convert"
	"image-converter/internal/ffmpeg"
	"image-converter/internal/formats"
)

func RunNonInteractive(ctx context.Context, cfg Config) error {
	inputs, err := collectInputs(cfg.Input, cfg.Recursive)
	if err != nil {
		return err
	}
	if len(inputs) == 0 {
		return errors.New("no supported media files found")
	}

	var forcedFormat *formats.Format
	if strings.TrimSpace(cfg.Format) != "" {
		parsed, err := formats.Parse(cfg.Format)
		if err != nil {
			return err
		}
		forcedFormat = &parsed
	}

	for _, inputPath := range inputs {
		probe, err := ffmpeg.Probe(inputPath)
		if err != nil {
			if len(inputs) == 1 {
				return err
			}
			fmt.Fprintf(os.Stderr, "skipping %s: %v\n", inputPath, err)
			continue
		}
		media := ffmpeg.Classify(probe)
		if media.Kind == ffmpeg.MediaUnknown {
			if len(inputs) == 1 {
				return fmt.Errorf("unsupported media: %s", inputPath)
			}
			fmt.Fprintf(os.Stderr, "skipping unsupported %s\n", inputPath)
			continue
		}

		format := selectFormat(media.Kind, forcedFormat)
		mode, err := selectMode(cfg, media.Kind, format)
		if err != nil {
			return err
		}

		req := convert.Request{
			InputPath:        inputPath,
			OutputDir:        cfg.OutputDir,
			Format:           format,
			Quality:          cfg.Quality,
			Mode:             mode,
			InputKind:        media.Kind,
			InputDurationSec: media.DurationSec,
			InputWidth:       media.Width,
			InputHeight:      media.Height,
			FPS:              cfg.FPS,
			Duration:         cfg.Duration,
			MaxDim:           cfg.MaxDim,
			ShowProgress:     true,
		}

		if cfg.TargetSize > 0 {
			adjusted, estimate, err := applyTargetSize(req, cfg.TargetSize)
			if err != nil {
				return err
			}
			req = adjusted
			if estimate > 0 {
				fmt.Fprintf(os.Stdout, "estimated size for %s: %s (target %s)\n", inputPath, formatBytes(estimate), formatBytes(cfg.TargetSize))
			}
		}

		result, err := convert.Convert(ctx, req)
		if err != nil {
			return err
		}

		fmt.Fprintf(os.Stdout, "created %s\n", result.OutputPath)
	}

	return nil
}

func collectInputs(input string, recursive bool) ([]string, error) {
	stat, err := os.Stat(input)
	if err != nil {
		return nil, err
	}

	if !stat.IsDir() {
		return []string{input}, nil
	}

	var files []string
	walkFn := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if !recursive && path != input {
				return filepath.SkipDir
			}
			return nil
		}
		files = append(files, path)
		return nil
	}

	if err := filepath.Walk(input, walkFn); err != nil {
		return nil, err
	}

	return files, nil
}

func selectFormat(kind ffmpeg.MediaKind, forced *formats.Format) formats.Format {
	if forced != nil {
		return *forced
	}

	switch kind {
	case ffmpeg.MediaAnimatedImage:
		return formats.MustParse("apng")
	case ffmpeg.MediaVideo:
		return formats.MustParse("apng")
	default:
		return formats.MustParse("avif")
	}
}

func selectMode(cfg Config, kind ffmpeg.MediaKind, format formats.Format) (convert.Mode, error) {
	if cfg.Still && cfg.Animated {
		return convert.ModeStill, errors.New("cannot use --animated and --still together")
	}

	if cfg.Still {
		return convert.ModeStill, nil
	}

	if cfg.Animated {
		if !format.Animated {
			return convert.ModeStill, fmt.Errorf("format %s does not support animation", format.ID)
		}
		return convert.ModeAnimated, nil
	}

	switch kind {
	case ffmpeg.MediaVideo:
		if format.Animated {
			return convert.ModeAnimated, nil
		}
		return convert.ModeStill, nil
	case ffmpeg.MediaAnimatedImage:
		if format.Animated {
			return convert.ModeAnimated, nil
		}
		return convert.ModeStill, nil
	default:
		if format.Animated {
			return convert.ModeAnimated, nil
		}
		return convert.ModeStill, nil
	}
}
