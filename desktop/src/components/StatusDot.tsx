export type Tone = "ok" | "sync" | "idle";

export function StatusDot({ tone }: { tone: Tone }) {
  return <span className={`dot dot--${tone}`} aria-hidden="true" />;
}

export function StatusText({ tone, label }: { tone: Tone; label: string }) {
  return (
    <span className="status">
      <StatusDot tone={tone} />
      {label}
    </span>
  );
}
