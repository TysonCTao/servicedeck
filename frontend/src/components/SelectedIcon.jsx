import Icon from "./Icon";

export default function SelectedIcon({ type }) {
  return <div className="selected-icon-row"><span className={`service-icon compact ${type}`}><Icon type={type} className="service-icon-svg" /></span><span>{(type || "stack").toUpperCase()}</span></div>;
}
