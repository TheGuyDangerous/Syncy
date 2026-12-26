import { useId, type ReactNode } from "react";

export function RadioTiles<T extends string>({
  label,
  kind,
  options,
  value,
  onChange,
  render,
}: {
  label: string;
  kind: "icon" | "tone";
  options: readonly { value: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
  render: (value: T) => ReactNode;
}) {
  const id = useId();
  return (
    <div className="tiles-block" role="radiogroup" aria-labelledby={id}>
      <p className="field-label" id={id}>
        {label}
      </p>
      <div className={`tiles tiles--${kind}`}>
        {options.map((option) => (
          <label key={option.value} className="tile" title={option.label}>
            <input
              type="radio"
              name={id}
              aria-label={option.label}
              checked={option.value === value}
              onChange={() => onChange(option.value)}
            />
            <span className="tile-face">{render(option.value)}</span>
          </label>
        ))}
      </div>
    </div>
  );
}
