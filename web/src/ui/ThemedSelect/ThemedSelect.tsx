import "./ThemedSelect.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useCallback,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import { Icon, type IconName } from "../Icon/Icon";

export interface ThemedSelectOption<T extends string = string> {
  value: T;
  label: string;
  icon?: IconName;
  description?: string;
}

export interface ThemedSelectProps<T extends string = string> {
  id?: string;
  labelId?: string;
  ariaLabel?: string;
  value: T;
  options: readonly ThemedSelectOption<T>[];
  onChange: (value: T) => void;
  disabled?: boolean;
  className?: string;
}

export function ThemedSelect<T extends string = string>({
  id,
  labelId,
  ariaLabel,
  value,
  options,
  onChange,
  disabled = false,
  className,
}: ThemedSelectProps<T>) {
  const baseId = useId();
  const listboxId = `${baseId}-listbox`;

  const containerRef = useRef<HTMLDivElement | null>(null);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const optionRefs = useRef(new Map<number, HTMLButtonElement>());

  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(0);
  const [placement, setPlacement] = useState<"bottom" | "top">("bottom");

  const isOpen = open && !disabled;
  const selectedIndex = options.findIndex((opt) => opt.value === value);
  const selectedOption = selectedIndex >= 0 ? options[selectedIndex] : options[0];

  const safeActiveIndex =
    options.length > 0 ? Math.min(Math.max(activeIndex, 0), options.length - 1) : -1;
  const activeOptionId = safeActiveIndex >= 0 ? `${baseId}-opt-${safeActiveIndex}` : undefined;

  useEffect(() => {
    if (disabled && open) {
      setOpen(false);
    }
  }, [disabled, open]);

  useEffect(() => {
    if (!isOpen) {
      return;
    }

    const onPointerDown = (event: PointerEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) {
        setOpen(false);
      }
    };

    document.addEventListener("pointerdown", onPointerDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
    };
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen || safeActiveIndex < 0) {
      return;
    }
    const el = optionRefs.current.get(safeActiveIndex);
    if (el && typeof el.scrollIntoView === "function") {
      el.scrollIntoView({ block: "nearest" });
    }
  }, [isOpen, safeActiveIndex]);

  const closeAndFocusTrigger = useCallback(() => {
    setOpen(false);
    triggerRef.current?.focus();
  }, []);

  const selectIndex = useCallback(
    (index: number) => {
      const option = options[index];
      if (!option) {
        return;
      }
      onChange(option.value);
      setActiveIndex(index);
      closeAndFocusTrigger();
    },
    [closeAndFocusTrigger, onChange, options],
  );

  const openMenu = useCallback((initialIndex: number) => {
    const rect = triggerRef.current?.getBoundingClientRect();
    if (rect) {
      const spaceBelow = window.innerHeight - rect.bottom;
      setPlacement(spaceBelow < 260 && rect.top > spaceBelow ? "top" : "bottom");
    } else {
      setPlacement("bottom");
    }
    setActiveIndex(initialIndex);
    setOpen(true);
  }, []);

  const handleTriggerClick = () => {
    if (disabled || options.length === 0) {
      return;
    }
    if (isOpen) {
      setOpen(false);
      return;
    }
    openMenu(Math.max(selectedIndex, 0));
  };

  const handleKeyDown = (event: ReactKeyboardEvent<HTMLButtonElement>) => {
    if (disabled || isImeComposingEvent(event.nativeEvent) || options.length === 0) {
      return;
    }

    if (!isOpen) {
      if (
        event.key === "Enter" ||
        event.key === " " ||
        event.key === "ArrowDown" ||
        event.key === "ArrowUp"
      ) {
        event.preventDefault();
        const initialIndex =
          event.key === "ArrowUp"
            ? selectedIndex >= 0
              ? selectedIndex
              : options.length - 1
            : Math.max(selectedIndex, 0);
        openMenu(initialIndex);
      }
      return;
    }

    switch (event.key) {
      case "ArrowDown":
        event.preventDefault();
        setActiveIndex((prev) => (prev + 1) % options.length);
        break;
      case "ArrowUp":
        event.preventDefault();
        setActiveIndex((prev) => (prev - 1 + options.length) % options.length);
        break;
      case "Home":
        event.preventDefault();
        setActiveIndex(0);
        break;
      case "End":
        event.preventDefault();
        setActiveIndex(options.length - 1);
        break;
      case "Enter":
      case " ":
        event.preventDefault();
        if (safeActiveIndex >= 0) {
          selectIndex(safeActiveIndex);
        }
        break;
      case "Escape":
        event.preventDefault();
        event.stopPropagation();
        closeAndFocusTrigger();
        break;
      case "Tab":
        setOpen(false);
        break;
      default:
        break;
    }
  };

  return (
    <div ref={containerRef} className={className ? `themed-select ${className}` : "themed-select"}>
      <button
        ref={triggerRef}
        type="button"
        id={id}
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={isOpen}
        aria-controls={listboxId}
        aria-labelledby={labelId}
        aria-label={ariaLabel}
        aria-activedescendant={isOpen ? activeOptionId : undefined}
        disabled={disabled}
        className="themed-select-trigger"
        onClick={handleTriggerClick}
        onKeyDown={handleKeyDown}
      >
        {selectedOption?.icon && (
          <Icon name={selectedOption.icon} className="icon-md themed-select-leading-icon" />
        )}
        <span className="themed-select-value">{selectedOption?.label ?? ""}</span>
        <Icon name="chevron-down" className="icon-sm themed-select-chevron" />
      </button>

      <div
        id={listboxId}
        role="listbox"
        aria-labelledby={labelId}
        aria-label={ariaLabel}
        data-placement={placement}
        hidden={!isOpen}
        className="themed-select-listbox"
      >
        {options.map((opt, index) => {
          const isSelected = opt.value === value;
          const isActive = index === safeActiveIndex;
          const optId = `${baseId}-opt-${index}`;

          return (
            <button
              key={opt.value}
              ref={(node) => {
                if (node) {
                  optionRefs.current.set(index, node);
                } else {
                  optionRefs.current.delete(index);
                }
              }}
              id={optId}
              type="button"
              role="option"
              tabIndex={-1}
              aria-selected={isSelected}
              data-active={isActive ? "true" : undefined}
              className="themed-select-option"
              onMouseEnter={() => setActiveIndex(index)}
              onClick={() => selectIndex(index)}
            >
              <span className="themed-select-option-main">
                {opt.icon && <Icon name={opt.icon} className="icon-md themed-select-option-icon" />}
                <span className="themed-select-option-copy">
                  <span className="themed-select-option-label">{opt.label}</span>
                  {opt.description && (
                    <span className="themed-select-option-desc">{opt.description}</span>
                  )}
                </span>
              </span>
              {isSelected && <Icon name="check" className="icon-sm themed-select-check" />}
            </button>
          );
        })}
      </div>
    </div>
  );
}
