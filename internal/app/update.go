package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	wailsnotifications "github.com/wailsapp/wails/v3/pkg/services/notifications"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/platform"
)

const (
	updateLatestReleaseURL = "https://api.github.com/repos/TysonCTao/servicedeck/releases/latest"
	updateCheckTimeout     = 10 * time.Second
	updateDownloadTimeout  = 15 * time.Minute
	updateCheckDelay       = 5 * time.Second
	updateCheckInterval    = 24 * time.Hour
	updateNotificationID   = "servicedeck-update-available"

	// Retry policy. The release lookup gets a single quick repeat so a flaky
	// proxy does not make the window wait, while the asset download is larger
	// and slower and gets three attempts with an exponential backoff of 1s and
	// then 2s before the failure is reported.
	updateCheckAttempts      = 2
	updateCheckRetryDelay    = 500 * time.Millisecond
	updateDownloadAttempts   = 3
	updateDownloadRetryDelay = time.Second
)

type githubRelease struct {
	TagName     string               `json:"tag_name"`
	Name        string               `json:"name"`
	HtmlURL     string               `json:"html_url"`
	PublishedAt string               `json:"published_at"`
	Assets      []githubReleaseAsset `json:"assets"`
}

type githubReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
}

// GetAppVersion returns the version currently running.
func (a *App) GetAppVersion() string {
	return domain.AppVersion
}

// GetUpdateStatus returns the result of the most recent successful update
// check without making a new network request.
func (a *App) GetUpdateStatus() domain.UpdateStatus {
	a.mu.RLock()
	defer a.mu.RUnlock()
	status := a.updateStatus
	if status.CurrentVersion == "" {
		status.CurrentVersion = domain.AppVersion
	}
	return status
}

// CheckForUpdates queries the latest GitHub Release and compares it with the
// running version. The result is remembered for GetUpdateStatus.
func (a *App) CheckForUpdates() (domain.UpdateStatus, error) {
	a.updateCheckMu.Lock()
	defer a.updateCheckMu.Unlock()

	release, err := fetchLatestRelease()
	if err != nil {
		return domain.UpdateStatus{CurrentVersion: domain.AppVersion}, err
	}
	status := buildUpdateStatus(release)

	a.mu.Lock()
	a.updateStatus = status
	a.mu.Unlock()
	return status, nil
}

// StartUpdateChecker starts the background update check loop. It waits a few
// seconds after startup before the first check and then checks once a day when
// AutoCheckUpdates is enabled. Only the first call has any effect.
//
//wails:ignore
func (a *App) StartUpdateChecker() {
	a.updateCheckerOnce.Do(func() {
		go func() {
			timer := time.NewTimer(updateCheckDelay)
			defer timer.Stop()
			<-timer.C
			a.runScheduledUpdateCheck()
			ticker := time.NewTicker(updateCheckInterval)
			defer ticker.Stop()
			for range ticker.C {
				a.runScheduledUpdateCheck()
			}
		}()
	})
}

func (a *App) runScheduledUpdateCheck() {
	a.mu.RLock()
	enabled := a.basicSettings.AutoCheckUpdates
	a.mu.RUnlock()
	if !enabled {
		return
	}
	status, err := a.CheckForUpdates()
	if err != nil || !status.HasUpdate {
		return
	}
	a.notifyUpdateAvailable(status)
}

func (a *App) notifyUpdateAvailable(status domain.UpdateStatus) {
	a.mu.Lock()
	if a.notifiedUpdateVersion == status.LatestVersion {
		a.mu.Unlock()
		return
	}
	a.notifiedUpdateVersion = status.LatestVersion
	a.mu.Unlock()

	if a.notifier == nil {
		return
	}
	lang := a.currentLang()
	_ = a.notifier.SendNotification(wailsnotifications.NotificationOptions{
		ID:    updateNotificationID,
		Title: i18n.T(lang, i18n.KeyUpdateAvailableTitle),
		Body:  i18n.T(lang, i18n.KeyUpdateAvailableBody, status.LatestVersion, status.CurrentVersion),
		Sound: &wailsnotifications.NotificationSound{Silent: true},
	})
}

// DownloadAndInstallUpdate downloads the Windows executable from the latest
// GitHub Release, verifies it when GitHub provides a digest, and starts a
// helper that replaces this executable and relaunches it after the app exits.
func (a *App) DownloadAndInstallUpdate() (err error) {
	a.updateInstallMu.Lock()
	defer a.updateInstallMu.Unlock()

	if !platform.SelfUpdateSupported() {
		return errors.New(i18n.Tf(i18n.KeyUpdatePlatformUnsupported))
	}

	a.setUpdateProgress(domain.UpdateProgress{Active: true, Phase: updatePhasePreparing})
	defer func() {
		if err != nil {
			a.failUpdateProgress(err)
		}
	}()

	release, err := fetchLatestRelease()
	if err != nil {
		return err
	}
	latestVersion := strings.TrimSpace(release.TagName)
	if !domain.IsNewerVersion(domain.AppVersion, latestVersion) {
		return errors.New(i18n.Tf(i18n.KeyUpdateAlreadyLatest))
	}
	asset, err := selectUpdateAsset(release.Assets)
	if err != nil {
		return err
	}
	executablePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateLocateProgramFailed), err)
	}
	executablePath, err = filepath.Abs(executablePath)
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateLocateProgramFailed), err)
	}
	executableDir := filepath.Dir(executablePath)
	downloadDir, err := platform.UpdateDownloadDir(executableDir)
	if err != nil {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateWriteProgramDirFailed), err)
	}

	// Offer the release page as a manual fallback when the app cannot reach the
	// asset itself, which is common behind a proxy that only allows browsers.
	manualURL := strings.TrimSpace(release.HtmlURL)
	if manualURL == "" {
		manualURL = asset.BrowserDownloadURL
	}
	downloadedFile, err := a.downloadUpdateAsset(asset, downloadDir, manualURL, latestVersion)
	if err != nil {
		return err
	}
	progress := a.GetUpdateProgress()
	progress.Active = true
	progress.Phase = updatePhasePreparing
	progress.Version = latestVersion
	progress.Error = ""
	a.setUpdateProgress(progress)

	status := buildUpdateStatus(release)
	if err := platform.LaunchUpdateReplacement(os.Getpid(), downloadedFile, executablePath, executableDir); err != nil {
		_ = os.Remove(downloadedFile)
		return err
	}

	a.mu.Lock()
	a.updateStatus = status
	a.mu.Unlock()
	progress = a.GetUpdateProgress()
	progress.Active = true
	progress.Phase = updatePhaseRestarting
	progress.Version = latestVersion
	a.setUpdateProgress(progress)
	go func() {
		time.Sleep(900 * time.Millisecond)
		a.quitApplication()
	}()
	// If Wails' main loop cannot finish quitting (for example while the webview
	// is still handling the update RPC), the old executable must still exit so
	// the replacement helper can unlock and replace it. The helper waits for
	// this process first, so this watchdog only runs after the update has been
	// handed off.
	time.AfterFunc(5*time.Second, func() { os.Exit(0) })
	return nil
}

func (a *App) notifyUpdateInstallFailure(err error) {
	if a.notifier == nil || err == nil {
		return
	}
	_ = a.notifier.SendNotification(wailsnotifications.NotificationOptions{
		ID:    "servicedeck-update-failed",
		Title: i18n.T(a.currentLang(), i18n.KeyUpdateFailedTitle),
		Body:  err.Error(),
		Sound: &wailsnotifications.NotificationSound{Silent: true},
	})
}

func buildUpdateStatus(release githubRelease) domain.UpdateStatus {
	latestVersion := strings.TrimSpace(release.TagName)
	return domain.UpdateStatus{
		CurrentVersion: domain.AppVersion,
		LatestVersion:  latestVersion,
		HasUpdate:      domain.IsNewerVersion(domain.AppVersion, latestVersion),
		ReleaseName:    strings.TrimSpace(release.Name),
		ReleaseUrl:     strings.TrimSpace(release.HtmlURL),
		PublishedAt:    strings.TrimSpace(release.PublishedAt),
		CheckedAt:      time.Now().Format("2006-01-02 15:04:05"),
		CanSelfInstall: platform.SelfUpdateSupported(),
	}
}

func selectUpdateAsset(assets []githubReleaseAsset) (githubReleaseAsset, error) {
	suffix := platform.UpdateAssetSuffix()
	keywords := platform.UpdateAssetKeywords()
	matches := func(asset githubReleaseAsset, requireArch bool) bool {
		if !strings.HasPrefix(strings.ToLower(asset.BrowserDownloadURL), "https://") {
			return false
		}
		name := strings.ToLower(asset.Name)
		if !strings.HasSuffix(name, suffix) {
			return false
		}
		if requireArch && !strings.Contains(name, strings.ToLower(runtime.GOARCH)) {
			return false
		}
		for _, keyword := range keywords {
			if strings.Contains(name, keyword) {
				return true
			}
		}
		return false
	}
	// Prefer the asset built for this architecture, then accept any asset for
	// this platform: some releases ship a single universal package.
	for _, asset := range assets {
		if matches(asset, true) {
			return asset, nil
		}
	}
	for _, asset := range assets {
		if matches(asset, false) {
			return asset, nil
		}
	}
	return githubReleaseAsset{}, errors.New(i18n.Tf(i18n.KeyUpdateAssetMissing))
}

func (a *App) downloadUpdateAsset(asset githubReleaseAsset, directory, manualURL, version string) (string, error) {
	if !strings.HasPrefix(strings.ToLower(asset.BrowserDownloadURL), "https://") {
		return "", errors.New(i18n.Tf(i18n.KeyUpdateDownloadURLInvalid))
	}
	request, err := http.NewRequest(http.MethodGet, asset.BrowserDownloadURL, nil)
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateDownloadRequestFailed), err)
	}
	request.Header.Set("User-Agent", "ServiceDeck/"+domain.AppVersion)

	// The deadline covers the welcomed retries as a whole instead of one
	// attempt, so a proxy that keeps timing out cannot extend the wait three
	// times over.
	ctx, cancel := context.WithTimeout(context.Background(), updateDownloadTimeout)
	defer cancel()
	response, err := doWithRetry(ctx, outboundHTTPClient(), request, updateDownloadAttempts, updateDownloadRetryDelay)
	if err != nil {
		return "", updateDownloadError(err, manualURL)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		// The hint is only appended to transport errors: KeyUpdateDownloadHTTPStatus
		// already opens with "update download failed", and stacking the two
		// would read as a stutter.
		return "", errors.New(i18n.Tf(i18n.KeyUpdateDownloadHTTPStatus, response.StatusCode))
	}
	total := asset.Size
	if total <= 0 {
		total = response.ContentLength
	}
	a.setUpdateProgress(domain.UpdateProgress{
		Active:  true,
		Phase:   updatePhaseDownloading,
		Version: version,
		Total:   total,
	})

	file, err := os.CreateTemp(directory, "servicedeck-update-*"+platform.UpdateArtifactSuffix())
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateWriteProgramDirFailed), err)
	}
	path := file.Name()
	cleanup := func() {
		_ = file.Close()
		_ = os.Remove(path)
	}
	hasher := sha256.New()
	progressWriter := &updateDownloadProgressWriter{
		writer: io.MultiWriter(file, hasher),
		total:  total,
		report: func(downloaded int64) {
			a.setUpdateProgress(domain.UpdateProgress{
				Active:     true,
				Phase:      updatePhaseDownloading,
				Version:    version,
				Downloaded: downloaded,
				Total:      total,
			})
		},
	}
	written, err := io.Copy(progressWriter, response.Body)
	if err != nil {
		cleanup()
		return "", updateDownloadError(err, manualURL)
	}
	if err := file.Close(); err != nil {
		cleanup()
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateSaveFileFailed), err)
	}
	a.setUpdateProgress(domain.UpdateProgress{
		Active:     true,
		Phase:      updatePhaseVerifying,
		Version:    version,
		Downloaded: written,
		Total:      total,
	})
	if asset.Size > 0 && written != asset.Size {
		_ = os.Remove(path)
		return "", errors.New(i18n.Tf(i18n.KeyUpdateSizeCheckFailed))
	}
	if strings.TrimSpace(asset.Digest) != "" {
		expected := normalizeSHA256Digest(asset.Digest)
		if expected == "" {
			_ = os.Remove(path)
			return "", errors.New(i18n.Tf(i18n.KeyUpdateChecksumInfoInvalid))
		}
		actual := strings.ToLower(hex.EncodeToString(hasher.Sum(nil)))
		if actual != expected {
			_ = os.Remove(path)
			return "", errors.New(i18n.Tf(i18n.KeyUpdateChecksumMismatch))
		}
	}
	if err := platform.ValidateUpdateArtifact(path); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
}

// updateDownloadError reports a failed download together with the address the
// user can open in a browser to install the update by hand.
func updateDownloadError(cause error, manualURL string) error {
	manualURL = strings.TrimSpace(manualURL)
	if manualURL == "" {
		return fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateDownloadFailed), cause)
	}
	// errors.New, not fmt.Errorf: the rendered text is not a format string.
	return errors.New(i18n.Tf(i18n.KeyUpdateDownloadFailedHint, cause, manualURL))
}

func normalizeSHA256Digest(value string) string {
	digest := strings.ToLower(strings.TrimSpace(value))
	digest = strings.TrimPrefix(digest, "sha256:")
	if len(digest) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(digest); err != nil {
		return ""
	}
	return digest
}

func fetchLatestRelease() (githubRelease, error) {
	request, err := http.NewRequest(http.MethodGet, updateLatestReleaseURL, nil)
	if err != nil {
		return githubRelease{}, fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateCheckRequestFailed), err)
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "ServiceDeck/"+domain.AppVersion)

	// The timeout bounds the whole check, retry included, so the UI never waits
	// much longer than it did before retries existed.
	ctx, cancel := context.WithTimeout(context.Background(), updateCheckTimeout)
	defer cancel()
	response, err := doWithRetry(ctx, outboundHTTPClient(), request, updateCheckAttempts, updateCheckRetryDelay)
	if err != nil {
		return githubRelease{}, fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateGitHubUnreachable), err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return githubRelease{}, errors.New(i18n.Tf(i18n.KeyUpdateNoRelease))
	case http.StatusForbidden:
		return githubRelease{}, errors.New(i18n.Tf(i18n.KeyUpdateGitHubRateLimited))
	default:
		return githubRelease{}, errors.New(i18n.Tf(i18n.KeyUpdateGitHubHTTPStatus, response.StatusCode))
	}

	var release githubRelease
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&release); err != nil {
		return githubRelease{}, fmt.Errorf("%s%w", i18n.Tf(i18n.KeyUpdateReleaseParseFailed), err)
	}
	release.TagName = strings.TrimSpace(release.TagName)
	if release.TagName == "" {
		return githubRelease{}, errors.New(i18n.Tf(i18n.KeyUpdateReleaseVersionMissing))
	}
	return release, nil
}
