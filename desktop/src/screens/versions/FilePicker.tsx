import { useId } from "react";
import { Select } from "../../components/Select";
import type { Folder } from "../../lib/api";
import type { ApiResult } from "../../lib/useApi";
import type { Choice } from "./useChoice";

export function FilePicker({ choice, folders }: { choice: Choice; folders: ApiResult<Folder[]> }) {
  const searchId = useId();
  return (
    <div className="versions-picker">
      <div className="field">
        <span className="field-label">Folder</span>
        <Select
          value={choice.folderId}
          onChange={choice.chooseFolder}
          options={(folders.data ?? []).map((f) => ({ value: f.id, label: f.label || f.id }))}
          ariaLabel="Folder"
          placeholder={folders.loading && !folders.data ? "Loading folders…" : "Choose a folder"}
        />
      </div>
      <div className="field">
        <label className="field-label" htmlFor={searchId}>
          Search files
        </label>
        <input
          id={searchId}
          className="input"
          value={choice.query}
          onChange={(e) => choice.setQuery(e.target.value)}
          disabled={!choice.folderId}
          spellCheck={false}
          autoCapitalize="off"
          autoCorrect="off"
        />
      </div>
    </div>
  );
}
