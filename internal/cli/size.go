package cli

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseSize(input string) (int64, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, nil
	}

	upper := strings.ToUpper(trimmed)
	multiplier := int64(1)

	switch {
	case strings.HasSuffix(upper, "GB"):
		multiplier = 1024 * 1024 * 1024
		upper = strings.TrimSuffix(upper, "GB")
	case strings.HasSuffix(upper, "MB"):
		multiplier = 1024 * 1024
		upper = strings.TrimSuffix(upper, "MB")
	case strings.HasSuffix(upper, "KB"):
		multiplier = 1024
		upper = strings.TrimSuffix(upper, "KB")
	case strings.HasSuffix(upper, "B"):
		multiplier = 1
		upper = strings.TrimSuffix(upper, "B")
	}

	value, err := strconv.ParseFloat(strings.TrimSpace(upper), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid size: %s", input)
	}

	if value <= 0 {
		return 0, fmt.Errorf("size must be positive: %s", input)
	}

	return int64(value * float64(multiplier)), nil
}
