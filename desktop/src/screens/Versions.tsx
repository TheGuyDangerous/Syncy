import { EmptyState } from "../components/empty/EmptyState";
import { useLeaving } from "../components/empty/useLeaving";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { api } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { useApi } from "../lib/useApi";
import { FileList } from "./versions/FileList";
import { FilePicker } from "./versions/FilePicker";
import { FileVersions } from "./versions/FileVersions";
import { NoFolders } from "./versions/NoFolders";
import { useChoice } from "./versions/useChoice";

export default function Versions({ onNavigate }: NavigateProps) {
  const folders = useApi(api.folders, "folders");
  const choice = useChoice(folders.data);
  const { folderId, path } = choice;
  const { empty, leaving } = useLeaving(folders.data?.length === 0);

  if (path !== null) {
    return (
      <Screen
        title="Versions"
        actions={
          <button type="button" className="btn" onClick={choice.back}>
            Back to files
          </button>
        }
      >
        <FileVersions folderId={folderId} path={path} />
      </Screen>
    );
  }
  return (
    <Screen
      title="Versions"
      lead={empty ? undefined : "Earlier copies of files, kept when a synced change overwrites them."}
    >
      <LoadError what="your folders" from={folders} />
      {empty ? (
        <NoFolders leaving={leaving} onOpenFolders={() => onNavigate?.("folders")} />
      ) : (
        <FilePicker choice={choice} folders={folders} />
      )}
      {!empty && folderId ? <FileList key={folderId} choice={choice} /> : null}
      {!empty && !folderId && !folders.error ? (
        <EmptyState
          story="versions"
          title="Find an earlier version"
          hint="Choose a folder. Its files that have earlier versions are listed here."
        />
      ) : null}
    </Screen>
  );
}
