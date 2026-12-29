import { useEffect, useState } from "react";
import { Window } from "@wailsio/runtime";
import { t } from "../i18n";

function MinimiseIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <path d="M3 8h10" />
    </svg>
  );
}

function MaximiseIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <rect x="2.5" y="3" width="11" height="10" rx="1.2" />
    </svg>
  );
}

function RestoreIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <rect x="2.5" y="1.8" width="8.2" height="7.2" rx="1.1" />
      <rect x="5.3" y="5.1" width="8.2" height="7.2" rx="1.1" />
    </svg>
  );
}

function ShrinkIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <rect x="2" y="2.5" width="12" height="11" rx="1.6" />
      <rect x="8.2" y="8.2" width="4.6" height="3.4" rx="0.9" />
    </svg>
  );
}

function CloseIcon() {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <path d="M4 4l8 8M12 4l-8 8" />
    </svg>
  );
}

export default function WindowControls({ onShrinkToCompact, nativeFrame = false }) {
  const [maximised, setMaximised] = useState(false);

  useEffect(() => {
    let cancelled = false;

    function syncMaximised() {
      Window.IsMaximised()
        .then((value) => {
          if (!cancelled) setMaximised(Boolean(value));
        })
        .catch(() => {});
    }

    syncMaximised();
    window.addEventListener("resize", syncMaximised);
    return () => {
      cancelled = true;
      window.removeEventListener("resize", syncMaximised);
    };
  }, []);

  async function toggleMaximise() {
    try {
      await Window.ToggleMaximise();
      const value = await Window.IsMaximised();
      setMaximised(Boolean(value));
    } catch (error) {
      // Ignore transient window-state failures.
    }
  }

  return (
    <div className="window-controls">
      {nativeFrame ? null : (
        <>
          <button
            type="button"
            className="window-control"
            aria-label={t("window.minimize")}
            title={t("window.minimize")}
            onClick={() => { void Window.Minimise(); }}
          >
            <MinimiseIcon />
          </button>
          <button
            type="button"
            className="window-control"
            aria-label={maximised ? t("window.restore") : t("window.maximize")}
            title={maximised ? t("window.restore") : t("window.maximize")}
            onClick={toggleMaximise}
          >
            {maximised ? <RestoreIcon /> : <MaximiseIcon />}
          </button>
        </>
      )}
      <button
        type="button"
        className="window-control"
        aria-label={t("window.shrinkToCompact")}
        title={t("window.shrinkToCompact")}
        onClick={onShrinkToCompact}
      >
        <ShrinkIcon />
      </button>
      {nativeFrame ? null : (
        <button
          type="button"
          className="window-control close"
          aria-label={t("window.closeToTray")}
          title={t("window.closeToTray")}
          onClick={() => { void Window.Close(); }}
        >
          <CloseIcon />
        </button>
      )}
    </div>
  );
}
