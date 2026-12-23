import { normalizeThemeSettings } from "../utils/theme";

export default function ThemeIconFilter({ iconColor }) {
  const theme = normalizeThemeSettings({ iconColor });
  const raw = theme.iconColor.slice(1);
  const red = Number.parseInt(raw.slice(0, 2), 16) / 255;
  const green = Number.parseInt(raw.slice(2, 4), 16) / 255;
  const blue = Number.parseInt(raw.slice(4, 6), 16) / 255;
  const values = [
    `0 0 0 0 ${red.toFixed(4)}`,
    `0 0 0 0 ${green.toFixed(4)}`,
    `0 0 0 0 ${blue.toFixed(4)}`,
    "0 0 0 1 0",
  ].join(" ");

  return (
    <svg className="theme-icon-filter-defs" aria-hidden="true" focusable="false">
      <defs>
        <filter id="servicedeck-icon-tint" colorInterpolationFilters="sRGB">
          <feColorMatrix type="matrix" values={values} />
        </filter>
      </defs>
    </svg>
  );
}
