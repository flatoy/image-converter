package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"image-converter/internal/convert"
)

func applyTargetSize(req convert.Request, target int64) (convert.Request, int64, error) {
	progress := newEstimateProgress("Estimating size")
	switch req.Mode {
	case convert.ModeAnimated:
		return convert.TuneMaxDimForTarget(req, target, progress)
	case convert.ModeStill:
		if convert.IsLossyFormat(req.Format.ID) {
			return convert.TuneQualityForTarget(req, target, progress)
		}
		return convert.TuneMaxDimForTargetStill(req, target, progress)
	default:
		return req, 0, fmt.Errorf("unknown mode for target size")
	}
}

func estimateSize(ctx context.Context, req convert.Request) (int64, error) {
	switch req.Mode {
	case convert.ModeAnimated:
		return convert.EstimateAnimatedSize(ctx, req, 2)
	case convert.ModeStill:
		return convert.EstimateStillSize(req)
	default:
		return 0, fmt.Errorf("unknown mode for estimate")
	}
}

func formatBytes(size int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)

	switch {
	case size >= gb:
		return fmt.Sprintf("%.2f GB", float64(size)/float64(gb))
	case size >= mb:
		return fmt.Sprintf("%.2f MB", float64(size)/float64(mb))
	case size >= kb:
		return fmt.Sprintf("%.2f KB", float64(size)/float64(kb))
	default:
		return fmt.Sprintf("%d B", size)
	}
}

func newEstimateProgress(prefix string) convert.ProgressFunc {
	return func(step int, total int, label string) {
		if total <= 0 {
			return
		}
		bar := renderBar(step, total, 20)
		message := fmt.Sprintf("%s %s %d/%d", prefix, bar, step, total)
		if label != "" {
			message = fmt.Sprintf("%s (%s)", message, label)
		}
		fmt.Fprintf(os.Stderr, "\r%s", message)
		if step >= total {
			fmt.Fprintln(os.Stderr)
		}
	}
}

func renderBar(step int, total int, width int) string {
	if width <= 0 {
		return "[]"
	}
	if total <= 0 {
		return "[]"
	}
	if step < 0 {
		step = 0
	}
	if step > total {
		step = total
	}
	filled := int(float64(step) / float64(total) * float64(width))
	if filled > width {
		filled = width
	}
	return fmt.Sprintf("[%s%s]", strings.Repeat("#", filled), strings.Repeat("-", width-filled))
}
