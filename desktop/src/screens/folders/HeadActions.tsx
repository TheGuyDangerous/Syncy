import type { RefObject } from "react";
import { Icon } from "../../components/Icon";

export function HeadActions({
  quiet,
  addButton,
  onAdd,
  onTypePath,
}: {
  quiet: boolean;
  addButton: RefObject<HTMLButtonElement | null>;
  onAdd: (from: HTMLButtonElement) => void;
  onTypePath: (from: HTMLButtonElement) => void;
}) {
  return (
    <>
      <button
        type="button"
        className="btn btn--ghost"
        onClick={(e) => onTypePath(e.currentTarget)}
      >
        Add by path…
      </button>
      <button
        type="button"
        ref={addButton}
        className={quiet ? "btn" : "btn btn--primary"}
        onClick={(e) => onAdd(e.currentTarget)}
      >
        <Icon name="plus" />
        Add folder
      </button>
    </>
  );
}
