export type Tone = "ok" | "sync" | "warn" | "danger" | "idle";

export function StatusDot({ tone }: { tone: Tone }) {
  return <span className={`dot dot--${tone}`} aria-hidden="true" />;
}

/** A dot and a word. "sync" pulses slowly, for something that is running now. */
export function StatusText({ tone, label }: { tone: Tone; label: string }) {
  return (
    <span className="status">
      <StatusDot tone={tone} />
      {label}
    </span>
  );
}

/** The old name, until every screen uses StatusText. */
export const StatusPill = StatusText;
