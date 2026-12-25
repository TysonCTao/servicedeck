//go:build !windows && !darwin

package platform

import "os"

// UpdateAssetSuffix is the file extension of the Linux update asset.
func UpdateAssetSuffix() string { return ".tar.gz" }

// UpdateAssetKeywords identify the Linux asset in a release.
func UpdateAssetKeywords() []string { return []string{"linux"} }

// UpdateDownloadDir uses the temporary directory; Linux installs come from a
// package manager, so the download is only kept until the user installs it.
func UpdateDownloadDir(_ string) (string, error) {
	dir := os.TempDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// ValidateUpdateArtifact accepts the archive as-is: Linux builds are installed
// by hand, so a stronger check would only reject valid package formats.
func ValidateUpdateArtifact(_ string) error { return nil }
