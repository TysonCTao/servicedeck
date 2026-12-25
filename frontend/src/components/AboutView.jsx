import { useEffect, useState } from "react";
import { Browser } from "@wailsio/runtime";
import Icon from "./Icon";
import { checkForUpdates, downloadAndInstallUpdate, getAppVersion, getUpdateStatus } from "../api/backend";

const UPDATE_STATUS_POLL_MS = 10000;
const FEEDBACK_EMAIL = "soyocan.china@outlook.com";

function displayVersion(value) {
  const version = String(value || "").trim().replace(/^v/i, "");
  return version ? `v${version}` : "—";
}

function buildFeedbackMailto(version) {
  const label = displayVersion(version);
  const subject = `ServiceDeck ${label} 反馈`;
  const body = [
    "请描述遇到的问题或建议：",
    "",
    "",
    "---- 可选的诊断信息（发送前可删除）----",
    `版本：${label}`,
    `系统：${navigator.userAgent}`,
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
      setCheckError(error?.message || "检查版本更新失败");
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
      setInstallError(error?.message || "下载更新失败");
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
      setFeedbackError(`无法打开默认邮箱，请手动发送至 ${FEEDBACK_EMAIL}`);
    }
  }

  const hasChecked = Boolean(updateStatus?.checkedAt);
  const installLabel = installPhase === "downloading"
    ? "正在下载更新..."
    : installPhase === "restarting"
      ? "正在重启..."
      : "立即更新";
  let statusContent = null;
  if (checking) {
    statusContent = null;
  } else if (checkError) {
    statusContent = <span>检查失败：{checkError}</span>;
  } else if (hasChecked && updateStatus.hasUpdate) {
    statusContent = (
      <>
        <span className="about-update-dot has-update" aria-hidden="true" />
        <span>发现新版本 {displayVersion(updateStatus.latestVersion)}</span>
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
            查看发布页
          </button>
        ) : null}
        {installError ? <span className="about-update-error">{installError}</span> : null}
      </>
    );
  } else if (hasChecked) {
    statusContent = (
      <>
        <span className="about-update-dot up-to-date" aria-hidden="true" />
        <span>已是最新版本</span>
      </>
    );
  }

  return (
    <section className="about-panel">
      <div className="about-hero">
        <div>
          <h1>关于 ServiceDeck</h1>
          <p className="toolbar-subtitle">本地服务台：统一管理中间件、数据库、容器与系统服务</p>
        </div>
      </div>
      <div className="about-grid">
        <div className="about-card"><strong>{total}</strong><span>已录入服务</span></div>
        <div className="about-card"><strong>{running}</strong><span>运行中服务</span></div>
        <div className="about-card"><strong>{pinned}</strong><span>置顶服务</span></div>
      </div>
      <section className="about-updates">
        <div className="about-update-row">
          <span className="about-version">当前版本 <strong>{displayVersion(appVersion)}</strong></span>
          <div className="about-update-actions">
            <button
              type="button"
              className="ghost-button small-button"
              onClick={handleCheckUpdates}
              disabled={checking || Boolean(installPhase)}
              aria-busy={checking}
            >
              <Icon type="refresh" className={`button-icon${checking ? " about-update-spinner" : ""}`} />
              <span>{checking ? "检查中..." : "检查更新"}</span>
            </button>
            <div className="about-auto-update">
              <span id="about-auto-update-label">自动检查更新</span>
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
          <strong>反馈与建议</strong>
          <p>点击邮件反馈会打开系统默认邮箱，收件人为 {FEEDBACK_EMAIL}。</p>
        </div>
        <button
          type="button"
          className="ghost-button small-button about-feedback-button"
          onClick={handleFeedback}
        >
          <Icon type="mail" className="button-icon" />
          <span>邮件反馈</span>
        </button>
        {feedbackError ? (
          <p className="about-feedback-error" role="alert">{feedbackError}</p>
        ) : null}
      </section>
      <div className="about-copy">
        <p className="toolbar-subtitle">Copyright © 2026 soyocan</p>
        <p className="toolbar-subtitle">PolyForm Noncommercial License 1.0.0 · 仅限非商业用途</p>
      </div>
    </section>
  );
}
