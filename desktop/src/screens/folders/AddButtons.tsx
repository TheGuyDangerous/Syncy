import { BusyLabel } from "../../components/BusyLabel";

export function AddButtons({
  busy,
  replaces = false,
  onCancel,
}: {
  busy: boolean;
  replaces?: boolean;
  onCancel: () => void;
}) {
  return (
    <>
      <button type="button" className="btn" onClick={onCancel} disabled={busy}>
        Cancel
      </button>
      <button type="submit" className="btn btn--primary" aria-disabled={busy || undefined}>
        <BusyLabel
          busy={busy}
          idle={replaces ? "Replace folder" : "Add folder"}
          working={replaces ? "Replacing…" : "Adding…"}
        />
      </button>
    </>
  );
}
