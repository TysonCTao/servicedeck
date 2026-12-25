package app

import (
	"bytes"
	"strings"
	"testing"

	"servicedeck/internal/domain"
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

func TestUpdateDownloadProgressWriterReportsThrottledProgress(t *testing.T) {
	var output bytes.Buffer
	var reports []int64
	writer := &updateDownloadProgressWriter{
		writer: &output,
		total:  10,
		report: func(downloaded int64) {
			reports = append(reports, downloaded)
		},
	}
	if _, err := writer.Write([]byte("12345")); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write([]byte("67890")); err != nil {
		t.Fatal(err)
	}
	if output.String() != "1234567890" {
		t.Fatalf("wrapped writer output = %q, want all bytes", output.String())
	}
	if len(reports) != 2 || reports[0] != 5 || reports[1] != 10 {
		t.Fatalf("progress reports = %v, want [5 10]", reports)
	}
}

func TestSetUpdateProgressCalculatesPercent(t *testing.T) {
	app := &App{}
	app.setUpdateProgress(domain.UpdateProgress{
		Active:     true,
		Phase:      updatePhaseDownloading,
		Downloaded: 5,
		Total:      10,
	})
	progress := app.GetUpdateProgress()
	if progress.Percent != 50 || !progress.Active || progress.Phase != updatePhaseDownloading {
		t.Fatalf("update progress = %+v, want active downloading at 50%%", progress)
	}
}
