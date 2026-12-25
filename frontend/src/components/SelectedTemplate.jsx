import Icon from "./Icon";
import { SERVICE_TEMPLATES } from "../utils/constants";
import { t } from "../i18n";

export default function SelectedTemplate({ type }) {
  const template = SERVICE_TEMPLATES.find((item) => item.key === type);
  const iconType = template?.icon || type || "stack";
  return (
    <div className="selected-icon-row">
      <span className={`service-icon compact ${iconType}`}><Icon type={iconType} className="service-icon-svg" /></span>
      <span>{template?.label || type || t("services.template.unset")}</span>
    </div>
  );
}
