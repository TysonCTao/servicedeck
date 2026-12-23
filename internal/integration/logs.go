package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"servicedeck/internal/command"
	"servicedeck/internal/domain"
)

const MaxLogTailBytes int64 = 64 * 1024

func ResolveLogPath(item domain.ManagedService) (string, error) {
	logPath := strings.TrimSpace(item.LogPath)
	if logPath == "" {
		return "", fmt.Errorf("%s log path is not configured", item.Name)
	}
	if filepath.IsAbs(logPath) {
		return logPath, nil
	}

	baseDir := strings.TrimSpace(item.WorkingDir)
	if baseDir == "" {
		baseDir = filepath.Dir(strings.TrimSpace(item.Path))
	}
	if strings.TrimSpace(baseDir) == "" {
		return "", fmt.Errorf("%s log path requires a working directory", item.Name)
	}
	return filepath.Join(baseDir, logPath), nil
}

func ReadTail(path string, maxBytes int64) (string, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", "", err
	}

	size := info.Size()
	offset := int64(0)
	if size > maxBytes {
		offset = size - maxBytes
	}

	buffer := make([]byte, size-offset)
	if _, err := file.ReadAt(buffer, offset); err != nil && offset != 0 {
		return "", "", err
	}
	if offset > 0 {
		if idx := strings.IndexByte(string(buffer), '\n'); idx >= 0 && idx+1 < len(buffer) {
			buffer = buffer[idx+1:]
		}
	}

	return command.DecodeOutput(buffer), info.ModTime().Format("2006-01-02 15:04:05"), nil
}
