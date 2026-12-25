import { Children, Fragment, isValidElement, useEffect, useId, useLayoutEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import Icon from "../Icon";
import { t } from "../../i18n";

function optionText(children) {
  return Children.toArray(children)
    .map((part) => (typeof part === "string" || typeof part === "number" ? String(part) : ""))
    .join("")
    .trim();
}

function collectOptions(children) {
  const options = [];
  function addOption(option, groupLabel) {
    const label = optionText(option.props.children);
    const value = String(option.props.value ?? label);
    const icon = typeof option.props["data-icon"] === "string" ? option.props["data-icon"] : "";
    options.push({ value, label, group: groupLabel, icon });
  }
  Children.forEach(children, (child) => {
    if (!isValidElement(child)) return;
    if (child.type === "optgroup") {
      const groupLabel = typeof child.props.label === "string" ? child.props.label : "";
      Children.forEach(child.props.children, (nested) => {
        if (isValidElement(nested) && nested.type === "option") addOption(nested, groupLabel);
      });
      return;
    }
    if (child.type === "option") addOption(child, "");
  });
  return options;
}

export default function Select({ value, onChange, children, className = "", disabled = false, "aria-label": ariaLabel }) {
  const options = useMemo(() => collectOptions(children), [children]);
  const selectedValue = value === undefined || value === null ? "" : String(value);
  const selectedIndex = options.findIndex((option) => option.value === selectedValue);
  const selectedOption = selectedIndex >= 0 ? options[selectedIndex] : null;
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(selectedIndex >= 0 ? selectedIndex : 0);
  const [menuStyle, setMenuStyle] = useState(null);
  const rootRef = useRef(null);
  const triggerRef = useRef(null);
  const menuRef = useRef(null);
  const listId = useId();

  function closeMenu() {
    setOpen(false);
  }

  function choose(option) {
    if (!option) return;
    if (option.value !== selectedValue) {
      onChange?.({ target: { value: option.value } });
    }
    setOpen(false);
    triggerRef.current?.focus();
  }

  function openMenu(startIndex = null) {
    if (disabled || !options.length) return;
    const nextIndex = startIndex === null
      ? (selectedIndex >= 0 ? selectedIndex : 0)
      : startIndex;
    setActiveIndex(Math.max(0, Math.min(options.length - 1, nextIndex)));
    setOpen(true);
  }

  function updateMenuPosition() {
    const trigger = triggerRef.current;
    if (!trigger) return;
    const rect = trigger.getBoundingClientRect();
    const padding = 10;
    const spaceBelow = window.innerHeight - rect.bottom - padding;
    const spaceAbove = rect.top - padding;
    const estimatedHeight = menuRef.current?.scrollHeight || 260;
    const openUp = spaceBelow < Math.min(estimatedHeight, 260) && spaceAbove > spaceBelow;
    const maxHeight = Math.max(120, Math.min(340, openUp ? spaceAbove : spaceBelow));
    const nextStyle = {
      position: "fixed",
      left: `${Math.max(padding, Math.min(rect.left, window.innerWidth - Math.max(rect.width, 120) - padding))}px`,
      width: `${Math.max(rect.width, 120)}px`,
      maxHeight: `${maxHeight}px`,
      zIndex: 300,
    };
    if (openUp) {
      nextStyle.bottom = `${window.innerHeight - rect.top + 6}px`;
    } else {
      nextStyle.top = `${rect.bottom + 6}px`;
    }
    setMenuStyle(nextStyle);
  }

  useLayoutEffect(() => {
    if (!open) {
      setMenuStyle(null);
      return;
    }
    updateMenuPosition();
  }, [open, options.length]);

  useEffect(() => {
    if (!open) return undefined;
    function handlePointerDown(event) {
      if (rootRef.current?.contains(event.target)) return;
      if (menuRef.current?.contains(event.target)) return;
      closeMenu();
    }
    function handleViewportChange() {
      updateMenuPosition();
    }
    document.addEventListener("mousedown", handlePointerDown, true);
    window.addEventListener("resize", handleViewportChange);
    window.addEventListener("scroll", handleViewportChange, true);
    return () => {
      document.removeEventListener("mousedown", handlePointerDown, true);
      window.removeEventListener("resize", handleViewportChange);
      window.removeEventListener("scroll", handleViewportChange, true);
    };
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const active = menuRef.current?.querySelector(`[data-option-index="${activeIndex}"]`);
    active?.scrollIntoView({ block: "nearest" });
  }, [open, activeIndex]);

  useEffect(() => {
    if (disabled) setOpen(false);
  }, [disabled]);

  function moveActive(delta) {
    if (!options.length) return;
    let next = activeIndex;
    for (let count = 0; count < options.length; count += 1) {
      next = (next + delta + options.length) % options.length;
      if (!options[next].disabled) {
        setActiveIndex(next);
        return;
      }
    }
  }

  function handleKeyDown(event) {
    if (disabled) return;
    const { key } = event;
    if (key === "ArrowDown" || key === "ArrowUp") {
      event.preventDefault();
      if (!open) {
        openMenu(key === "ArrowDown" ? 0 : options.length - 1);
        return;
      }
      moveActive(key === "ArrowDown" ? 1 : -1);
    } else if (key === "Enter" || key === " ") {
      event.preventDefault();
      if (open) {
        choose(options[activeIndex]);
      } else {
        openMenu();
      }
    } else if (key === "Escape" && open) {
      event.preventDefault();
      event.stopPropagation();
      closeMenu();
    } else if (key === "Tab" && open) {
      closeMenu();
    } else if (key === "Home" && open) {
      event.preventDefault();
      setActiveIndex(0);
    } else if (key === "End" && open) {
      event.preventDefault();
      setActiveIndex(options.length - 1);
    }
  }

  const menu = open && typeof document !== "undefined" ? createPortal(
    <div
      ref={menuRef}
      id={listId}
      className="custom-select-menu"
      role="listbox"
      aria-label={ariaLabel}
      style={menuStyle || { position: "fixed", left: 0, top: 0, visibility: "hidden" }}
    >
      {options.map((option, index) => {
        const showGroup = option.group && option.group !== options[index - 1]?.group;
        const active = index === activeIndex;
        const selected = option.value === selectedValue;
        return (
          <Fragment key={`${option.group}|${option.value}|${index}`}>
            {showGroup ? <div className="custom-select-group-label" role="presentation">{option.group}</div> : null}
            <div
              id={`${listId}-option-${index}`}
              data-option-index={index}
              role="option"
              aria-selected={selected}
              className={`custom-select-option${active ? " active" : ""}${selected ? " selected" : ""}`}
              onMouseDown={(event) => event.preventDefault()}
              onMouseEnter={() => setActiveIndex(index)}
              onClick={() => choose(option)}
            >
              <span className="custom-select-option-label">
                {option.icon ? <Icon type={option.icon} className="custom-select-option-icon" /> : null}
                <span>{option.label}</span>
              </span>
              {selected ? <span className="custom-select-check" aria-hidden="true">✓</span> : null}
            </div>
          </Fragment>
        );
      })}
    </div>,
    document.body,
  ) : null;

  return (
    <div ref={rootRef} className={`custom-select${open ? " open" : ""} ${className}`.trim()}>
      <button
        ref={triggerRef}
        type="button"
        className="custom-select-trigger"
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={open ? listId : undefined}
        aria-activedescendant={open ? `${listId}-option-${activeIndex}` : undefined}
        aria-label={ariaLabel}
        disabled={disabled}
        onClick={() => {
          if (open) closeMenu();
          else openMenu();
        }}
        onKeyDown={handleKeyDown}
      >
        <span className="custom-select-value">
          {selectedOption?.icon ? <Icon type={selectedOption.icon} className="custom-select-value-icon" /> : null}
          <span className="custom-select-value-text">{selectedOption?.label ?? (selectedValue || t("common.selectPlaceholder"))}</span>
        </span>
        <Icon type="arrowRight" className="custom-select-chevron" />
      </button>
      {menu}
    </div>
  );
}
