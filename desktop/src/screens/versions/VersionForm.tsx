import { useId } from "react";
import { BusyLabel } from "../../components/BusyLabel";
import { Select } from "../../components/Select";
import type { Folder } from "../../lib/api";
import type { ApiResult } from "../../lib/useApi";
import type { VersionSearch } from "./useVersions";

export function VersionForm({
  search,
  folders,
}: {
  search: VersionSearch;
  folders: ApiResult<Folder[]>;
}) {
  const { busy, ready } = search;
  const helpId = useId();
  return (
    <form className="versions-form" onSubmit={search.submit}>
      <div className="field">
        <span className="field-label">Folder</span>
        <Select
          value={search.folderId}
          onChange={search.chooseFolder}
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
          value={search.path}
          onChange={(e) => search.setPath(e.target.value)}
          aria-describedby={helpId}
          spellCheck={false}
          autoCapitalize="off"
          autoCorrect="off"
        />
        <p className="field-help" id={helpId}>
          Inside the folder, like <span className="mono">docs/report.txt</span>.
        </p>
      </div>
      <button
        type="submit"
        className="btn btn--primary"
        disabled={!ready}
        aria-disabled={busy || undefined}
      >
        <BusyLabel busy={busy} idle="Show versions" working="Looking…" />
      </button>
    </form>
  );
}
