//go:build darwin

package platform

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"servicedeck/internal/i18n"
)

// UpdateAssetSuffix is the file extension of the macOS update asset. Updates
// ship as a zip so the helper can unpack and re-sign the whole bundle.
func UpdateAssetSuffix() string { return ".zip" }

// UpdateAssetKeywords identify the macOS asset in a release. "darwin" is
// accepted for builds produced by the Go toolchain naming.
func UpdateAssetKeywords() []string { return []string{"macos", "darwin"} }

// UpdateDownloadDir keeps updates outside the .app bundle: writing inside the
// bundle would change its signature. The cache directory is per-user and safe to
// delete.
func UpdateDownloadDir(_ string) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "ServiceDeck", "updates")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// ValidateUpdateArtifact rejects a download that is not a zip archive.
func ValidateUpdateArtifact(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return errors.New(i18n.Tf(i18n.KeyUpdateInvalidExecutable))
	}
	defer file.Close()
	header := make([]byte, 4)
	if _, err := io.ReadFull(file, header); err != nil ||
		header[0] != 'P' || header[1] != 'K' || header[2] != 3 || header[3] != 4 {
		return errors.New(i18n.Tf(i18n.KeyUpdateInvalidExecutable))
	}
	return nil
}
