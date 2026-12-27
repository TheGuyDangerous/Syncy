import { Badge } from "../../components/Badge";
import { Row } from "../../components/List";
import { PathText } from "../../components/PathText";
import type { VersionedFile } from "../../lib/api";
import { splitPath } from "../../lib/format";
import { fileName, versionCount } from "./words";

export function FileRow({ file, onOpen }: { file: VersionedFile; onOpen: () => void }) {
  const name = fileName(file.path);
  const { head } = splitPath(file.path);
  return (
    <Row
      icon="versions"
      title={name}
      badges={file.missing ? <Badge>Not in the folder now</Badge> : null}
      detail={head ? <PathText path={head} title={file.path} /> : null}
      meta={versionCount(file.versions)}
      actions={
        <button
          type="button"
          className="btn btn--sm"
          aria-label={`Show versions of ${name}`}
          onClick={onOpen}
        >
          Show
        </button>
      }
    />
  );
}
