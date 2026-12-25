import { useId, useState, type FormEvent } from "react";
import { api, errorMessage, type FileVersion } from "../lib/api";
import { formatBytes, formatDateTime, splitPath, timeAgo } from "../lib/format";
import type { NavigateProps } from "../lib/navigation";
import { useApi } from "../lib/useApi";
import { BusyLabel } from "../components/BusyLabel";
import { EmptyState } from "../components/EmptyState";
import { List, Row } from "../components/List";
import { LoadError, Notice } from "../components/Notice";
import { PathText } from "../components/PathText";
import { Screen } from "../components/Screen";
import { Section } from "../components/Section";
import { Select } from "../components/Select";

type Result = { path: string; list: FileVersion[] } | { error: string };

const fileName = (path: string) => splitPath(path).tail.replace(/^[\\/]/, "");

function countOf(list: FileVersion[]): string {
  if (list.length === 0) return "No earlier versions";
  return list.length === 1 ? "1 earlier version" : `${list.length} earlier versions`;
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
            Nothing is kept for <bdi>{fileName(path)}</bdi> yet.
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

export default function Versions({ onNavigate }: NavigateProps) {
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
    // An error goes now, so that the same one again is announced again.
    setResult((r) => (r && "error" in r ? null : r));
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

  const about = "Earlier copies of files, kept when a synced change overwrites them.";
  if (folders.data?.length === 0) {
    return (
      <Screen title="Versions" lead={about}>
        <LoadError what="your folders" from={folders} />
        <EmptyState
          icon="versions"
          title="No folders yet"
          hint="Add a folder, and earlier copies of its files show up here."
          action={
            <button
              type="button"
              className="btn btn--primary"
              onClick={() => onNavigate?.("folders")}
            >
              Go to Folders
            </button>
          }
        />
      </Screen>
    );
  }

  return (
    <Screen title="Versions" lead={`${about} Pick a folder and file.`}>
      <LoadError what="your folders" from={folders} />

      <form className="versions-form" onSubmit={submit}>
        <div className="field">
          <span className="field-label">Folder</span>
          <Select
            value={folderId}
            onChange={chooseFolder}
            options={(folders.data ?? []).map((f) => ({ value: f.id, label: f.label || f.id }))}
            ariaLabel="Folder"
            placeholder={folders.loading && !folders.data ? "Loading folders…" : "Choose a folder"}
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
            Inside the folder, like <span className="mono">docs/report.txt</span>.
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
        {result && "list" in result && !busy
          ? `${countOf(result.list)} of ${fileName(result.path)}`
          : null}
      </p>
    </Screen>
  );
}
