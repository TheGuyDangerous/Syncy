import { Row } from "../../components/List";
import type { HistoryEntry } from "../../lib/api";
import { formatDateTime, formatTime } from "../../lib/format";
import { wordsOf } from "./words";

export function HistoryRow({ entry }: { entry: HistoryEntry }) {
  const { icon, title, detail, hint } = wordsOf(entry);
  return (
    <Row
      icon={icon}
      title={title}
      detail={
        <span className={entry.kind === "error" ? "history-reason" : undefined} title={hint}>
          {detail}
        </span>
      }
      meta={<time dateTime={entry.time} title={formatDateTime(entry.time)}>{formatTime(entry.time)}</time>}
    />
  );
}
