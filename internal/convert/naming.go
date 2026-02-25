package convert

import (
	"fmt"
	"os"
	"path/filepath"
)

func OutputPath(inputPath string, outputDir string, ext string) (string, error) {
	base := filepath.Base(inputPath)
	name := trimExt(base)

	dir := outputDir
	if dir == "" {
		dir = filepath.Dir(inputPath)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	candidate := filepath.Join(dir, fmt.Sprintf("%s.%s", name, ext))
	if _, err := os.Stat(candidate); err != nil {
		if os.IsNotExist(err) {
			return candidate, nil
		}
		return "", err
	}

	for i := 1; ; i++ {
		candidate = filepath.Join(dir, fmt.Sprintf("%s-%d.%s", name, i, ext))
		if _, err := os.Stat(candidate); err != nil {
			if os.IsNotExist(err) {
				return candidate, nil
			}
			return "", err
		}
	}
}

func trimExt(name string) string {
	ext := filepath.Ext(name)
	if ext == "" {
		return name
	}
	return name[:len(name)-len(ext)]
}
