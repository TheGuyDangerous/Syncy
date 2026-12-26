import { List, Row } from "../../components/List";
import { PathText } from "../../components/PathText";
import { Section } from "../../components/Section";
import type { FileVersion } from "../../lib/api";
import { formatBytes, formatDateTime, timeAgo } from "../../lib/format";
import { countOf } from "./result";

export function Found({ path, list }: { path: string; list: FileVersion[] }) {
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
