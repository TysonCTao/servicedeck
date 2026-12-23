export default function ServiceCheckNotice({ failedChecks, unchecked, onView }) {
  if (!failedChecks && !unchecked) return null;

  const text = failedChecks > 0
    ? `${failedChecks} 个服务状态检查失败`
    : `${unchecked} 个服务待检查`;

  return (
    <div className="check-notice" role="status">
      <span className="check-notice-icon" aria-hidden="true">!</span>
      <span className="check-notice-text">{text}</span>
      <button type="button" className="ghost-button small-button" onClick={onView}>查看</button>
    </div>
  );
}
