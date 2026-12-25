import Icon from "./Icon";
import { SERVICE_TEMPLATES, groupServiceTemplates } from "../utils/constants";
import { t } from "../i18n";

export default function TemplatePicker({ value, onChange, groupKey = "" }) {
  const groups = groupServiceTemplates(SERVICE_TEMPLATES).filter(
    (group) => group.items.length && (!groupKey || group.key === groupKey),
  );

  return (
    <div className="template-picker">
      {groups.map((group) => (
        <section className="template-group" key={group.key}>
          {groupKey ? null : <h4 className="template-group-title">{group.label}</h4>}
          <div className="template-grid">
            {group.items.map((item) => (
              <button key={item.key} type="button" className={`template-chip ${value === item.key ? "selected" : ""} ${item.enabled ? "" : "disabled"}`} onClick={() => item.enabled && onChange(item.key)} disabled={!item.enabled}>
                <span className={`service-icon compact ${item.key}`}><Icon type={item.icon || item.key} className="service-icon-svg" /></span>
                <span className="template-chip-label">{item.label}</span>
                {!item.enabled ? <small>{t("settings.defaults.soon")}</small> : null}
              </button>
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}
