import { useEffect, useState } from "react";
import { Browser } from "@wailsio/runtime";
import Icon from "./Icon";
import { checkForUpdates, downloadAndInstallUpdate, getAppVersion, getUpdateProgress, getUpdateStatus } from "../api/backend";
import { t } from "../i18n";

const UPDATE_STATUS_POLL_MS = 10000;
const UPDATE_PROGRESS_POLL_MS = 250;
const FEEDBACK_EMAIL = "soyocan.china@outlook.com";

function displayVersion(value) {
  const version = String(value || "").trim().replace(/^v/i, "");
  return version ? `v${version}` : "—";
}

function formatMegabytes(bytes) {
  const value = Number(bytes);
  if (!Number.isFinite(value) || value <= 0) return "0.0 MB";
  return `${(value / (1024 * 1024)).toFixed(1)} MB`;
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
  capabilities,
  autoCheckUpdates = false,
  onAutoCheckUpdatesChange,
}) {
  const [appVersion, setAppVersion] = useState("");
  const [updateStatus, setUpdateStatus] = useState(null);
  const [checking, setChecking] = useState(false);
  const [checkError, setCheckError] = useState("");
  const [installPhase, setInstallPhase] = useState("");
  const [installError, setInstallError] = useState("");
  const [updateProgress, setUpdateProgress] = useState(null);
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

  useEffect(() => {
    let active = true;
    async function refreshUpdateProgress() {
      try {
        const progress = await getUpdateProgress();
        if (active) setUpdateProgress(progress || null);
      } catch {
        // Progress is best-effort; update errors are surfaced by the install call.
      }
    }
    void refreshUpdateProgress();
    const timer = window.setInterval(refreshUpdateProgress, UPDATE_PROGRESS_POLL_MS);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, []);

  async function handleCheckUpdates() {
    if (checking || updating) return;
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
    if (updating) return;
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
  const progressActive = Boolean(updateProgress?.active);
  const progressPhase = updateProgress?.phase || "";
  const updating = Boolean(installPhase) || progressActive;
  const backendProgressError = !progressActive && progressPhase === "failed" ? updateProgress?.error || "" : "";
  const updateError = installError || backendProgressError;
  const progressTotal = Math.max(0, Number(updateProgress?.total) || 0);
  const progressDownloaded = Math.max(0, Number(updateProgress?.downloaded) || 0);
  const progressPercent = progressActive
    ? Math.max(0, Math.min(100, Math.round(Number(updateProgress?.percent) || 0)))
    : installPhase === "restarting"
      ? 100
      : 0;
  const showProgress = Boolean(installPhase) || progressActive;
  // A build without an in-place updater still shows the release page, so the
  // install button would only produce an error.
  const canSelfInstall = updateStatus?.canSelfInstall ?? (capabilities ? capabilities.selfUpdate !== false : true);

  let progressCaption = "";
  if (progressActive) {
    if (progressPhase === "downloading") {
      progressCaption = progressTotal > 0
        ? t("about.downloadProgress", {
            downloaded: formatMegabytes(progressDownloaded),
            total: formatMegabytes(progressTotal),
            percent: progressPercent,
          })
        : t("about.installing");
    } else if (progressPhase === "verifying") {
      progressCaption = t("about.verifying");
    } else if (progressPhase === "preparing") {
      progressCaption = t("about.preparing");
    } else if (progressPhase === "restarting") {
      progressCaption = t("about.restarting");
    } else {
      progressCaption = t("about.installing");
    }
  } else if (installPhase === "restarting") {
    progressCaption = t("about.restarting");
  } else if (installPhase === "downloading") {
    progressCaption = t("about.installing");
  }

  let installLabel = t("about.installNow");
  if (progressActive) {
    if (progressPhase === "downloading" && progressTotal > 0) {
      installLabel = t("about.installingProgress", { percent: progressPercent });
    } else if (progressPhase === "verifying") {
      installLabel = t("about.verifying");
    } else if (progressPhase === "preparing") {
      installLabel = t("about.preparing");
    } else if (progressPhase === "restarting") {
      installLabel = t("about.restarting");
    } else {
      installLabel = t("about.installing");
    }
  } else if (installPhase === "downloading") {
    installLabel = t("about.installing");
  } else if (installPhase === "restarting") {
    installLabel = t("about.restarting");
  }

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
        {canSelfInstall ? (
          <button
            type="button"
            className="primary-button small-button about-update-install"
            onClick={handleInstallUpdate}
            disabled={updating}
          >
            {installLabel}
          </button>
        ) : null}
        {updateStatus.releaseUrl ? (
          <button
            type="button"
            className="ghost-button small-button about-release-button"
            onClick={handleOpenRelease}
            disabled={updating}
          >
            {t("about.releasePage")}
          </button>
        ) : null}
        {canSelfInstall ? null : <span className="about-update-hint">{t("about.manualUpdateHint")}</span>}
        {updateError ? <span className="about-update-error" role="alert">{updateError}</span> : null}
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
              disabled={checking || updating}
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
                  disabled={updating}
                  onChange={(event) => onAutoCheckUpdatesChange?.(event.target.checked)}
                />
                <span className="settings-switch-slider" aria-hidden="true" />
              </label>
            </div>
          </div>
        </div>
        {showProgress ? (
          <div className="about-update-progress" aria-live="polite">
            <div className="about-update-progress-head">
              <span>{progressCaption}</span>
              {progressTotal > 0 ? <strong>{progressPercent}%</strong> : null}
            </div>
            <div
              className="about-update-progress-track"
              role="progressbar"
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={progressTotal > 0 ? progressPercent : undefined}
              aria-valuetext={progressCaption}
            >
              <span
                className={`about-update-progress-fill${progressTotal > 0 ? "" : " indeterminate"}`}
                style={progressTotal > 0 ? { width: `${progressPercent}%` } : undefined}
              />
            </div>
          </div>
        ) : null}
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
