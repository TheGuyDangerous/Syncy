import { EmptyRow } from "../../components/empty/EmptyRow";
import { List } from "../../components/List";
import { Loading } from "../../components/Loading";
import { LoadError } from "../../components/Notice";
import { PathText } from "../../components/PathText";
import { Section } from "../../components/Section";
import { api } from "../../lib/api";
import { useApi } from "../../lib/useApi";
import { RestoreNotices } from "./RestoreNotices";
import { useRestore } from "./useRestore";
import { VersionRow } from "./VersionRow";
import { versionCount } from "./words";

export function FileVersions({ folderId, path }: { folderId: string; path: string }) {
  const versions = useApi(() => api.versions(folderId, path));
  const restoring = useRestore(folderId, path, versions.reload);
  const { data } = versions;
  return (
    <>
      <LoadError what="the versions" from={versions} />
      <RestoreNotices restoring={restoring} />
      {versions.loading && !data ? <Loading /> : null}
      {data?.length === 0 ? (
        <EmptyRow icon="versions" title="No earlier versions" hint="They were removed in the meantime." />
      ) : null}
      {data && data.length > 0 ? (
        <div className="versions-found">
          <Section
            title={versionCount(data.length)}
            action={
              <span className="versions-file">
                <PathText path={path} />
              </span>
            }
          >
            <List label="Earlier versions">
              {data.map((v) => (
                <VersionRow key={v.stamp} version={v} restoring={restoring} />
              ))}
            </List>
          </Section>
          <p className="versions-place">
            Copies are kept in the folder, in <span className="mono">.syncy-versions</span>.
          </p>
        </div>
      ) : null}
    </>
  );
}
