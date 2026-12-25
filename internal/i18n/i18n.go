// Package i18n renders backend text in the selected interface language: the
// tray menu, desktop notifications, native file dialogs, resource-metrics
// errors and the backend error strings that reach the frontend. The frontend
// still translates its own static text.
//
// The package may only depend on internal/platform. It is imported by
// internal/app, so importing internal/app or internal/domain here would create
// an import cycle through the platform helpers.
package i18n

import (
	"fmt"
	"strings"
	"sync"

	"servicedeck/internal/platform"
)

// Lang is an interface language that the backend can actually render. The
// persisted "system" preference never reaches this type; Resolve maps it to a
// concrete language first.
type Lang string

const (
	LangZhCN Lang = "zh-CN"
	LangEnUS Lang = "en-US"
)

// Resolve maps a persisted language preference (system | zh-CN | en-US) to a
// language. Empty and unknown values follow the operating system language.
func Resolve(pref string) Lang {
	switch Lang(strings.TrimSpace(pref)) {
	case LangZhCN:
		return LangZhCN
	case LangEnUS:
		return LangEnUS
	default:
		return resolveSystemLanguage()
	}
}

// resolveSystemLanguage treats every Chinese locale (zh-CN, zh-TW, zh-HK, ...)
// as Chinese and everything else as English, matching the languages the
// interface supports.
func resolveSystemLanguage() Lang {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(platform.SystemLanguage())), "zh") {
		return LangZhCN
	}
	return LangEnUS
}

// T renders key in lang. Missing translations fall back to the other language
// and finally to the key itself, so a catalog gap never renders as empty text.
func T(lang Lang, key Key, args ...any) string {
	template, ok := lookup(key, lang)
	if !ok {
		return string(key)
	}
	if len(args) == 0 {
		return template
	}
	return fmt.Sprintf(template, args...)
}

// The backend renders exactly one language at a time. Package-level helpers in
// integration and platform cannot receive a Lang without threading it through
// dozens of signatures, so they use the process-wide current language instead.
// T(lang, ...) stays available for callers that already hold the language.
var (
	currentMu   sync.RWMutex
	currentLang = LangZhCN
)

// SetCurrent records the language the backend renders. It is called whenever the
// resolved language changes.
func SetCurrent(lang Lang) {
	currentMu.Lock()
	currentLang = lang
	currentMu.Unlock()
}

// Current returns the language SetCurrent recorded.
func Current() Lang {
	currentMu.RLock()
	defer currentMu.RUnlock()
	return currentLang
}

// Tf renders key in the current language.
func Tf(key Key, args ...any) string {
	return T(Current(), key, args...)
}

func lookup(key Key, lang Lang) (string, bool) {
	translations, ok := catalog[key]
	if !ok {
		return "", false
	}
	if value := translations[lang]; value != "" {
		return value, true
	}
	for _, fallback := range []Lang{LangZhCN, LangEnUS} {
		if value := translations[fallback]; value != "" {
			return value, true
		}
	}
	return "", false
}
