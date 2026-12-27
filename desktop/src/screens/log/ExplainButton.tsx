import { Icon } from "../../components/Icon";

export function ExplainButton({ busy, onAsk }: { busy: boolean; onAsk: () => void }) {
  return (
    <button
      type="button"
      className="btn btn--sm logs-explain"
      title="Sends the lines shown here to your AI assistant"
      aria-disabled={busy || undefined}
      onClick={onAsk}
    >
      <Icon name="sparkle" size={14} />
      {busy ? "Explaining…" : "Explain these lines"}
    </button>
  );
}
