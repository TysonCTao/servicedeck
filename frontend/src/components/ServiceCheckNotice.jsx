import { t } from "../i18n";

export default function ServiceCheckNotice({ failedChecks, unchecked, onView }) {
  if (!failedChecks && !unchecked) return null;

  const text = failedChecks > 0
    ? t("services.notice.failedChecks", { count: failedChecks })
    : t("services.notice.unchecked", { count: unchecked });

  return (
    <div className="check-notice" role="status">
      <span className="check-notice-icon" aria-hidden="true">!</span>
      <span className="check-notice-text">{text}</span>
      <button type="button" className="ghost-button small-button" onClick={onView}>{t("services.notice.view")}</button>
    </div>
  );
}
