import Icon from "./Icon";
import { serviceStatusView } from "../utils/status";
import { t } from "../i18n";

export default function ServiceActions({
  service,
  busy = false,
  variant = "card",
  onToggleStatus,
  onOpenDetails,
  onRefreshStatus,
}) {
  const view = serviceStatusView(service);
  const isUnknown = !view.confirmed;
  const canStop = service.status === "running" || service.status === "starting";
  const primaryIcon = isUnknown ? "refresh" : canStop ? "stop" : "play";
  const primaryLabel = busy
    ? (variant === "row" ? t("services.action.runningInline") : t("vm.services.action.running"))
    : isUnknown
      ? (view.checkFailed ? t("services.action.retryCheck") : t("vm.services.action.checkStatus"))
      : canStop ? t("actions.stop") : t("actions.start");
  const actionClass = variant === "row" ? "row-action" : "card-action";
  const isStop = primaryIcon === "stop";
  const isStart = primaryIcon === "play";

  function handlePrimary(event) {
    event.stopPropagation();
    if (isUnknown) {
      onRefreshStatus(service);
    } else {
      onToggleStatus(service);
    }
  }

  function handleDetails(event) {
    event.stopPropagation();
    onOpenDetails(service);
  }

  return (
    <div
      className={`${variant === "row" ? "row-actions" : "card-actions"}${isStop ? " actions-danger" : isStart ? " actions-start" : ""}`}
      onClick={(event) => event.stopPropagation()}
    >
      <button
        type="button"
        className={`${actionClass} action-primary${isStop ? " action-danger" : isStart ? " action-success" : ""}`}
        disabled={busy}
        onClick={handlePrimary}
      >
        <Icon type={primaryIcon} className="card-action-icon" />
        <span>{primaryLabel}</span>
      </button>
      <button type="button" className={`${actionClass} action-secondary`} onClick={handleDetails}>
        <Icon type="info" className="card-action-icon" />
        <span>{t("services.action.details")}</span>
      </button>
    </div>
  );
}
