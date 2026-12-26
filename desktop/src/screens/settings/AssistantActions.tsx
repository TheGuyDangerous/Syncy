import { BusyLabel } from "../../components/BusyLabel";
import type { Assistant } from "./useAssistant";

export function AssistantActions({ assistant }: { assistant: Assistant }) {
  const { busy, result, unsaved, test } = assistant;
  return (
    <>
      <div className="settings-actions">
        <div className="settings-messages" role="status">
          {result?.ok ? <p className="form-ok">{result.text}</p> : null}
          {unsaved ? <p>Not saved yet</p> : null}
        </div>
        <button
          type="button"
          className="btn"
          onClick={() => void test()}
          aria-disabled={busy !== null || undefined}
        >
          <BusyLabel busy={busy === "test"} idle="Test connection" working="Testing…" />
        </button>
        <button
          type="submit"
          className="btn btn--primary"
          aria-disabled={busy !== null || undefined}
        >
          <BusyLabel busy={busy === "save"} idle="Save" working="Saving…" />
        </button>
      </div>
      {result && !result.ok ? (
        <p className="form-error" role="alert">
          {result.text}
        </p>
      ) : null}
    </>
  );
}
