import { useId } from "react";
import { Select } from "../../components/Select";
import type { Direction } from "../../lib/api";
import { DIRECTIONS, DIRECTION_OPTIONS } from "./directions";

export function DirectionField({
  value,
  onChange,
}: {
  value: Direction;
  onChange: (value: Direction) => void;
}) {
  const helpId = useId();
  return (
    <div className="field">
      <span className="field-label" aria-hidden="true">
        Direction
      </span>
      <Select
        value={value}
        onChange={(v) => onChange(v as Direction)}
        options={DIRECTION_OPTIONS}
        ariaLabel="Direction"
        describedBy={helpId}
      />
      <p className="field-help" id={helpId}>
        {DIRECTIONS[value].help}
      </p>
    </div>
  );
}
