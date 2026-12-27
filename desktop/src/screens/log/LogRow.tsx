import type { LogLine } from "../../lib/api";
import { formatDateTime, formatTime } from "../../lib/format";

export function LogRow({ line }: { line: LogLine }) {
  const { time, level, message, detail } = line;
  return (
    <li className="log-line">
      <time dateTime={time} title={formatDateTime(time)}>
        {formatTime(time, "medium")}
      </time>
      <div className="log-text">
        <p className="log-message">
          {level === "WARN" ? <span className="log-level">Warning</span> : null}
          {level === "ERROR" ? <span className="log-level log-level--error">Error</span> : null}
          {message}
        </p>
        {detail ? <p className="log-detail">{detail}</p> : null}
      </div>
    </li>
  );
}
