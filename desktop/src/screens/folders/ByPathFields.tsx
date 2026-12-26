import type { RefObject } from "react";
import { getPlatform } from "../../lib/useWindow";
import { EXAMPLE_PATH } from "./paths";

interface FieldProps {
  field?: RefObject<HTMLInputElement | null>;
  value: string;
  onChange: (value: string) => void;
  missing?: boolean;
}

const plain = { spellCheck: false, autoCapitalize: "off", autoComplete: "off" };

export function IdField({ field, value, onChange, missing }: FieldProps) {
  return (
    <label className="field">
      <span className="field-label">Folder ID</span>
      <input
        ref={field}
        className="input input--mono"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        aria-invalid={missing}
        aria-describedby={missing ? "folders-missing" : "folders-known"}
        {...plain}
      />
    </label>
  );
}

export function NameField({ value, onChange }: FieldProps) {
  return (
    <label className="field">
      <span className="field-label">Name (optional)</span>
      <input
        className="input"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        spellCheck={false}
        autoComplete="off"
      />
    </label>
  );
}

export function PathField({ field, value, onChange, missing }: FieldProps) {
  return (
    <div className="field">
      <label className="field-label" htmlFor="folders-path">
        Path
      </label>
      <input
        id="folders-path"
        ref={field}
        className="input"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        aria-invalid={missing}
        aria-describedby={`folders-path-help${missing ? " folders-missing" : ""}`}
        {...plain}
      />
      <p className="field-help" id="folders-path-help">
        The whole path, like <span className="mono">{EXAMPLE_PATH[getPlatform()]}</span>.
      </p>
    </div>
  );
}
