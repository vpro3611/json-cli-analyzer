package helpers

import (
	"fmt"
	"os"
	"path/filepath"
)

func CreadeDirectoryAndFile() (string, error) {
	err := os.MkdirAll("logs", 0755)
	if err != nil {
		return "", fmt.Errorf("failed creating log dir")

	}
	f, err := os.OpenFile("./logs/log.json", os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return "", fmt.Errorf("failed creating log file (%w)", err)
	}
	pathName, err := filepath.Abs(f.Name())
	if err != nil {
		return "", fmt.Errorf("failed to retrieve path: (%w)", err)
	}
	defer f.Close()
	return pathName, nil
}
