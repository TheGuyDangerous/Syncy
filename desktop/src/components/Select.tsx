import { useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { Icon } from "./Icon";

const LIST_MAX = 280;
const OPTION_HEIGHT = 32;
const LIST_FRAME = 10; // padding and border
const LIST_GAP = 4;
const LIST_ROOM = 12; // between the list and the edge of the panel, for its shadow

export interface SelectOption {
  value: string;
  label: string;
}

export function Select({
  value,
  onChange,
  options,
  ariaLabel,
  describedBy,
  placeholder,
}: {
  value: string;
  onChange: (value: string) => void;
  options: SelectOption[];
  ariaLabel?: string;
  /** Id of a text that explains the choice. */
  describedBy?: string;
  placeholder?: string;
}) {
  const [open, setOpen] = useState(false);
  const [place, setPlace] = useState({ above: false, maxHeight: LIST_MAX });
  const [active, setActive] = useState(0);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const listRef = useRef<HTMLUListElement>(null);
  const typed = useRef({ text: "", at: 0 });
  const id = useId();

  const selectedIndex = options.findIndex((o) => o.value === value);
  const selected = selectedIndex >= 0 ? options[selectedIndex] : undefined;

  function show() {
    if (options.length === 0) return;
    setActive(selectedIndex >= 0 ? selectedIndex : 0);
    setPlace(findPlace());
    setOpen(true);
  }

  // Opens downwards, unless there is no room for the list and more of it above.
  function findPlace() {
    const button = buttonRef.current;
    const area = button?.closest(".dialog, .panel")?.getBoundingClientRect();
    if (!button || !area) return { above: false, maxHeight: LIST_MAX };
    const at = button.getBoundingClientRect();
    const below = area.bottom - at.bottom - LIST_GAP - LIST_ROOM;
    const over = at.top - area.top - LIST_GAP - LIST_ROOM;
    const needed = Math.min(options.length * OPTION_HEIGHT + LIST_FRAME, LIST_MAX);
    const above = below < needed && over > below;
    const room = Math.max(above ? over : below, 3 * OPTION_HEIGHT);
    return { above, maxHeight: Math.min(room, LIST_MAX) };
  }

  function hide(refocus: boolean) {
    setOpen(false);
    if (refocus) buttonRef.current?.focus();
  }

  function choose(index: number) {
    const opt = options[index];
    if (opt) onChange(opt.value);
    hide(true);
  }

  useEffect(() => {
    if (!open) return;
    listRef.current?.focus();
    const onDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", onDown);
    return () => document.removeEventListener("pointerdown", onDown);
  }, [open]);

  useEffect(() => {
    if (!open) return;
    listRef.current?.querySelector(`[data-index="${active}"]`)?.scrollIntoView({ block: "nearest" });
  }, [open, active]);

  function onListKey(e: KeyboardEvent<HTMLUListElement>) {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setActive((i) => Math.min(i + 1, options.length - 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setActive((i) => Math.max(i - 1, 0));
    } else if (e.key === "Home") {
      e.preventDefault();
      setActive(0);
    } else if (e.key === "End") {
      e.preventDefault();
      setActive(options.length - 1);
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      choose(active);
    } else if (e.key === "Escape") {
      e.preventDefault();
      hide(true);
    } else if (e.key === "Tab") {
      setOpen(false);
    } else if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
      const now = Date.now();
      const text = (now - typed.current.at > 600 ? "" : typed.current.text) + e.key.toLowerCase();
      typed.current = { text, at: now };
      const hit = options.findIndex((o) => o.label.toLowerCase().startsWith(text));
      if (hit >= 0) setActive(hit);
    }
  }

  function onTriggerKey(e: KeyboardEvent<HTMLButtonElement>) {
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      show();
    }
  }

  return (
    <div className="select-wrap" ref={rootRef}>
      <button
        ref={buttonRef}
        type="button"
        className="input select-trigger"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-labelledby={ariaLabel ? `${id}label ${id}value` : undefined}
        aria-describedby={describedBy}
        onClick={() => (open ? hide(false) : show())}
        onKeyDown={onTriggerKey}
      >
        <span
          id={`${id}value`}
          className={selected ? "select-value" : "select-value select-value--empty"}
        >
          {selected ? selected.label : (placeholder ?? "Select…")}
        </span>
        <Icon name="chevron" size={14} />
      </button>
      {/* Read together with the value, so both the name and the choice are heard. */}
      <span id={`${id}label`} hidden>
        {ariaLabel}
      </span>
      {open ? (
        <ul
          ref={listRef}
          className={place.above ? "select-list select-list--above" : "select-list"}
          style={{ maxHeight: place.maxHeight }}
          role="listbox"
          tabIndex={0}
          aria-label={ariaLabel}
          aria-activedescendant={`${id}o${active}`}
          onKeyDown={onListKey}
        >
          {options.map((opt, i) => (
            <li
              key={opt.value}
              id={`${id}o${i}`}
              data-index={i}
              role="option"
              aria-selected={opt.value === value}
              className={i === active ? "select-opt select-opt--active" : "select-opt"}
              onMouseEnter={() => setActive(i)}
              onClick={() => choose(i)}
            >
              <span className="select-value">{opt.label}</span>
              {opt.value === value ? <Icon name="check" size={14} /> : null}
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  );
}
