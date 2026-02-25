package convert

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func runWithProgress(cmd commandRunner, inputPath string, totalSec float64) error {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	label := filepath.Base(inputPath)
	if err := cmd.Start(); err != nil {
		return err
	}

	done := make(chan struct{})
	go func() {
		parseProgress(stdout, label, totalSec)
		close(done)
	}()

	err = cmd.Wait()
	<-done
	return err
}

type commandRunner interface {
	StdoutPipe() (io.ReadCloser, error)
	Start() error
	Wait() error
}

func parseProgress(r io.Reader, label string, totalSec float64) {
	scanner := bufio.NewScanner(r)
	lastPrint := time.Now()
	var lastOut float64

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "out_time_ms=") {
			value := strings.TrimPrefix(line, "out_time_ms=")
			ms, err := strconv.ParseFloat(value, 64)
			if err != nil {
				continue
			}
			lastOut = ms / 1000000.0
		} else if strings.HasPrefix(line, "out_time_us=") {
			value := strings.TrimPrefix(line, "out_time_us=")
			us, err := strconv.ParseFloat(value, 64)
			if err != nil {
				continue
			}
			lastOut = us / 1000000.0
		} else if strings.HasPrefix(line, "out_time=") {
			value := strings.TrimPrefix(line, "out_time=")
			if parsed := parseTimecode(value); parsed > 0 {
				lastOut = parsed
			}
		} else if strings.HasPrefix(line, "progress=end") {
			printProgress(label, lastOut, totalSec, true)
			fmt.Fprintln(os.Stderr)
			return
		}

		if time.Since(lastPrint) > 150*time.Millisecond {
			printProgress(label, lastOut, totalSec, false)
			lastPrint = time.Now()
		}
	}

	if lastOut > 0 {
		printProgress(label, lastOut, totalSec, true)
		fmt.Fprintln(os.Stderr)
	}
}

func printProgress(label string, currentSec float64, totalSec float64, done bool) {
	if totalSec > 0 {
		percent := (currentSec / totalSec) * 100
		if percent > 100 {
			percent = 100
		}
		status := fmt.Sprintf("%s %.0f%%", label, percent)
		if done {
			status = fmt.Sprintf("%s 100%%", label)
		}
		fmt.Fprintf(os.Stderr, "\r%s", status)
		return
	}

	status := fmt.Sprintf("%s %s", label, formatTime(currentSec))
	if done {
		status = fmt.Sprintf("%s done", label)
	}
	fmt.Fprintf(os.Stderr, "\r%s", status)
}

func formatTime(seconds float64) string {
	total := int(seconds + 0.5)
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60

	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

func parseTimecode(value string) float64 {
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return 0
	}

	h, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0
	}
	m, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return 0
	}
	s, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return 0
	}

	return h*3600 + m*60 + s
}

func resolveTotalSeconds(req Request) float64 {
	if req.Mode != ModeAnimated {
		return 0
	}

	total := float64(req.Duration)
	if req.InputDurationSec > 0 && req.InputDurationSec < total {
		total = req.InputDurationSec
	}
	return total
}
