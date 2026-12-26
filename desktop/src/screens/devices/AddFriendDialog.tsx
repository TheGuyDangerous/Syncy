import { useEffect, useRef, useState, type FormEvent, type RefObject } from "react";
import { BusyLabel } from "../../components/BusyLabel";
import { Dialog } from "../../components/Dialog";
import { CodeNote } from "./CodeNote";
import { useAddFriend, type AddFriendProps } from "./useAddFriend";

export function AddFriendDialog({
  onClose,
  returnFocusRef,
  ...props
}: AddFriendProps & {
  onClose: () => void;
  returnFocusRef: RefObject<HTMLElement | null>;
}) {
  const [code, setCode] = useState("");
  const { busy, error, setError, result, setResult, send } = useAddFriend(props);
  const field = useRef<HTMLInputElement>(null);
  const done = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (result) done.current?.focus();
  }, [result]);

  function submit(e: FormEvent) {
    e.preventDefault();
    const trimmed = code.trim();
    if (trimmed && !busy && !result) void send(trimmed);
  }

  function another() {
    setCode("");
    setResult(null);
    field.current?.focus();
  }

  return (
    <Dialog open title="Add a friend" onClose={onClose} returnFocusRef={returnFocusRef}>
      <form onSubmit={submit}>
        <div className="field">
          <label className="field-label" htmlFor="devices-code">
            Their invite code
          </label>
          <input
            id="devices-code"
            ref={field}
            className="input input--mono"
            value={code}
            onChange={(e) => {
              setCode(e.target.value);
              setError(null);
            }}
            readOnly={busy || result !== null}
            placeholder="SYNCY1-…"
            aria-invalid={error !== null}
            aria-describedby="devices-code-note"
            spellCheck={false}
            autoCapitalize="off"
            autoComplete="off"
          />
          <CodeNote error={error} result={result} />
        </div>
        {result ? (
          <div className="form-actions">
            <button type="button" className="btn" onClick={another}>
              Add another
            </button>
            <button type="button" ref={done} className="btn btn--primary" onClick={onClose}>
              Done
            </button>
          </div>
        ) : (
          <div className="form-actions">
            <button type="button" className="btn" onClick={onClose}>
              {busy ? "Close" : "Cancel"}
            </button>
            <button
              type="submit"
              className="btn btn--primary"
              disabled={!code.trim()}
              aria-disabled={busy || undefined}
            >
              <BusyLabel busy={busy} idle="Send request" working="Sending…" />
            </button>
          </div>
        )}
      </form>
    </Dialog>
  );
}
