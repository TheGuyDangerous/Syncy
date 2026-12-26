import { useState, type FormEvent } from "react";
import { Dialog } from "../../components/Dialog";
import { PathText } from "../../components/PathText";
import { api, errorMessage, type Direction } from "../../lib/api";
import { AddButtons } from "./AddButtons";
import { DirectionField } from "./DirectionField";
import { FormError } from "./FormError";
import { baseName, pickFolder, slugId } from "./paths";
import { useAddFolder, type AddDialogProps } from "./useAddFolder";

export function AddFolderDialog({
  firstPath,
  folders,
  onClose,
  onAdded,
  returnFocusRef,
}: AddDialogProps & { firstPath: string }) {
  const [path, setPath] = useState(firstPath);
  const [name, setName] = useState(baseName(firstPath));
  const [direction, setDirection] = useState<Direction>("sendreceive");
  const { busy, error, setError, add } = useAddFolder(onAdded);
  const id = slugId(baseName(path), folders ?? []);

  async function chooseAnother() {
    setError(null);
    try {
      const dir = await pickFolder();
      if (!dir) return;
      setPath(dir);
      setName((n) => (n === baseName(path) ? baseName(dir) : n));
    } catch (e) {
      setError(`Couldn't open the folder picker: ${errorMessage(e)}`);
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault();
    void add(async () => ({
      id: folders ? id : slugId(baseName(path), await api.folders()),
      path,
      label: name.trim() || undefined,
      direction,
    }));
  }

  return (
    <Dialog open title="Add folder" busy={busy} onClose={onClose} returnFocusRef={returnFocusRef}>
      <form onSubmit={submit}>
        <div className="field">
          <span className="field-label">Folder</span>
          <PathText path={path} />
        </div>
        <div className="form-grid">
          <label className="field">
            <span className="field-label">Name</span>
            <input
              className="input"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={id}
              spellCheck={false}
              autoComplete="off"
            />
          </label>
          <DirectionField value={direction} onChange={setDirection} />
        </div>
        <p className="field-help folders-id">
          Adds as <span className="mono">{id}</span>
        </p>
        <FormError message={error} />
        <div className="form-actions">
          <button
            type="button"
            className="btn btn--ghost form-actions-start"
            onClick={chooseAnother}
            disabled={busy}
          >
            Choose another…
          </button>
          <AddButtons busy={busy} onCancel={onClose} />
        </div>
      </form>
    </Dialog>
  );
}
