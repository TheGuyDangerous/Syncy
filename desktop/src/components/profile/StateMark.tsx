import type { Mark } from "./engineSummary";

const shapes: Record<Mark, React.ReactNode> = {
  ok: <path d="m3.6 6.2 1.7 1.7 3.2-3.6" />,
  attention: <path d="M6 3v3.4M6 8.8v.01" />,
  waiting: null,
  off: <path d="M3.6 6h4.8" />,
};

export function StateMark({ mark }: { mark: Mark }) {
  return (
    <svg
      className={`state-mark state-mark--${mark}`}
      width="12"
      height="12"
      viewBox="0 0 12 12"
      aria-hidden="true"
    >
      <circle cx="6" cy="6" r={mark === "waiting" ? 4.75 : 6} />
      {shapes[mark]}
    </svg>
  );
}
