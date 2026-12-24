import Icon from "./Icon";
import { getEnvironmentIconType } from "../utils/environmentIcons";

const SOURCE_LABELS = {
  detected: "自动检测",
  manual: "手动添加",
};

export default function EnvironmentCard({ item, onOpen, onEdit, onDelete }) {
  const manual = item.source === "manual";
  const iconType = getEnvironmentIconType(item);
  const sourceLabel = manual
    ? "手动添加"
    : item.sourceDetail?.startsWith("nvm-windows")
      ? "NVM"
      : SOURCE_LABELS[item.source] || "未知来源";

  return (
    <article className={`environment-card ${manual ? "manual" : "detected"}`}>
      <div className="environment-card-head">
        <span className={`environment-card-icon ${item.type}`}><Icon type={iconType} className="environment-tool-icon" /></span>
        <div className="environment-card-title">
          <div className="environment-name-row">
            <strong className="environment-name">{item.name || "未命名环境"}</strong>
            {item.active ? (
              <span className="environment-active-badge">
                <span className="environment-active-dot" />
                当前 PATH
              </span>
            ) : null}
          </div>
          <div className="environment-meta-row">
            <span className="environment-version">{item.version || "版本未知"}</span>
            <span className={`environment-source-badge ${manual ? "manual" : "detected"}`} title={item.sourceDetail || undefined}>
              {sourceLabel}
            </span>
          </div>
        </div>
      </div>
      <dl className="environment-facts">
        <div>
          <dt>可执行文件</dt>
          <dd title={item.executable || undefined}>{item.executable || "—"}</dd>
        </div>
        <div>
          <dt>安装目录</dt>
          <dd title={item.installPath || undefined}>{item.installPath || "—"}</dd>
        </div>
      </dl>
      {item.notes ? <p className="environment-notes">{item.notes}</p> : null}
      {!item.available ? <p className="environment-warning" title={item.error || undefined}>{item.error || "未找到可执行文件"}</p> : null}
      {item.available && item.error && !item.version ? <p className="environment-warning" title={item.error}>版本检测失败</p> : null}
      <div className="environment-card-actions">
        <button
          type="button"
          className="ghost-button small-button environment-action-button"
          onClick={() => onOpen(item)}
          disabled={!item.executable && !item.installPath}
        >
          <Icon type="fileOpen" className="button-icon" />
          <span>打开目录</span>
        </button>
        {manual ? (
          <>
            <button type="button" className="ghost-button small-button environment-action-button" onClick={() => onEdit(item)}>
              <Icon type="edit" className="button-icon" />
              <span>编辑</span>
            </button>
            <button type="button" className="ghost-button small-button environment-action-button environment-delete-button" onClick={() => onDelete(item)}>
              删除
            </button>
          </>
        ) : null}
      </div>
    </article>
  );
}
