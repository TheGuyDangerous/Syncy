import { useState, type FormEvent, type RefObject } from "react";
import { BusyLabel } from "../../components/BusyLabel";
import { Dialog } from "../../components/Dialog";
import { PathText } from "../../components/PathText";
import { api, errorMessage, type Folder } from "../../lib/api";
import { DirectionField } from "./DirectionField";
import { FormError } from "./FormError";

export function EditFolderDialog({
  folder,
  onClose,
  onSaved,
  returnFocusRef,
}: {
  folder: Folder;
  onClose: () => void;
  onSaved: (folder: Folder) => void;
  returnFocusRef: RefObject<HTMLElement | null>;
}) {
  const [name, setName] = useState(folder.label);
  const [direction, setDirection] = useState(folder.direction);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      onSaved(await api.editFolder(folder.id, { label: name.trim(), direction }));
    } catch (e) {
      setError(`Couldn't save the changes: ${errorMessage(e)}`);
      setBusy(false);
    }
  }

  return (
    <Dialog open title="Edit folder" busy={busy} onClose={onClose} returnFocusRef={returnFocusRef}>
      <form onSubmit={submit}>
        <div className="field">
          <span className="field-label">Folder</span>
          <PathText path={folder.path} />
        </div>
        <div className="form-grid">
          <label className="field">
            <span className="field-label">Name</span>
            <input
              className="input"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={folder.id}
              spellCheck={false}
              autoComplete="off"
            />
          </label>
          <DirectionField value={direction} onChange={setDirection} />
        </div>
        <FormError message={error} />
        <div className="form-actions">
          <button type="button" className="btn" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="btn btn--primary" aria-disabled={busy || undefined}>
            <BusyLabel busy={busy} idle="Save" working="Saving…" />
          </button>
        </div>
      </form>
    </Dialog>
  );
}
