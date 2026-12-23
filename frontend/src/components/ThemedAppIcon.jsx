import { useEffect, useState } from "react";
import appIconFallback from "../assets/images/app-icon.png";
import { getCachedThemedAppIcon, getThemedAppIcon } from "../utils/themedAppIcon";

// Renders the ServiceDeck application icon tinted to the active theme accent.
// The static icon is shown until the tinted canvas image is ready.
export default function ThemedAppIcon({ accentColor, className = "" }) {
  const [source, setSource] = useState(() => getCachedThemedAppIcon(accentColor));

  useEffect(() => {
    let active = true;
    const cached = getCachedThemedAppIcon(accentColor);
    if (cached) {
      setSource(cached);
      return undefined;
    }
    getThemedAppIcon(accentColor)
      .then((url) => {
        if (active) setSource(url);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [accentColor]);

  const displaySource = getCachedThemedAppIcon(accentColor) || source || appIconFallback;

  return (
    <img
      className={className}
      src={displaySource}
      alt=""
      aria-hidden="true"
      draggable={false}
    />
  );
}
