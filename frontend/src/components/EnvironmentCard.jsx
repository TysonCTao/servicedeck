import Icon from "./Icon";
import { getEnvironmentIconType } from "../utils/environmentIcons";
import { t } from "../i18n";

// Built per call so source labels follow the active language.
function sourceLabels() {
  return {
    detected: t("vm.env.source.detected"),
    manual: t("vm.env.source.manual"),
  };
}

export default function EnvironmentCard({ item, onOpen, onEdit, onDelete }) {
  const manual = item.source === "manual";
  const iconType = getEnvironmentIconType(item);
  const sourceLabel = manual
    ? t("vm.env.source.manual")
    : item.sourceDetail?.startsWith("nvm-windows")
      ? "NVM"
      : sourceLabels()[item.source] || t("environment.source.unknown");

  return (
    <article className={`environment-card ${manual ? "manual" : "detected"}`}>
      <div className="environment-card-head">
        <span className={`environment-card-icon ${item.type}`}><Icon type={iconType} className="environment-tool-icon" /></span>
        <div className="environment-card-title">
          <div className="environment-name-row">
            <strong className="environment-name">{item.name || t("vm.env.unnamed")}</strong>
            {item.active ? (
              <span className="environment-active-badge">
                <span className="environment-active-dot" />
                {t("environment.activePath")}
              </span>
            ) : null}
          </div>
          <div className="environment-meta-row">
            <span className="environment-version">{item.version || t("vm.env.versionUnknown")}</span>
            <span className={`environment-source-badge ${manual ? "manual" : "detected"}`} title={item.sourceDetail || undefined}>
              {sourceLabel}
            </span>
          </div>
        </div>
      </div>
      <dl className="environment-facts">
        <div>
          <dt>{t("environment.field.executable")}</dt>
          <dd title={item.executable || undefined}>{item.executable || "—"}</dd>
        </div>
        <div>
          <dt>{t("settings.defaults.installDir")}</dt>
          <dd title={item.installPath || undefined}>{item.installPath || "—"}</dd>
        </div>
      </dl>
      {item.notes ? <p className="environment-notes">{item.notes}</p> : null}
      {!item.available ? <p className="environment-warning" title={item.error || undefined}>{item.error || t("environment.notFound")}</p> : null}
      {item.available && item.error && !item.version ? <p className="environment-warning" title={item.error}>{t("environment.versionCheckFailed")}</p> : null}
      <div className="environment-card-actions">
        <button
          type="button"
          className="ghost-button small-button environment-action-button"
          onClick={() => onOpen(item)}
          disabled={!item.executable && !item.installPath}
        >
          <Icon type="fileOpen" className="button-icon" />
          <span>{t("common.openDirectory")}</span>
        </button>
        {manual ? (
          <>
            <button type="button" className="ghost-button small-button environment-action-button" onClick={() => onEdit(item)}>
              <Icon type="edit" className="button-icon" />
              <span>{t("vm.services.action.edit")}</span>
            </button>
            <button type="button" className="ghost-button small-button environment-action-button environment-delete-button" onClick={() => onDelete(item)}>
              {t("common.delete")}
            </button>
          </>
        ) : null}
      </div>
    </article>
  );
}
