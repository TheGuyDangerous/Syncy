import { useEffect, useRef, useState, type FormEvent, type RefObject } from "react";
import { open } from "@tauri-apps/plugin-dialog";
import { api, errorMessage, type Direction, type Folder, type NewFolder } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { useApi } from "../lib/useApi";
import { getPlatform } from "../lib/useWindow";
import { Badge } from "../components/Badge";
import { BusyLabel } from "../components/BusyLabel";
import { Dialog } from "../components/Dialog";
import { EmptyState } from "../components/EmptyState";
import { Icon } from "../components/Icon";
import { List, Row, RowConfirm } from "../components/List";
import { Loading } from "../components/Loading";
import { Notice } from "../components/Notice";
import { PathText } from "../components/PathText";
import { Screen } from "../components/Screen";
import { Select } from "../components/Select";
import { useToast } from "../components/Toast";

const DIRECTIONS: Record<Direction, { label: string; help: string }> = {
  sendreceive: { label: "Send & receive", help: "Changes go both ways." },
  sendonly: {
    label: "Send only",
    help: "Your changes go out. Changes by others don't come in.",
  },
  receiveonly: {
    label: "Receive only",
    help: "Changes by others come in. Yours don't go out.",
  },
};

const DIRECTION_OPTIONS = Object.entries(DIRECTIONS).map(([value, { label }]) => ({
  value,
  label,
}));

const EXAMPLE_PATH = {
  macos: "/Users/you/Documents",
  windows: "C:\\Users\\you\\Documents",
  linux: "/home/you/Documents",
};

function baseName(p: string) {
  return p.split(/[\\/]/).filter(Boolean).pop() ?? p;
}

function slugId(name: string, folders: Folder[]) {
  const taken = new Set(folders.map((f) => f.id));
  const base =
    name
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-+|-+$/g, "") || "folder";
  if (!taken.has(base)) return base;
  let n = 2;
  while (taken.has(`${base}-${n}`)) n++;
  return `${base}-${n}`;
}

/** The system's folder picker. Null when the user cancels it. */
async function pickFolder(): Promise<string | null> {
  const dir = await open({ directory: true, multiple: false, title: "Choose a folder to sync" });
  return typeof dir === "string" ? dir : null;
}

interface Problem {
  title: string;
  message: string;
}

export default function Folders({ autoOpen = false }: NavigateProps & { autoOpen?: boolean }) {
  const { data, error, loading, reload } = useApi(api.folders, "folders");
  const toast = useToast();

  const [picked, setPicked] = useState<string | null>(null);
  const [byPath, setByPath] = useState(false);
  const picking = useRef(false);

  const [confirmId, setConfirmId] = useState<string | null>(null);
  const [removing, setRemoving] = useState(false);
  const [removedId, setRemovedId] = useState<string | null>(null);
  const [problem, setProblem] = useState<Problem | null>(null);

  const addButton = useRef<HTMLButtonElement>(null);
  const opener = useRef<HTMLButtonElement>(null);
  const notices = useRef<HTMLDivElement>(null);

  // The list must not move while the user answers a question about it.
  const asking = picked !== null || byPath || confirmId !== null;
  useEffect(() => {
    if (asking) return;
    const t = window.setInterval(reload, 15000);
    return () => window.clearInterval(t);
  }, [asking, reload]);

  // A new answer from the engine no longer has the removed folder.
  useEffect(() => setRemovedId(null), [data]);

  // The row that caused it can be far down the list.
  useEffect(() => {
    if (problem) notices.current?.scrollIntoView({ block: "nearest" });
  }, [problem]);

  async function choose(from: HTMLButtonElement | null) {
    if (picking.current) return;
    picking.current = true;
    opener.current = from;
    setProblem(null);
    try {
      const dir = await pickFolder();
      if (dir) setPicked(dir);
    } catch (e) {
      setProblem({ title: "Couldn't open the folder picker", message: errorMessage(e) });
    } finally {
      picking.current = false;
    }
  }

  // Opened with "Add folder" on another screen: go straight to the picker, once.
  const opened = useRef(false);
  useEffect(() => {
    if (!autoOpen || opened.current) return;
    opened.current = true;
    void choose(addButton.current);
  }, [autoOpen]);

  function closeDialog() {
    setPicked(null);
    setByPath(false);
  }

  function added(name: string) {
    // The button of the empty state is about to go away.
    opener.current = addButton.current;
    closeDialog();
    toast(`Added ${name}`);
    reload();
  }

  function remove(folder: Folder) {
    const name = folder.label || folder.id;
    setRemoving(true);
    setProblem(null);
    api
      .removeFolder(folder.id)
      .then(() => {
        setRemovedId(folder.id);
        toast(`Stopped syncing ${name}. Files stay on disk.`);
        reload();
      })
      .catch((e: unknown) => {
        setProblem({ title: `Couldn't remove ${name}`, message: errorMessage(e) });
      })
      .finally(() => {
        setRemoving(false);
        setConfirmId(null);
      });
  }

  function row(f: Folder) {
    const name = f.label || f.id;
    const asked = confirmId === f.id;
    return (
      <Row
        key={f.id}
        icon="folder"
        title={name}
        badges={f.paused ? <Badge>Paused</Badge> : null}
        detail={<PathText path={f.path} />}
        meta={DIRECTIONS[f.direction]?.label ?? f.direction}
        actions={
          <button
            type="button"
            className="icon-btn"
            aria-label={`Remove ${name}`}
            title="Remove"
            aria-expanded={asked}
            onClick={() => {
              if (!removing) setConfirmId(asked ? null : f.id);
            }}
          >
            <Icon name="trash" />
          </button>
        }
        below={
          asked ? (
            <RowConfirm
              question="Stop syncing? Files stay on disk."
              confirmLabel="Remove"
              busyLabel="Removing…"
              busy={removing}
              onConfirm={() => remove(f)}
              onCancel={() => setConfirmId(null)}
            />
          ) : null
        }
      />
    );
  }

  const folders = data?.filter((f) => f.id !== removedId);
  const empty = folders?.length === 0;
  // When the engine is gone both say the same. The one with Retry stays.
  const shownProblem = problem && problem.message !== error ? problem : null;

  return (
    <Screen
      title="Folders"
      actions={
        <>
          <button
            type="button"
            className="btn btn--ghost"
            onClick={(e) => {
              opener.current = e.currentTarget;
              setByPath(true);
            }}
          >
            Add by path…
          </button>
          <button
            type="button"
            ref={addButton}
            className={empty ? "btn" : "btn btn--primary"}
            onClick={(e) => choose(e.currentTarget)}
          >
            <Icon name="plus" />
            Add folder
          </button>
        </>
      }
    >
      {error || shownProblem ? (
        <div className="folders-notices" ref={notices}>
          {error ? (
            <Notice title="Couldn't load your folders" message={error} onRetry={reload} />
          ) : null}
          {shownProblem ? <Notice {...shownProblem} /> : null}
        </div>
      ) : null}

      {loading && !folders && !error ? <Loading /> : null}

      {empty ? (
        <EmptyState
          icon="folder"
          title="No folders yet"
          hint="Choose a folder on this device. Syncy keeps it in step with the devices you connect."
          action={
            <button
              type="button"
              className="btn btn--primary"
              onClick={(e) => choose(e.currentTarget)}
            >
              Choose a folder…
            </button>
          }
        />
      ) : folders ? (
        <List label="Folders">{folders.map(row)}</List>
      ) : null}

      {picked !== null ? (
        <AddFolderDialog
          firstPath={picked}
          folders={data}
          onClose={closeDialog}
          onAdded={added}
          returnFocusRef={opener}
        />
      ) : null}
      {byPath ? (
        <AddByPathDialog
          folders={data}
          onClose={closeDialog}
          onAdded={added}
          returnFocusRef={opener}
        />
      ) : null}
    </Screen>
  );
}

interface AddDialogProps {
  /** Null until the engine has answered once. */
  folders: Folder[] | null;
  onClose: () => void;
  onAdded: (name: string) => void;
  returnFocusRef: RefObject<HTMLElement | null>;
}

function useAddFolder(onAdded: (name: string) => void) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function add(make: () => NewFolder | Promise<NewFolder>) {
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      const folder = await make();
      await api.addFolder(folder);
      onAdded(folder.label || folder.id);
    } catch (e) {
      setError(`Couldn't add this folder: ${errorMessage(e)}`);
      setBusy(false);
    }
  }

  return { busy, error, setError, add };
}

/** The folder is already chosen, only its name and direction are open. */
function AddFolderDialog({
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
      // A name that was typed stays.
      setName((n) => (n === baseName(path) ? baseName(dir) : n));
    } catch (e) {
      setError(`Couldn't open the folder picker: ${errorMessage(e)}`);
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault();
    void add(async () => ({
      // The engine replaces a folder that has the same id, so without a list to
      // compare with, ask for it first.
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

function AddByPathDialog({ folders, onClose, onAdded, returnFocusRef }: AddDialogProps) {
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
        <div className="form-grid">
          <label className="field">
            <span className="field-label">Folder ID</span>
            <input
              ref={idField}
              className="input input--mono"
              value={id}
              onChange={(e) => setId(e.target.value)}
              placeholder="documents"
              aria-invalid={missing && noId}
              aria-describedby={missing && noId ? "folders-missing" : undefined}
              spellCheck={false}
              autoCapitalize="off"
              autoComplete="off"
            />
          </label>
          <label className="field">
            <span className="field-label">Name (optional)</span>
            <input
              className="input"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Documents"
              spellCheck={false}
              autoComplete="off"
            />
          </label>
        </div>
        <label className="field">
          <span className="field-label">Path</span>
          <input
            ref={pathField}
            className="input input--mono"
            value={path}
            onChange={(e) => setPath(e.target.value)}
            placeholder={EXAMPLE_PATH[getPlatform()]}
            aria-invalid={missing && noPath}
            aria-describedby={missing && noPath ? "folders-missing" : undefined}
            spellCheck={false}
            autoCapitalize="off"
            autoComplete="off"
          />
        </label>
        <DirectionField value={direction} onChange={setDirection} />
        {known ? (
          <p className="field-help folders-id" role="status">
            This ID is in use. Adding it again replaces the path, name and direction of{" "}
            <bdi>{known.label || known.id}</bdi>.
          </p>
        ) : null}
        <FormError
          id="folders-missing"
          message={missing ? "Folder ID and path are required." : error}
        />
        <div className="form-actions">
          <AddButtons busy={busy} onCancel={onClose} />
        </div>
      </form>
    </Dialog>
  );
}

function DirectionField({
  value,
  onChange,
}: {
  value: Direction;
  onChange: (value: Direction) => void;
}) {
  return (
    <div className="field">
      <span className="field-label" aria-hidden="true">
        Direction
      </span>
      <Select
        value={value}
        onChange={(v) => onChange(v as Direction)}
        options={DIRECTION_OPTIONS}
        ariaLabel="Direction"
      />
      <p className="field-help" aria-live="polite">
        {DIRECTIONS[value].help}
      </p>
    </div>
  );
}

function FormError({ id, message }: { id?: string; message: string | null }) {
  return message ? (
    <p id={id} className="form-error" role="alert" title={message}>
      {message}
    </p>
  ) : null;
}

/** Not `disabled` while busy: that would drop the focus, and an error can still come. */
function AddButtons({ busy, onCancel }: { busy: boolean; onCancel: () => void }) {
  return (
    <>
      <button type="button" className="btn" onClick={onCancel} disabled={busy}>
        Cancel
      </button>
      <button type="submit" className="btn btn--primary" aria-disabled={busy || undefined}>
        <BusyLabel busy={busy} idle="Add folder" working="Adding…" />
      </button>
    </>
  );
}
