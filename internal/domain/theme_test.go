package domain

import "testing"

func TestThemeDefaultsAndNormalization(t *testing.T) {
	defaults := DefaultThemeSettings()
	if defaults.Style != ThemeStyleClassic {
		t.Fatalf("default style = %q, want %q", defaults.Style, ThemeStyleClassic)
	}
	if _, err := ValidateThemeSettings(defaults); err != nil {
		t.Fatalf("default theme did not validate: %v", err)
	}

	normalized := NormalizeThemeSettings(ThemeSettings{
		AccentColor:     " #526642 ",
		BackgroundColor: "#fff",
		IconColor:       "not-a-color",
	})
	if normalized.AccentColor != "#526642" {
		t.Fatalf("accent = %q, want #526642", normalized.AccentColor)
	}
	if normalized.BackgroundColor != "#FFFFFF" {
		t.Fatalf("background = %q, want #FFFFFF", normalized.BackgroundColor)
	}
	if normalized.IconColor != defaults.IconColor {
		t.Fatalf("icon = %q, want default %q", normalized.IconColor, defaults.IconColor)
	}
	if normalized.Style != ThemeStyleClassic {
		t.Fatalf("style = %q, want %q", normalized.Style, ThemeStyleClassic)
	}
}

func TestThemeStyleMigrationAndValidation(t *testing.T) {
	glass := ThemeSettings{
		AccentColor:     glassThemeAccent,
		BackgroundColor: glassThemeBackground,
		IconColor:       glassThemeIcon,
	}
	if migrated := NormalizeThemeSettings(glass); migrated.Style != ThemeStyleGlass {
		t.Fatalf("legacy ice-blue theme style = %q, want %q", migrated.Style, ThemeStyleGlass)
	}
	if explicit := NormalizeThemeSettings(ThemeSettings{
		AccentColor:     glassThemeAccent,
		BackgroundColor: glassThemeBackground,
		IconColor:       glassThemeIcon,
		Style:           ThemeStyleClassic,
	}); explicit.Style != ThemeStyleClassic {
		t.Fatalf("explicit classic style = %q, want %q", explicit.Style, ThemeStyleClassic)
	}
	validated, err := ValidateThemeSettings(ThemeSettings{
		AccentColor:     glassThemeAccent,
		BackgroundColor: glassThemeBackground,
		IconColor:       glassThemeIcon,
		Style:           ThemeStyleGlass,
	})
	if err != nil {
		t.Fatalf("glass theme did not validate: %v", err)
	}
	if validated.Style != ThemeStyleGlass {
		t.Fatalf("validated style = %q, want %q", validated.Style, ThemeStyleGlass)
	}
	if unknown := NormalizeThemeSettings(ThemeSettings{
		AccentColor:     defaultThemeAccent,
		BackgroundColor: defaultThemeBackground,
		IconColor:       defaultThemeIcon,
		Style:           "unknown",
	}); unknown.Style != ThemeStyleClassic {
		t.Fatalf("unknown style = %q, want %q", unknown.Style, ThemeStyleClassic)
	}
}

func TestThemeValidationAllowsAnyPalette(t *testing.T) {
	valid, err := ValidateThemeSettings(DefaultThemeSettings())
	if err != nil {
		t.Fatalf("default theme did not validate: %v", err)
	}

	tests := []struct {
		name  string
		theme ThemeSettings
	}{
		{
			name:  "light accent",
			theme: ThemeSettings{AccentColor: "#F7D154", BackgroundColor: valid.BackgroundColor, IconColor: valid.IconColor},
		},
		{
			name:  "dark background",
			theme: ThemeSettings{AccentColor: valid.AccentColor, BackgroundColor: "#20252A", IconColor: valid.IconColor},
		},
		{
			name:  "light icon",
			theme: ThemeSettings{AccentColor: valid.AccentColor, BackgroundColor: valid.BackgroundColor, IconColor: "#F1F1F1"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ValidateThemeSettings(test.theme); err != nil {
				t.Fatalf("theme %+v should be accepted: %v", test.theme, err)
			}
		})
	}
}

func TestThemeValidationStillRejectsMalformedColors(t *testing.T) {
	if _, err := ValidateThemeSettings(ThemeSettings{
		AccentColor:     "#12345",
		BackgroundColor: "#FFFFFF",
		IconColor:       "#000000",
	}); err == nil {
		t.Fatal("malformed theme color unexpectedly validated")
	}
}
