import { BusyLabel } from "../../components/BusyLabel";
import { Row } from "../../components/List";
import type { FileVersion } from "../../lib/api";
import { formatBytes, formatDateTime, timeAgo } from "../../lib/format";
import type { Restore } from "./useRestore";

export function VersionRow({ version, restoring }: { version: FileVersion; restoring: Restore }) {
  const { running, restore } = restoring;
  const when = formatDateTime(version.mod_time);
  return (
    <Row
      icon="versions"
      title={when}
      detail={<span title={version.path}>{formatBytes(version.size)}</span>}
      meta={<span title={version.path}>{timeAgo(version.mod_time)}</span>}
      actions={
        <button
          type="button"
          className="btn btn--sm"
          aria-label={`Restore the version from ${when}`}
          aria-disabled={running !== null || undefined}
          onClick={() => void restore(version.stamp, `Restored the version from ${when}`)}
        >
          <BusyLabel busy={running === version.stamp} idle="Restore" working="Restoring…" />
        </button>
      }
    />
  );
}
