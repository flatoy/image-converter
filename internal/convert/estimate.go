package convert

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"image-converter/internal/ffmpeg"
)

type ProgressFunc func(step int, total int, label string)

func EstimateStillSize(req Request) (int64, error) {
	if req.Mode != ModeStill {
		return 0, errors.New("estimate still requires still mode")
	}

	tempDir := os.TempDir()
	base := filepath.Base(req.InputPath)
	tmp := filepath.Join(tempDir, fmt.Sprintf("image-converter-estimate-%s.%s", trimExt(base), req.Format.Ext))

	sampleReq := req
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
	return size, nil
}

func IsLossyFormat(formatID string) bool {
	switch formatID {
	case "jpeg", "webp", "avif", "gif":
		return true
	default:
		return false
	}
}

func TuneQualityForTarget(req Request, targetBytes int64, progress ProgressFunc) (Request, int64, error) {
	if req.Mode != ModeStill {
		return req, 0, errors.New("target size tuning requires still mode")
	}
	if !IsLossyFormat(req.Format.ID) {
		return req, 0, fmt.Errorf("target size is only supported for lossy formats; got %s", req.Format.ID)
	}
	if targetBytes <= 0 {
		return req, 0, errors.New("target size must be positive")
	}

	minQ := 10
	maxQ := 95
	bestQ := minQ
	var bestSize int64 = -1

	totalSteps := 7
	for i := 0; i < totalSteps; i++ {
		if progress != nil {
			progress(i+1, totalSteps, "quality")
		}
		mid := (minQ + maxQ) / 2
		candidate := req
		candidate.Quality = mid
		size, err := EstimateStillSize(candidate)
		if err != nil {
			return req, 0, err
		}

		if size <= targetBytes {
			bestQ = mid
			bestSize = size
			minQ = mid + 1
		} else {
			maxQ = mid - 1
		}
	}

	if bestSize == -1 {
		if progress != nil {
			progress(totalSteps, totalSteps, "quality")
		}
		candidate := req
		candidate.Quality = minQ
		size, err := EstimateStillSize(candidate)
		if err != nil {
			return req, 0, err
		}
		candidate.Quality = minQ
		return candidate, size, nil
	}

	final := req
	final.Quality = bestQ
	return final, bestSize, nil
}

func TuneMaxDimForTarget(req Request, targetBytes int64, progress ProgressFunc) (Request, int64, error) {
	if req.Mode != ModeAnimated {
		return req, 0, errors.New("target size tuning requires animated mode")
	}
	if targetBytes <= 0 {
		return req, 0, errors.New("target size must be positive")
	}

	maxDim := resolveMaxDim(req, DefaultMaxDim)
	minDim := 320
	if maxDim < minDim {
		minDim = maxDim
	}

	bestDim := minDim
	var bestSize int64 = -1
	low := minDim
	high := maxDim

	totalSteps := 6
	for i := 0; i < totalSteps; i++ {
		if progress != nil {
			progress(i+1, totalSteps, "max-dim")
		}
		mid := (low + high) / 2
		candidate := req
		candidate.MaxDim = mid
		size, err := EstimateAnimatedSize(context.Background(), candidate, 2)
		if err != nil {
			return req, 0, err
		}

		if size <= targetBytes {
			bestDim = mid
			bestSize = size
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	final := req
	final.MaxDim = bestDim
	return final, bestSize, nil
}

func TuneMaxDimForTargetStill(req Request, targetBytes int64, progress ProgressFunc) (Request, int64, error) {
	if req.Mode != ModeStill {
		return req, 0, errors.New("target size tuning requires still mode")
	}
	if targetBytes <= 0 {
		return req, 0, errors.New("target size must be positive")
	}

	maxDim := resolveMaxDim(req, DefaultMaxDim)
	minDim := 320
	if maxDim < minDim {
		minDim = maxDim
	}

	bestDim := minDim
	var bestSize int64 = -1
	low := minDim
	high := maxDim

	totalSteps := 6
	for i := 0; i < totalSteps; i++ {
		if progress != nil {
			progress(i+1, totalSteps, "max-dim")
		}
		mid := (low + high) / 2
		candidate := req
		candidate.MaxDim = mid
		size, err := EstimateStillSize(candidate)
		if err != nil {
			return req, 0, err
		}

		if size <= targetBytes {
			bestDim = mid
			bestSize = size
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	final := req
	final.MaxDim = bestDim
	return final, bestSize, nil
}

func resolveMaxDim(req Request, fallback int) int {
	if req.MaxDim > 0 {
		return req.MaxDim
	}
	maxInput := req.InputWidth
	if req.InputHeight > maxInput {
		maxInput = req.InputHeight
	}
	if maxInput > 0 {
		return maxInput
	}
	return fallback
}
