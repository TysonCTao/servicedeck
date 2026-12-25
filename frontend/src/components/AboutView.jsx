import { useEffect, useState } from "react";
import { Browser } from "@wailsio/runtime";
import Icon from "./Icon";
import { checkForUpdates, downloadAndInstallUpdate, getAppVersion, getUpdateStatus } from "../api/backend";
import { t } from "../i18n";

const UPDATE_STATUS_POLL_MS = 10000;
const FEEDBACK_EMAIL = "soyocan.china@outlook.com";

function displayVersion(value) {
  const version = String(value || "").trim().replace(/^v/i, "");
  return version ? `v${version}` : "—";
}

function buildFeedbackMailto(version) {
  const label = displayVersion(version);
  const subject = t("about.feedbackSubject", { version: label });
  const body = [
    t("about.feedbackBodyIntro"),
    "",
    "",
    t("about.feedbackBodyDiagnostics"),
    t("about.feedbackBodyVersion", { version: label }),
    t("about.feedbackBodySystem", { system: navigator.userAgent }),
  ].join("\r\n");
  return `mailto:${FEEDBACK_EMAIL}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`;
}

export default function AboutView({
  total,
  running,
  pinned,
  autoCheckUpdates = false,
  onAutoCheckUpdatesChange,
}) {
  const [appVersion, setAppVersion] = useState("");
  const [updateStatus, setUpdateStatus] = useState(null);
  const [checking, setChecking] = useState(false);
  const [checkError, setCheckError] = useState("");
  const [installPhase, setInstallPhase] = useState("");
  const [installError, setInstallError] = useState("");
  const [feedbackError, setFeedbackError] = useState("");

  useEffect(() => {
    let active = true;
    getAppVersion()
      .then((version) => {
        if (active) setAppVersion(String(version || ""));
      })
      .catch(() => {});
    async function refreshUpdateStatus() {
      try {
        const status = await getUpdateStatus();
        if (active && status?.checkedAt) setUpdateStatus(status);
      } catch {
        // Background status is optional; manual checks surface errors directly.
      }
    }
    void refreshUpdateStatus();
    const timer = window.setInterval(refreshUpdateStatus, UPDATE_STATUS_POLL_MS);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, []);

  async function handleCheckUpdates() {
    if (checking || installPhase) return;
    setChecking(true);
    setCheckError("");
    setInstallError("");
    try {
      const status = await checkForUpdates();
      setUpdateStatus(status);
    } catch (error) {
      setCheckError(error?.message || t("about.checkFailed"));
    } finally {
      setChecking(false);
    }
  }

  async function handleInstallUpdate() {
    if (installPhase) return;
    setInstallError("");
    setCheckError("");
    setInstallPhase("downloading");
    try {
      await downloadAndInstallUpdate();
      setInstallPhase("restarting");
    } catch (error) {
      setInstallPhase("");
      setInstallError(error?.message || t("about.downloadFailed"));
    }
  }

  function handleOpenRelease() {
    if (!updateStatus?.releaseUrl) return;
    void Browser.OpenURL(updateStatus.releaseUrl).catch(() => {});
  }

  async function handleFeedback() {
    setFeedbackError("");
    try {
      await Browser.OpenURL(buildFeedbackMailto(appVersion));
    } catch {
      setFeedbackError(t("about.mailFailed", { email: FEEDBACK_EMAIL }));
    }
  }

  const hasChecked = Boolean(updateStatus?.checkedAt);
  const installLabel = installPhase === "downloading"
    ? t("about.installing")
    : installPhase === "restarting"
      ? t("about.restarting")
      : t("about.installNow");
  let statusContent = null;
  if (checking) {
    statusContent = null;
  } else if (checkError) {
    statusContent = <span>{t("about.statusCheckFailed", { error: checkError })}</span>;
  } else if (hasChecked && updateStatus.hasUpdate) {
    statusContent = (
      <>
        <span className="about-update-dot has-update" aria-hidden="true" />
        <span>{t("about.updateAvailable", { version: displayVersion(updateStatus.latestVersion) })}</span>
        <button
          type="button"
          className="primary-button small-button about-update-install"
          onClick={handleInstallUpdate}
          disabled={Boolean(installPhase)}
        >
          {installLabel}
        </button>
        {updateStatus.releaseUrl ? (
          <button
            type="button"
            className="ghost-button small-button about-release-button"
            onClick={handleOpenRelease}
            disabled={Boolean(installPhase)}
          >
            {t("about.releasePage")}
          </button>
        ) : null}
        {installError ? <span className="about-update-error">{installError}</span> : null}
      </>
    );
  } else if (hasChecked) {
    statusContent = (
      <>
        <span className="about-update-dot up-to-date" aria-hidden="true" />
        <span>{t("about.upToDate")}</span>
      </>
    );
  }

  return (
    <section className="about-panel">
      <div className="about-hero">
        <div>
          <h1>{t("about.title")}</h1>
          <p className="toolbar-subtitle">{t("about.subtitle")}</p>
        </div>
      </div>
      <div className="about-grid">
        <div className="about-card"><strong>{total}</strong><span>{t("about.statTotal")}</span></div>
        <div className="about-card"><strong>{running}</strong><span>{t("about.statRunning")}</span></div>
        <div className="about-card"><strong>{pinned}</strong><span>{t("about.statPinned")}</span></div>
      </div>
      <section className="about-updates">
        <div className="about-update-row">
          <span className="about-version">{t("about.currentVersion")} <strong>{displayVersion(appVersion)}</strong></span>
          <div className="about-update-actions">
            <button
              type="button"
              className="ghost-button small-button"
              onClick={handleCheckUpdates}
              disabled={checking || Boolean(installPhase)}
              aria-busy={checking}
            >
              <Icon type="refresh" className={`button-icon${checking ? " about-update-spinner" : ""}`} />
              <span>{checking ? t("about.checking") : t("about.check")}</span>
            </button>
            <div className="about-auto-update">
              <span id="about-auto-update-label">{t("about.autoUpdate")}</span>
              <label className="settings-switch" aria-labelledby="about-auto-update-label">
                <input
                  type="checkbox"
                  checked={Boolean(autoCheckUpdates)}
                  disabled={Boolean(installPhase)}
                  onChange={(event) => onAutoCheckUpdatesChange?.(event.target.checked)}
                />
                <span className="settings-switch-slider" aria-hidden="true" />
              </label>
            </div>
          </div>
        </div>
        {statusContent ? (
          <div className={`about-update-status${checkError ? " error" : ""}`} role="status" aria-live="polite">
            {statusContent}
          </div>
        ) : null}
      </section>
      <section className="about-feedback">
        <div className="about-feedback-copy">
          <strong>{t("about.feedbackTitle")}</strong>
          <p>{t("about.feedbackHint", { email: FEEDBACK_EMAIL })}</p>
        </div>
        <button
          type="button"
          className="ghost-button small-button about-feedback-button"
          onClick={handleFeedback}
        >
          <Icon type="mail" className="button-icon" />
          <span>{t("about.feedbackAction")}</span>
        </button>
        {feedbackError ? (
          <p className="about-feedback-error" role="alert">{feedbackError}</p>
        ) : null}
      </section>
      <div className="about-copy">
        <p className="toolbar-subtitle">Copyright © 2026 soyocan</p>
        <p className="toolbar-subtitle">{t("about.license")}</p>
      </div>
    </section>
  );
}
