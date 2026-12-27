import { useRef, type ReactNode } from "react";
import { CopyButton } from "./CopyButton";
import { Segmented } from "./Segmented";

export function FilterBar<T extends string>({
  label,
  value,
  options,
  onChange,
  text,
  children,
}: {
  label: string;
  value: T;
  options: readonly { value: T; label: string }[];
  onChange: (value: T) => void;
  text: string;
  children?: ReactNode;
}) {
  const source = useRef<HTMLSpanElement>(null);
  return (
    <div className="filter-bar">
      <Segmented label={label} value={value} options={options} onChange={onChange} />
      {text ? (
        <div className="filter-bar-actions">
          {children}
          <CopyButton text={text} source={source} what="this list" />
          <span className="sr-only filter-bar-source" aria-hidden="true" ref={source}>
            {label}
          </span>
        </div>
      ) : null}
    </div>
  );
}
