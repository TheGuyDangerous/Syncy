import { BusyLabel } from "../../components/BusyLabel";
import { DeviceId } from "../../components/Device";
import { Row } from "../../components/List";
import type { FriendRequest } from "../../lib/api";
import { deviceName, timeAgo } from "../../lib/format";

export type Answer = "accept" | "ignore";

export function RequestRow({
  request,
  busy,
  onAnswer,
}: {
  request: FriendRequest;
  busy?: Answer;
  onAnswer: (how: Answer) => void;
}) {
  const { from_id: id, name } = request;
  return (
    <Row
      icon="devices"
      title={deviceName({ id, name })}
      suffix="wants to connect"
      detail={
        <>
          <DeviceId id={id} name={name} />
          {` · ${timeAgo(request.created_at)}`}
        </>
      }
      actions={
        <>
          <button
            type="button"
            className="btn btn--ghost btn--sm"
            aria-disabled={busy ? true : undefined}
            onClick={() => onAnswer("ignore")}
          >
            Ignore
          </button>
          <button
            type="button"
            className="btn btn--sm"
            aria-disabled={busy ? true : undefined}
            onClick={() => onAnswer("accept")}
          >
            <BusyLabel busy={busy === "accept"} idle="Accept" working="Working…" />
          </button>
        </>
      }
    />
  );
}
