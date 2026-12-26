import { useRef, useState, type FormEvent } from "react";
import { Dialog } from "../../components/Dialog";
import { Notice } from "../../components/Notice";
import type { Direction } from "../../lib/api";
import { AddButtons } from "./AddButtons";
import { IdField, NameField, PathField } from "./ByPathFields";
import { DirectionField } from "./DirectionField";
import { FormError } from "./FormError";
import { useAddFolder, type AddDialogProps } from "./useAddFolder";

export function AddByPathDialog({ folders, onClose, onAdded, returnFocusRef }: AddDialogProps) {
  const [id, setId] = useState("");
  const [name, setName] = useState("");
  const [path, setPath] = useState("");
  const [direction, setDirection] = useState<Direction>("sendreceive");
  const [tried, setTried] = useState(false);
  const { busy, error, add } = useAddFolder(onAdded);
  const idField = useRef<HTMLInputElement>(null);
  const pathField = useRef<HTMLInputElement>(null);

  const noId = !id.trim();
  const noPath = !path.trim();
  const missing = tried && (noId || noPath);
  const known = folders?.find((f) => f.id === id.trim());

  function submit(e: FormEvent) {
    e.preventDefault();
    setTried(true);
    if (noId || noPath) {
      (noId ? idField : pathField).current?.focus();
      return;
    }
    void add(() => ({
      id: id.trim(),
      path: path.trim(),
      label: name.trim() || undefined,
      direction,
      paused: known?.paused,
    }));
  }

  return (
    <Dialog
      open
      title="Add a folder by path"
      busy={busy}
      onClose={onClose}
      returnFocusRef={returnFocusRef}
    >
      <form onSubmit={submit}>
        <div>
          <div className="form-grid">
            <IdField field={idField} value={id} onChange={setId} missing={missing && noId} />
            <NameField value={name} onChange={setName} />
          </div>
          <div id="folders-known" className="folders-known" role="status">
            {known ? (
              <Notice
                tone="info"
                message={
                  <>
                    This ID is in use. Adding it again replaces the path, name and direction of{" "}
                    <bdi>{known.label || known.id}</bdi>.
                  </>
                }
              />
            ) : null}
          </div>
        </div>
        <PathField field={pathField} value={path} onChange={setPath} missing={missing && noPath} />
        <DirectionField value={direction} onChange={setDirection} />
        <FormError
          id="folders-missing"
          message={missing ? "Folder ID and path are required." : error}
        />
        <div className="form-actions">
          <AddButtons busy={busy} replaces={known !== undefined} onCancel={onClose} />
        </div>
      </form>
    </Dialog>
  );
}
