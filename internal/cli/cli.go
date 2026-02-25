package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"image-converter/internal/convert"
	"image-converter/internal/ffmpeg"
)

type Config struct {
	Input       string
	Format      string
	OutputDir   string
	Quality     int
	TargetSize  int64
	TargetInput string
	Recursive   bool
	Animated    bool
	Still       bool
	FPS         int
	Duration    int
	MaxDim      int
	Interactive bool
}

func Run(ctx context.Context) int {
	cfg := Config{}

	flag.StringVar(&cfg.Input, "input", "", "input file or directory")
	flag.StringVar(&cfg.Format, "format", "", "output format (apng, avif, gif, jpeg, png, webp)")
	flag.StringVar(&cfg.OutputDir, "output-dir", "", "output directory (default: same as input)")
	flag.IntVar(&cfg.Quality, "quality", convert.DefaultQuality, "quality for lossy formats (1-100)")
	flag.StringVar(&cfg.TargetInput, "target-size", "", "target output size (e.g. 1.5MB, 900KB)")
	flag.BoolVar(&cfg.Recursive, "recursive", false, "scan directories recursively")
	flag.BoolVar(&cfg.Animated, "animated", false, "force animated output when possible")
	flag.BoolVar(&cfg.Still, "still", false, "force still output for video inputs")
	flag.IntVar(&cfg.FPS, "fps", convert.DefaultFPS, "frames per second for animated outputs")
	flag.IntVar(&cfg.Duration, "duration", convert.DefaultDuration, "duration in seconds for animated outputs")
	flag.IntVar(&cfg.MaxDim, "max-dim", 0, "max pixel dimension (animated outputs default to 1280 when unset)")
	flag.BoolVar(&cfg.Interactive, "interactive", false, "run in interactive mode")

	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "image-converter converts images and videos into web-friendly image formats.")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Usage:")
		fmt.Fprintln(os.Stderr, "  image-converter [--interactive] [--input path] [--format fmt]")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Flags:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Examples:")
		fmt.Fprintln(os.Stderr, "  image-converter")
		fmt.Fprintln(os.Stderr, "  image-converter --input photo.jpg --format webp")
		fmt.Fprintln(os.Stderr, "  image-converter --input ./clips --format apng --recursive")
	}

	flag.Parse()

	if err := ffmpeg.CheckDependencies(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if cfg.TargetInput != "" {
		size, err := ParseSize(cfg.TargetInput)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		cfg.TargetSize = size
	}

	if cfg.Animated && cfg.Still {
		fmt.Fprintln(os.Stderr, "cannot use --animated and --still together")
		return 1
	}

	if shouldRunInteractive(cfg) {
		if err := RunInteractive(ctx, cfg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}

	if strings.TrimSpace(cfg.Input) == "" {
		fmt.Fprintln(os.Stderr, "--input is required when not running interactively")
		return 1
	}

	if err := RunNonInteractive(ctx, cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return 0
}

func shouldRunInteractive(cfg Config) bool {
	if cfg.Interactive {
		return true
	}
	return flag.CommandLine.NFlag() == 0
}
