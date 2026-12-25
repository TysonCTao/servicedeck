import { useEffect, useLayoutEffect, useRef, useState } from "react";

const MENU_EDGE_MARGIN = 8;

function clampMenuPosition(x, y, width, height) {
  return {
    left: Math.max(MENU_EDGE_MARGIN, Math.min(x, window.innerWidth - width - MENU_EDGE_MARGIN)),
    top: Math.max(MENU_EDGE_MARGIN, Math.min(y, window.innerHeight - height - MENU_EDGE_MARGIN)),
  };
}

export default function CompactContextMenu({ x, y, items = [], ariaLabel = "", onClose }) {
  const menuRef = useRef(null);
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;
  const previousFocusRef = useRef(typeof document === "undefined" ? null : document.activeElement);
  const [position, setPosition] = useState({ left: x, top: y });

  useLayoutEffect(() => {
    const menu = menuRef.current;
    if (!menu) return;
    const rect = menu.getBoundingClientRect();
    setPosition((current) => {
      const next = clampMenuPosition(x, y, rect.width, rect.height);
      return current.left === next.left && current.top === next.top ? current : next;
    });
    const firstItem = menu.querySelector("[data-context-menu-item]");
    if (firstItem && !menu.contains(document.activeElement)) {
      firstItem.focus({ preventScroll: true });
    }
  }, [x, y, items.length]);

  useEffect(() => {
    function handlePointerDown(event) {
      if (!menuRef.current?.contains(event.target)) onCloseRef.current?.();
    }
    function handleKeyDown(event) {
      if (event.key !== "Escape") return;
      event.preventDefault();
      event.stopPropagation();
      onCloseRef.current?.();
    }
    function handleWindowChange() {
      onCloseRef.current?.();
    }

    document.addEventListener("pointerdown", handlePointerDown, true);
    document.addEventListener("keydown", handleKeyDown, true);
    window.addEventListener("blur", handleWindowChange);
    window.addEventListener("resize", handleWindowChange);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown, true);
      document.removeEventListener("keydown", handleKeyDown, true);
      window.removeEventListener("blur", handleWindowChange);
      window.removeEventListener("resize", handleWindowChange);
      const previous = previousFocusRef.current;
      if (previous instanceof HTMLElement && document.contains(previous)) {
        previous.focus({ preventScroll: true });
      }
    };
  }, []);

  function handleMenuKeyDown(event) {
    if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
    const menuItems = Array.from(menuRef.current?.querySelectorAll("[data-context-menu-item]:not(:disabled)") || []);
    if (!menuItems.length) return;
    event.preventDefault();
    const currentIndex = menuItems.indexOf(document.activeElement);
    let nextIndex = 0;
    if (event.key === "End") {
      nextIndex = menuItems.length - 1;
    } else if (event.key === "ArrowDown") {
      nextIndex = currentIndex < 0 || currentIndex === menuItems.length - 1 ? 0 : currentIndex + 1;
    } else if (event.key === "ArrowUp") {
      nextIndex = currentIndex <= 0 ? menuItems.length - 1 : currentIndex - 1;
    }
    menuItems[nextIndex].focus({ preventScroll: true });
  }

  return (
    <div
      ref={menuRef}
      className="compact-context-menu"
      style={{ left: position.left, top: position.top }}
      role="menu"
      aria-label={ariaLabel}
      onContextMenu={(event) => {
        event.preventDefault();
        event.stopPropagation();
      }}
      onKeyDown={handleMenuKeyDown}
    >
      {items.map((item, index) => (
        item.separator ? (
          <div key={item.key || `separator-${index}`} className="compact-context-menu-separator" role="separator" />
        ) : (
          <button
            key={item.key || `item-${index}`}
            type="button"
            role={item.checked === undefined ? "menuitem" : "menuitemcheckbox"}
            aria-checked={item.checked === undefined ? undefined : Boolean(item.checked)}
            data-context-menu-item
            disabled={item.disabled}
            className={`compact-context-menu-item${item.danger ? " danger" : ""}${item.checked ? " checked" : ""}`}
            onClick={(event) => {
              event.stopPropagation();
              onCloseRef.current?.();
              item.onSelect?.();
            }}
          >
            {item.icon ? <span className="compact-context-menu-icon">{item.icon}</span> : null}
            <span className="compact-context-menu-label">{item.label}</span>
            {item.checked === undefined ? null : (
              <span className="compact-context-menu-check" aria-hidden="true">{item.checked ? "✓" : ""}</span>
            )}
          </button>
        )
      ))}
    </div>
  );
}
