import { EmptyRow } from "../../components/empty/EmptyRow";
import { EmptyState } from "../../components/empty/EmptyState";
import { List } from "../../components/List";
import { Loading } from "../../components/Loading";
import { LoadError } from "../../components/Notice";
import { Section } from "../../components/Section";
import { api } from "../../lib/api";
import { useApi } from "../../lib/useApi";
import { FileRow } from "./FileRow";
import type { Choice } from "./useChoice";
import { fileCount, matching } from "./words";

const MOST_ROWS = 200;

export function FileList({ choice }: { choice: Choice }) {
  const files = useApi(() => api.versionedFiles(choice.folderId));
  const found = matching(files.data ?? [], choice.query);
  const cut = found.length > MOST_ROWS;
  return (
    <>
      <LoadError what="the files of this folder" from={files} />
      {files.loading && !files.data ? <Loading /> : null}
      {files.data?.length === 0 && !files.error ? (
        <EmptyState
          story="versions"
          still={choice.touched}
          title="No earlier versions"
          hint="When a synced change overwrites a file in this folder, the copy before it is kept here."
        />
      ) : null}
      {files.data && files.data.length > 0 && found.length === 0 ? (
        <EmptyRow icon="versions" title="No file found" hint="Try a part of its name or of its path." />
      ) : null}
      {found.length > 0 ? (
        <Section
          title={fileCount(found.length)}
          note={cut ? `The first ${MOST_ROWS} are shown. Search to find the others.` : undefined}
        >
          <List label="Files with earlier versions">
            {found.slice(0, MOST_ROWS).map((f) => (
              <FileRow key={f.path} file={f} onOpen={() => choice.openFile(f.path)} />
            ))}
          </List>
        </Section>
      ) : null}
      <p className="sr-only" role="status">
        {files.data && choice.query ? `${fileCount(found.length)} found` : null}
      </p>
    </>
  );
}
