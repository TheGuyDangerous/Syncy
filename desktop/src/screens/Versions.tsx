import { EmptyState } from "../components/empty/EmptyState";
import { useLeaving } from "../components/empty/useLeaving";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { api } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { useApi } from "../lib/useApi";
import { countOf, fileName } from "./versions/result";
import { useVersions } from "./versions/useVersions";
import { VersionForm } from "./versions/VersionForm";
import { VersionResult } from "./versions/VersionResult";

export default function Versions({ onNavigate }: NavigateProps) {
  const folders = useApi(api.folders, "folders");
  const search = useVersions();
  const { result, busy } = search;
  const { empty, leaving } = useLeaving(folders.data?.length === 0);

  if (empty) {
    return (
      <Screen title="Versions">
        <LoadError what="your folders" from={folders} />
        <EmptyState
          story="versions"
          leaving={leaving}
          title="No folders yet"
          hint="Syncy keeps the earlier copy when a synced change overwrites a file. Add a folder first."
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
    <Screen
      title="Versions"
      lead="Earlier copies of files, kept when a synced change overwrites them."
    >
      <LoadError what="your folders" from={folders} />
      <VersionForm search={search} folders={folders} />
      <VersionResult result={result} pageError={folders.error} asked={search.asked} />
      <p className="sr-only" role="status">
        {result && "list" in result && !busy
          ? `${countOf(result.list)} of ${fileName(result.path)}`
          : null}
      </p>
    </Screen>
  );
}
