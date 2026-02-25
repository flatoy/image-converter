package convert

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"image-converter/internal/ffmpeg"
	"image-converter/internal/formats"
)

type Mode int

const (
	ModeStill Mode = iota
	ModeAnimated
)

type Request struct {
	InputPath        string
	OutputDir        string
	Format           formats.Format
	Quality          int
	Mode             Mode
	InputKind        ffmpeg.MediaKind
	InputDurationSec float64
	InputWidth       int
	InputHeight      int
	FPS              int
	Duration         int
	MaxDim           int
	StillTime        int
	ShowProgress     bool
}

type Result struct {
	OutputPath string
}

const (
	DefaultQuality  = 80
	DefaultFPS      = 24
	DefaultDuration = 10
	DefaultMaxDim   = 1280
	DefaultStillSec = 1
)

var ErrUnsupportedAnimatedFormat = errors.New("format does not support animation")

func Convert(ctx context.Context, req Request) (Result, error) {
	if req.InputPath == "" {
		return Result{}, errors.New("input path is required")
	}
	if req.Format.ID == "" {
		return Result{}, errors.New("output format is required")
	}

	outputPath, err := OutputPath(req.InputPath, req.OutputDir, req.Format.Ext)
	if err != nil {
		return Result{}, err
	}

	args, err := buildArgs(req, outputPath)
	if err != nil {
		return Result{}, err
	}

	cmd := ffmpeg.NewCommand(args...)
	cmd.Stderr = os.Stderr

	if req.ShowProgress {
		total := resolveTotalSeconds(req)
		if err := runWithProgress(cmd, req.InputPath, total); err != nil {
			return Result{}, ffmpeg.WrapExecError("ffmpeg", err)
		}
	} else {
		cmd.Stdout = os.Stdout
		if err := cmd.Run(); err != nil {
			return Result{}, ffmpeg.WrapExecError("ffmpeg", err)
		}
	}

	return Result{OutputPath: outputPath}, nil
}

func EstimateAnimatedSize(ctx context.Context, req Request, sampleSeconds int) (int64, error) {
	if req.Mode != ModeAnimated {
		return 0, errors.New("estimate requires animated mode")
	}
	if sampleSeconds <= 0 {
		return 0, errors.New("sample duration must be positive")
	}

	tempDir := os.TempDir()
	base := filepath.Base(req.InputPath)
	tmp := filepath.Join(tempDir, fmt.Sprintf("image-converter-estimate-%s.%s", trimExt(base), req.Format.Ext))

	sampleReq := req
	sampleReq.Duration = sampleSeconds
	sampleReq.ShowProgress = false
	args, err := buildArgs(sampleReq, tmp)
	if err != nil {
		return 0, err
	}

	cmd := ffmpeg.NewCommand(args...)
	if err := cmd.Run(); err != nil {
		return 0, ffmpeg.WrapExecError("ffmpeg", err)
	}
	defer os.Remove(tmp)

	info, err := os.Stat(tmp)
	if err != nil {
		return 0, err
	}
	size := info.Size()
	if size <= 0 {
		return 0, errors.New("estimate sample produced empty output")
	}

	estimated := int64(float64(size) * (float64(req.Duration) / float64(sampleSeconds)))
	return estimated, nil
}

func buildArgs(req Request, outputPath string) ([]string, error) {
	quality := clamp(req.Quality, 1, 100)
	if req.FPS == 0 {
		req.FPS = DefaultFPS
	}
	if req.Duration == 0 {
		req.Duration = DefaultDuration
	}
	if req.StillTime == 0 {
		req.StillTime = DefaultStillSec
	}

	args := []string{"-hide_banner", "-loglevel", "error"}

	if req.Mode == ModeStill && req.InputKind == ffmpeg.MediaVideo {
		args = append(args, "-ss", strconv.Itoa(req.StillTime))
	}

	args = append(args, "-i", req.InputPath)

	switch req.Mode {
	case ModeAnimated:
		if !req.Format.Animated {
			return nil, ErrUnsupportedAnimatedFormat
		}
		if req.MaxDim == 0 {
			req.MaxDim = DefaultMaxDim
		}
		args = append(args, "-t", strconv.Itoa(req.Duration))
		switch req.Format.ID {
		case "gif":
			filter := fmt.Sprintf("[0:v]fps=%d,scale='min(%d,iw)':min(%d,ih):force_original_aspect_ratio=decrease:flags=lanczos,split[a][b];[a]palettegen[p];[b][p]paletteuse", req.FPS, req.MaxDim, req.MaxDim)
			args = append(args, "-filter_complex", filter, "-loop", "0")
		case "apng":
			filter := fmt.Sprintf("fps=%d,scale='min(%d,iw)':min(%d,ih):force_original_aspect_ratio=decrease", req.FPS, req.MaxDim, req.MaxDim)
			args = append(args, "-vf", filter, "-plays", "0")
		case "webp":
			filter := fmt.Sprintf("fps=%d,scale='min(%d,iw)':min(%d,ih):force_original_aspect_ratio=decrease", req.FPS, req.MaxDim, req.MaxDim)
			args = append(args, "-vf", filter, "-loop", "0", "-c:v", "libwebp", "-q:v", strconv.Itoa(quality), "-lossless", "0", "-an", "-vsync", "0")
		default:
			return nil, fmt.Errorf("unsupported animated format: %s", req.Format.ID)
		}
	case ModeStill:
		if req.MaxDim > 0 {
			filter := fmt.Sprintf("scale='min(%d,iw)':min(%d,ih):force_original_aspect_ratio=decrease", req.MaxDim, req.MaxDim)
			args = append(args, "-vf", filter)
		}
		switch req.Format.ID {
		case "jpeg":
			args = append(args, "-q:v", strconv.Itoa(jpegQScale(quality)))
		case "png":
			args = append(args, "-compression_level", strconv.Itoa(pngCompressionLevel(quality)))
		case "webp":
			args = append(args, "-c:v", "libwebp", "-q:v", strconv.Itoa(quality))
		case "avif":
			args = append(args, "-c:v", "libaom-av1", "-crf", strconv.Itoa(avifCRF(quality)), "-b:v", "0")
		case "gif", "apng":
			args = append(args, "-frames:v", "1")
		default:
			return nil, fmt.Errorf("unsupported format: %s", req.Format.ID)
		}
	default:
		return nil, errors.New("unknown mode")
	}

	if req.ShowProgress {
		args = append(args, "-progress", "pipe:1", "-nostats")
	}

	args = append(args, outputPath)
	return args, nil
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func pngCompressionLevel(quality int) int {
	normalized := clamp(quality, 1, 100)
	return 9 - int(float64(normalized-1)/99.0*9.0)
}

func jpegQScale(quality int) int {
	normalized := clamp(quality, 1, 100)
	return 31 - int(float64(normalized-1)/99.0*29.0)
}

func avifCRF(quality int) int {
	normalized := clamp(quality, 1, 100)
	return 63 - int(float64(normalized-1)/99.0*63.0)
}
