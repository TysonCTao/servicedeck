//go:build windows

package platform

import (
	"errors"
	"io"
	"os"

	"servicedeck/internal/i18n"
)

// UpdateAssetSuffix is the file extension of the Windows update asset.
func UpdateAssetSuffix() string { return ".exe" }

// UpdateAssetKeywords identify the Windows asset in a release.
func UpdateAssetKeywords() []string { return []string{"windows"} }

// UpdateDownloadDir keeps the downloaded executable next to the running one, so
// the replacement helper can move it with a same-volume rename.
func UpdateDownloadDir(executableDir string) (string, error) { return executableDir, nil }

// ValidateUpdateArtifact rejects a download that is not a Windows executable.
func ValidateUpdateArtifact(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return errors.New(i18n.Tf(i18n.KeyUpdateInvalidExecutable))
	}
	defer file.Close()
	header := make([]byte, 2)
	if _, err := io.ReadFull(file, header); err != nil || header[0] != 'M' || header[1] != 'Z' {
		return errors.New(i18n.Tf(i18n.KeyUpdateInvalidExecutable))
	}
	return nil
}
