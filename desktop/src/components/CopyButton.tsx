import type { RefObject } from "react";
import { useCopy } from "../lib/useCopy";
import { Icon } from "./Icon";

export function CopyButton({
  text,
  source,
  what,
  onFailed,
}: {
  text: string;
  source: RefObject<HTMLElement | null>;
  what?: string;
  onFailed?: () => void;
}) {
  const { copied, copy } = useCopy(text, source, onFailed);
  const label = copied ? "Copied" : "Copy";
  return (
    <>
      <button
        type="button"
        className="btn btn--sm btn--copy"
        aria-label={what ? `${label} ${what}` : undefined}
        onClick={() => void copy()}
      >
        <Icon name={copied ? "copied" : "copy"} />
        {label}
      </button>
      <span className="sr-only" role="status">
        {copied ? "Copied" : ""}
      </span>
    </>
  );
}
