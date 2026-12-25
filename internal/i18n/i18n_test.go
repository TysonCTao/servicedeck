package i18n

import (
	"strings"
	"testing"
)

func TestAllKeysTranslated(t *testing.T) {
	for key, translations := range catalog {
		for _, lang := range []Lang{LangZhCN, LangEnUS} {
			if strings.TrimSpace(translations[lang]) == "" {
				t.Errorf("key %q is missing the %s translation", key, lang)
			}
		}
	}
}

func TestResolveKeepsSupportedLanguages(t *testing.T) {
	if got := Resolve("zh-CN"); got != LangZhCN {
		t.Fatalf("Resolve(zh-CN) = %q, want %q", got, LangZhCN)
	}
	if got := Resolve(" en-US "); got != LangEnUS {
		t.Fatalf("Resolve(en-US) = %q, want %q", got, LangEnUS)
	}
	if got := Resolve(""); got != resolveSystemLanguage() {
		t.Fatalf("Resolve(empty) = %q, want the system language", got)
	}
}

func TestTFallsBackForUnknownLanguage(t *testing.T) {
	if got := T(Lang("de-DE"), KeyTrayQuit); got != "退出程序" {
		t.Fatalf("T with an unknown language = %q, want the zh-CN fallback", got)
	}
}
