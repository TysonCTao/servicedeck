import { useEffect, useRef } from "react";
import Icon from "../Icon";
import { t } from "../../i18n";

const modalStack = [];

function handleEscapeKey(event) {
  if (event.key !== "Escape") return;
  const topModal = modalStack[modalStack.length - 1];
  if (!topModal) return;
  event.preventDefault();
  topModal.close();
}

export default function Modal({ title, onClose, children, wide = false, centered = false, panelClassName = "", headerActions = null, showClose = true }) {
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;
  const panelRef = useRef(null);

  useEffect(() => {
    const previous = document.activeElement;
    const entry = {
      close: () => onCloseRef.current?.(),
    };
    if (modalStack.length === 0) {
      document.addEventListener("keydown", handleEscapeKey);
    }
    modalStack.push(entry);

    const panel = panelRef.current;
    if (panel) {
      const firstFocusable = panel.querySelector(
        'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
      );
      if (firstFocusable) {
        firstFocusable.focus();
      } else {
        panel.focus();
      }
    }

    function handleTabKey(event) {
      if (event.key !== "Tab" || modalStack[modalStack.length - 1] !== entry) return;
      const currentPanel = panelRef.current;
      if (!currentPanel) return;
      const focusables = Array.from(
        currentPanel.querySelectorAll(
          'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
        ),
      ).filter((element) => element.offsetParent !== null);
      if (!focusables.length) {
        event.preventDefault();
        return;
      }

      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    }

    document.addEventListener("keydown", handleTabKey);
    return () => {
      document.removeEventListener("keydown", handleTabKey);
      const index = modalStack.indexOf(entry);
      if (index >= 0) {
        modalStack.splice(index, 1);
      }
      if (modalStack.length === 0) {
        document.removeEventListener("keydown", handleEscapeKey);
      }
      if (previous instanceof HTMLElement && document.contains(previous)) {
        previous.focus();
      }
    };
  }, []);

  return (
    <div
      className={`modal-shell ${centered ? "centered" : ""}`}
      role="dialog"
      aria-modal="true"
      aria-label={title}
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) event.preventDefault();
      }}
    >
      <section
        ref={panelRef}
        className={`panel form-panel accent-panel floating-form-panel ${wide ? "wide-panel" : ""} ${panelClassName}`.trim()}
        tabIndex={-1}
      >
        <div className="panel-header compact-header drag-region">
          <strong>{title}</strong>
          {headerActions || showClose ? (
            <div className="modal-header-actions no-drag">
              {headerActions}
              {showClose ? (
                <button type="button" className="ghost-button small-button modal-close-button" onClick={onClose} aria-label={t("common.close")} title={t("common.close")}>
                  <Icon type="close" className="button-icon" />
                </button>
              ) : null}
            </div>
          ) : null}
        </div>
        {children}
      </section>
    </div>
  );
}
