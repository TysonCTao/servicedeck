import Icon from "./Icon";
import { SERVICE_TEMPLATES } from "../utils/constants";

export default function SelectedTemplate({ type }) {
  const template = SERVICE_TEMPLATES.find((item) => item.key === type);
  const iconType = template?.icon || type || "stack";
  return (
    <div className="selected-icon-row">
      <span className={`service-icon compact ${iconType}`}><Icon type={iconType} className="service-icon-svg" /></span>
      <span>{template?.label || type || "未设置类型"}</span>
    </div>
  );
}
