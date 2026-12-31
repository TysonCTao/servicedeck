package domain

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	ThemeStyleClassic = "classic"
	ThemeStyleGlass   = "glass"

	defaultThemeAccent     = "#526642"
	defaultThemeBackground = "#F4F6F3"
	defaultThemeIcon       = "#3F5232"

	// The ice-blue palette saved before theme styles existed should migrate to
	// the glass material automatically.
	glassThemeAccent     = "#247BEB"
	glassThemeBackground = "#DCEBFF"
	glassThemeIcon       = "#247BEB"

	// Glass opacity is a percentage; 5% is the most see-through the interface
	// gets while text on translucent panels stays readable.
	defaultGlassOpacity = 30
	minGlassOpacity     = 5
	maxGlassOpacity     = 100
)

type rgbColor struct {
	r, g, b int
}

// DefaultThemeSettings is the original Moss Deck palette.
func DefaultThemeSettings() ThemeSettings {
	return ThemeSettings{
		AccentColor:     defaultThemeAccent,
		BackgroundColor: defaultThemeBackground,
		IconColor:       defaultThemeIcon,
		BadgeColor:      defaultThemeAccent,
		Style:           ThemeStyleClassic,
		GlassOpacity:    defaultGlassOpacity,
	}
}

// NormalizeThemeSettings canonicalizes theme colors and falls back to the
// default palette when persisted values are missing or malformed.
func NormalizeThemeSettings(input ThemeSettings) ThemeSettings {
	accentColor := canonicalThemeColorOr(input.AccentColor, defaultThemeAccent)
	normalized := ThemeSettings{
		AccentColor:     accentColor,
		BackgroundColor: canonicalThemeColorOr(input.BackgroundColor, defaultThemeBackground),
		IconColor:       canonicalThemeColorOr(input.IconColor, defaultThemeIcon),
		BadgeColor:      canonicalThemeColorOr(input.BadgeColor, accentColor),
		GlassOpacity:    normalizeGlassOpacity(input.GlassOpacity),
	}
	normalized.Style = normalizeThemeStyle(input.Style, normalized.AccentColor, normalized.BackgroundColor, normalized.IconColor)
	if validated, err := ValidateThemeSettings(normalized); err == nil {
		return validated
	}
	return DefaultThemeSettings()
}

func normalizeThemeStyle(style, accent, background, icon string) string {
	style = strings.ToLower(strings.TrimSpace(style))
	switch style {
	case ThemeStyleGlass, ThemeStyleClassic:
		return style
	case "":
		if accent == glassThemeAccent && background == glassThemeBackground && icon == glassThemeIcon {
			return ThemeStyleGlass
		}
	}
	return ThemeStyleClassic
}

// ValidateThemeSettings checks only that each theme color is a valid hex value.
// Brightness, saturation and contrast are intentionally left to the user.
func ValidateThemeSettings(input ThemeSettings) (ThemeSettings, error) {
	accent, err := parseThemeColor(input.AccentColor)
	if err != nil {
		return ThemeSettings{}, fmt.Errorf("主题主色格式无效")
	}
	background, err := parseThemeColor(input.BackgroundColor)
	if err != nil {
		return ThemeSettings{}, fmt.Errorf("页面底色格式无效")
	}
	icon, err := parseThemeColor(input.IconColor)
	if err != nil {
		return ThemeSettings{}, fmt.Errorf("界面图标颜色格式无效")
	}
	badge := accent
	if strings.TrimSpace(input.BadgeColor) != "" {
		badge, err = parseThemeColor(input.BadgeColor)
		if err != nil {
			return ThemeSettings{}, fmt.Errorf("徽标颜色格式无效")
		}
	}

	validated := ThemeSettings{
		AccentColor:     formatThemeColor(accent),
		BackgroundColor: formatThemeColor(background),
		IconColor:       formatThemeColor(icon),
		BadgeColor:      formatThemeColor(badge),
		GlassOpacity:    normalizeGlassOpacity(input.GlassOpacity),
	}
	validated.Style = normalizeThemeStyle(input.Style, validated.AccentColor, validated.BackgroundColor, validated.IconColor)
	return validated, nil
}

func normalizeGlassOpacity(value int) int {
	if value < minGlassOpacity || value > maxGlassOpacity {
		return defaultGlassOpacity
	}
	return value
}

func canonicalThemeColorOr(value, fallback string) string {
	if color, err := parseThemeColor(value); err == nil {
		return formatThemeColor(color)
	}
	return fallback
}

func parseThemeColor(value string) (rgbColor, error) {
	value = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(value), "#"))
	if len(value) == 3 {
		value = string([]byte{value[0], value[0], value[1], value[1], value[2], value[2]})
	}
	if len(value) != 6 {
		return rgbColor{}, fmt.Errorf("invalid theme color")
	}
	parsed := make([]int, 3)
	for index := range parsed {
		part, err := strconv.ParseUint(value[index*2:index*2+2], 16, 8)
		if err != nil {
			return rgbColor{}, fmt.Errorf("invalid theme color")
		}
		parsed[index] = int(part)
	}
	return rgbColor{parsed[0], parsed[1], parsed[2]}, nil
}

func formatThemeColor(color rgbColor) string {
	return fmt.Sprintf("#%02X%02X%02X", color.r, color.g, color.b)
}
