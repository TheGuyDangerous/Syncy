import { EmptyState } from "../../components/empty/EmptyState";

export function NoFolders({ leaving, onOpenFolders }: { leaving: boolean; onOpenFolders: () => void }) {
  return (
    <EmptyState
      story="versions"
      leaving={leaving}
      title="No folders yet"
      hint="Syncy keeps the earlier copy when a synced change overwrites a file. Add a folder first."
      action={
        <button type="button" className="btn btn--primary" onClick={onOpenFolders}>
          Go to Folders
        </button>
      }
    />
  );
}
