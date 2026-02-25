package cli

import (
	"context"
	"fmt"

	"image-converter/internal/convert"
)

func applyTargetSize(req convert.Request, target int64) (convert.Request, int64, error) {
	switch req.Mode {
	case convert.ModeAnimated:
		return convert.TuneMaxDimForTarget(req, target)
	case convert.ModeStill:
		if convert.IsLossyFormat(req.Format.ID) {
			return convert.TuneQualityForTarget(req, target)
		}
		return convert.TuneMaxDimForTargetStill(req, target)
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
