package formats

import (
	"fmt"
	"strings"
)

type Format struct {
	ID          string
	Ext         string
	Description string
	Animated    bool
	Lossy       bool
}

var allFormats = []Format{
	{
		ID:          "apng",
		Ext:         "apng",
		Description: "Animated PNG. Good animation quality and alpha support. Recommended for animation.",
		Animated:    true,
		Lossy:       false,
	},
	{
		ID:          "avif",
		Ext:         "avif",
		Description: "AVIF. Excellent compression for still images; slower to encode.",
		Animated:    false,
		Lossy:       true,
	},
	{
		ID:          "gif",
		Ext:         "gif",
		Description: "GIF. Wide support but limited colors; large files for complex content.",
		Animated:    true,
		Lossy:       true,
	},
	{
		ID:          "jpeg",
		Ext:         "jpg",
		Description: "JPEG. Good for photos; no transparency.",
		Animated:    false,
		Lossy:       true,
	},
	{
		ID:          "png",
		Ext:         "png",
		Description: "PNG. Lossless stills with transparency; larger files.",
		Animated:    false,
		Lossy:       false,
	},
	{
		ID:          "webp",
		Ext:         "webp",
		Description: "WebP. Good compression; supports animation and transparency.",
		Animated:    true,
		Lossy:       true,
	},
}

func All() []Format {
	out := make([]Format, len(allFormats))
	copy(out, allFormats)
	return out
}

func Animated() []Format {
	var out []Format
	for _, f := range allFormats {
		if f.Animated {
			out = append(out, f)
		}
	}
	return out
}

func Parse(id string) (Format, error) {
	normalized := strings.ToLower(strings.TrimSpace(id))
	for _, f := range allFormats {
		if f.ID == normalized {
			return f, nil
		}
	}
	return Format{}, fmt.Errorf("unsupported format: %s", id)
}

func MustParse(id string) Format {
	f, err := Parse(id)
	if err != nil {
		panic(err)
	}
	return f
}

func IsSupported(id string) bool {
	_, err := Parse(id)
	return err == nil
}

func IDs() []string {
	out := make([]string, 0, len(allFormats))
	for _, f := range allFormats {
		out = append(out, f.ID)
	}
	return out
}
