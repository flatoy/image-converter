package ffmpeg

import (
	"errors"
	"fmt"
	"os/exec"
)

var (
	ErrFFmpegMissing  = errors.New("ffmpeg not found in PATH")
	ErrFFprobeMissing = errors.New("ffprobe not found in PATH")
)

func CheckDependencies() error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return ErrFFmpegMissing
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return ErrFFprobeMissing
	}
	return nil
}

func NewCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("ffmpeg", args...)
	return cmd
}

func ProbeCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("ffprobe", args...)
	return cmd
}

func WrapExecError(tool string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s failed: %w", tool, err)
}
