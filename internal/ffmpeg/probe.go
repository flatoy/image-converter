package ffmpeg

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type ProbeResult struct {
	Streams []StreamInfo `json:"streams"`
	Format  FormatInfo   `json:"format"`
}

type StreamInfo struct {
	CodecType    string `json:"codec_type"`
	CodecName    string `json:"codec_name"`
	NbFrames     string `json:"nb_frames"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Duration     string `json:"duration"`
	AvgFrameRate string `json:"avg_frame_rate"`
	RFrameRate   string `json:"r_frame_rate"`
}

type FormatInfo struct {
	FormatName string `json:"format_name"`
	Duration   string `json:"duration"`
	Size       string `json:"size"`
	BitRate    string `json:"bit_rate"`
}

type MediaKind int

const (
	MediaUnknown MediaKind = iota
	MediaImage
	MediaAnimatedImage
	MediaVideo
)

type MediaInfo struct {
	Kind        MediaKind
	DurationSec float64
	HasVideo    bool
	HasAudio    bool
	Width       int
	Height      int
	FormatName  string
}

func Probe(path string) (ProbeResult, error) {
	cmd := ProbeCommand(
		"-v", "error",
		"-print_format", "json",
		"-show_streams",
		"-show_format",
		path,
	)
	output, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ProbeResult{}, fmt.Errorf("ffprobe error: %s", strings.TrimSpace(string(ee.Stderr)))
		}
		return ProbeResult{}, WrapExecError("ffprobe", err)
	}

	var result ProbeResult
	if err := json.Unmarshal(output, &result); err != nil {
		return ProbeResult{}, fmt.Errorf("ffprobe parse error: %w", err)
	}
	return result, nil
}

func Classify(result ProbeResult) MediaInfo {
	info := MediaInfo{
		Kind:       MediaUnknown,
		FormatName: strings.ToLower(result.Format.FormatName),
	}

	for _, stream := range result.Streams {
		switch strings.ToLower(stream.CodecType) {
		case "video":
			info.HasVideo = true
			if info.Width == 0 && stream.Width > 0 {
				info.Width = stream.Width
			}
			if info.Height == 0 && stream.Height > 0 {
				info.Height = stream.Height
			}
		case "audio":
			info.HasAudio = true
		}
	}

	info.DurationSec = parseFloat(result.Format.Duration)

	if !info.HasVideo {
		info.Kind = MediaUnknown
		return info
	}

	if isAnimatedImage(result, info) {
		info.Kind = MediaAnimatedImage
		return info
	}

	if isVideoContainer(info.FormatName) || info.HasAudio {
		info.Kind = MediaVideo
		return info
	}

	info.Kind = MediaImage
	return info
}

func parseFloat(value string) float64 {
	if value == "" {
		return 0
	}
	out, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return out
}

func parseInt(value string) int {
	if value == "" {
		return 0
	}
	out, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return out
}

func isAnimatedImage(result ProbeResult, info MediaInfo) bool {
	formatName := info.FormatName
	if formatName == "" {
		return false
	}
	if !(strings.Contains(formatName, "gif") || strings.Contains(formatName, "apng") || strings.Contains(formatName, "webp")) {
		return false
	}
	if info.DurationSec > 0 {
		return true
	}

	for _, stream := range result.Streams {
		if strings.ToLower(stream.CodecType) != "video" {
			continue
		}
		if parseInt(stream.NbFrames) > 1 {
			return true
		}
		if parseFloat(stream.Duration) > 0 {
			return true
		}
	}

	return false
}

func isVideoContainer(formatName string) bool {
	tokens := []string{
		"mp4",
		"mov",
		"m4v",
		"mkv",
		"webm",
		"ogg",
		"ogv",
		"avi",
		"wmv",
		"flv",
		"ts",
		"m2ts",
		"3gp",
		"3g2",
		"mjpeg",
	}
	for _, token := range tokens {
		if strings.Contains(formatName, token) {
			return true
		}
	}
	return false
}
