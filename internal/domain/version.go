package domain

import (
	"strconv"
	"strings"
)

// AppVersion is the application version shown in the UI and compared with the
// latest GitHub Release. Keep it in sync with build/config.yml and
// build/windows/info.json when releasing a new version.
const AppVersion = "0.4.0-beta.1"

// UpdateStatus describes the most recent GitHub version check.
type UpdateStatus struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	ReleaseName    string `json:"releaseName"`
	ReleaseUrl     string `json:"releaseUrl"`
	PublishedAt    string `json:"publishedAt"`
	CheckedAt      string `json:"checkedAt"`
	// CanSelfInstall reports whether this build can download and install an
	// update in place. Builds that cannot still show the release page.
	CanSelfInstall bool `json:"canSelfInstall"`
}

// UpdateProgress describes the currently running update download or the
// result of the most recent failed install attempt.
type UpdateProgress struct {
	Active     bool   `json:"active"`
	Phase      string `json:"phase"`
	Version    string `json:"version"`
	Downloaded int64  `json:"downloaded"`
	Total      int64  `json:"total"`
	Percent    int    `json:"percent"`
	Error      string `json:"error,omitempty"`
}

// IsNewerVersion reports whether latest is a higher numeric version than
// current. Leading "v"/"V" and pre-release/build suffixes are ignored, e.g.
// v0.2.0-beta.1 compares as 0.2.0.
func IsNewerVersion(current, latest string) bool {
	currentParts := parseVersionParts(current)
	latestParts := parseVersionParts(latest)
	if len(latestParts) == 0 {
		return false
	}
	length := len(currentParts)
	if len(latestParts) > length {
		length = len(latestParts)
	}
	for index := 0; index < length; index++ {
		currentPart := 0
		if index < len(currentParts) {
			currentPart = currentParts[index]
		}
		latestPart := 0
		if index < len(latestParts) {
			latestPart = latestParts[index]
		}
		if latestPart != currentPart {
			return latestPart > currentPart
		}
	}
	return false
}

func parseVersionParts(version string) []int {
	cleaned := strings.ToLower(strings.TrimSpace(version))
	cleaned = strings.TrimPrefix(cleaned, "v")
	if index := strings.IndexAny(cleaned, "-+ "); index >= 0 {
		cleaned = cleaned[:index]
	}
	if cleaned == "" {
		return nil
	}
	parts := strings.Split(cleaned, ".")
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		number, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			break
		}
		numbers = append(numbers, number)
	}
	return numbers
}
