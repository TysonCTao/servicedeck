package app

import (
	"strings"
	"testing"
)

func TestSelectUpdateAssetChoosesWindowsExecutable(t *testing.T) {
	assets := []githubReleaseAsset{
		{Name: "ServiceDeck-v0.2.0-windows-amd64.zip", BrowserDownloadURL: "https://example.com/ServiceDeck.zip"},
		{Name: "ServiceDeck-v0.2.0-windows-amd64.exe", BrowserDownloadURL: "https://example.com/ServiceDeck.exe", Size: 123},
	}
	asset, err := selectUpdateAsset(assets)
	if err != nil {
		t.Fatalf("selectUpdateAsset returned error: %v", err)
	}
	if asset.Name != "ServiceDeck-v0.2.0-windows-amd64.exe" {
		t.Fatalf("selected asset = %q, want executable", asset.Name)
	}
}

func TestSelectUpdateAssetRejectsMissingExecutable(t *testing.T) {
	assets := []githubReleaseAsset{
		{Name: "ServiceDeck-v0.2.0-windows-amd64.zip", BrowserDownloadURL: "https://example.com/ServiceDeck.zip"},
	}
	if _, err := selectUpdateAsset(assets); err == nil {
		t.Fatal("selectUpdateAsset accepted a release without a Windows executable")
	}
}

func TestNormalizeSHA256Digest(t *testing.T) {
	digest := strings.Repeat("a", 64)
	if got := normalizeSHA256Digest("SHA256:" + strings.ToUpper(digest)); got != digest {
		t.Fatalf("normalizeSHA256Digest = %q, want %q", got, digest)
	}
	if got := normalizeSHA256Digest("not-a-digest"); got != "" {
		t.Fatalf("normalizeSHA256Digest accepted an invalid digest: %q", got)
	}
}
