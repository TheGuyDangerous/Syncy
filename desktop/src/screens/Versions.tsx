import { useId, useState, type FormEvent } from "react";
import { api, errorMessage, type FileVersion } from "../lib/api";
import { formatBytes, formatDateTime, splitPath, timeAgo } from "../lib/format";
import type { NavigateProps } from "../lib/navigation";
import { useApi } from "../lib/useApi";
import { BusyLabel } from "../components/BusyLabel";
import { EmptyState } from "../components/EmptyState";
import { List, Row } from "../components/List";
import { Notice } from "../components/Notice";
import { PathText } from "../components/PathText";
import { Screen } from "../components/Screen";
import { Section } from "../components/Section";
import { Select } from "../components/Select";

type Result = { path: string; list: FileVersion[] } | { error: string };

function countOf(list: FileVersion[]): string {
  if (list.length === 0) return "No earlier versions";
  return list.length === 1 ? "1 earlier version" : `${list.length} earlier versions`;
}

function folderHint(folders: ReturnType<typeof useApi<unknown[]>>): string {
  if (folders.data) return folders.data.length > 0 ? "Choose a folder" : "No folders yet";
  return folders.loading ? "Loading folders…" : "Choose a folder";
}

function Found({ path, list }: { path: string; list: FileVersion[] }) {
  if (list.length === 0) {
    return (
      <EmptyState
        size="small"
        icon="versions"
        title={countOf(list)}
        hint={
          <span className="versions-none" title={path}>
            Nothing is kept for <bdi>{splitPath(path).tail.replace(/^[\\/]/, "")}</bdi> yet.
          </span>
        }
      />
    );
  }
  return (
    <div className="versions-found">
      <Section
        title={countOf(list)}
        action={
          <span className="versions-file">
            <PathText path={path} />
          </span>
        }
      >
        <List>
          {list.map((v) => (
            <Row
              key={`${v.stamp}:${v.path}`}
              icon="versions"
              title={formatDateTime(v.mod_time)}
              detail={<span title={v.path}>{formatBytes(v.size)}</span>}
              meta={<span title={v.path}>{timeAgo(v.mod_time)}</span>}
            />
          ))}
        </List>
      </Section>
      <p className="versions-place">
        Copies are kept in the folder, in <span className="mono">.syncy-versions</span>.
      </p>
    </div>
  );
}

export default function Versions(_props: NavigateProps) {
  const folders = useApi(api.folders, "folders");
  const [folderId, setFolderId] = useState("");
  const [path, setPath] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<Result | null>(null);
  const helpId = useId();

  const relPath = path.trim();

  function chooseFolder(id: string) {
    if (id === folderId) return;
    setFolderId(id);
    setResult(null); // It was about a file in the other folder.
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (!folderId || !relPath || busy) return;
    setBusy(true);
    try {
      const list = await api.versions(folderId, relPath);
      setResult({
        path: relPath,
        list: [...list].sort((a, b) => b.stamp.localeCompare(a.stamp)),
      });
    } catch (err) {
      setResult({ error: errorMessage(err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Screen
      title="Versions"
      lead="Earlier copies of files, kept when a synced change overwrites them. Pick a folder and file."
    >
      {folders.error ? (
        <Notice
          title="Couldn't load your folders"
          message={folders.error}
          onRetry={folders.reload}
        />
      ) : null}

      <form className="versions-form" onSubmit={submit}>
        <div className="field">
          <span className="field-label">Folder</span>
          <Select
            value={folderId}
            onChange={chooseFolder}
            options={(folders.data ?? []).map((f) => ({ value: f.id, label: f.label || f.id }))}
            ariaLabel="Folder"
            placeholder={folderHint(folders)}
          />
        </div>
        <div className="field">
          <label className="field-label" htmlFor={`${helpId}path`}>
            File path
          </label>
          <input
            id={`${helpId}path`}
            className="input"
            value={path}
            onChange={(e) => setPath(e.target.value)}
            aria-describedby={helpId}
            spellCheck={false}
            autoCapitalize="off"
            autoCorrect="off"
          />
          <p className="field-help" id={helpId}>
            Relative to the folder, for example <span className="mono">docs/report.txt</span>.
          </p>
        </div>
        {/* Not `disabled` while busy: that would drop the focus. */}
        <button
          type="submit"
          className="btn btn--primary"
          disabled={!folderId || !relPath}
          aria-disabled={busy || undefined}
        >
          <BusyLabel busy={busy} idle="Show versions" working="Looking…" />
        </button>
      </form>

      {result && "list" in result ? <Found {...result} /> : null}
      {/* With the engine gone, the notice at the top says it already. */}
      {result && "error" in result && result.error !== folders.error ? (
        <Notice title="Couldn't look up versions" message={result.error} />
      ) : null}
      <p className="sr-only" role="status">
        {result && "list" in result ? countOf(result.list) : null}
      </p>
    </Screen>
  );
}
