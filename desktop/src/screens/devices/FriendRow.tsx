import { Badge } from "../../components/Badge";
import { DeviceId, isInvited, Presence } from "../../components/Device";
import { Icon } from "../../components/Icon";
import { Row, RowConfirm } from "../../components/List";
import type { Device } from "../../lib/api";
import { deviceName } from "../../lib/format";

export function FriendRow({
  device,
  asked,
  removing,
  onAsk,
  onRemove,
}: {
  device: Device;
  asked: boolean;
  removing: boolean;
  onAsk: (id: string | null) => void;
  onRemove: () => void;
}) {
  const name = deviceName(device);
  const invited = isInvited(device);
  const badge = invited ? "Invited" : !device.trusted ? "Not trusted" : null;
  return (
    <Row
      icon="devices"
      title={name}
      badges={badge ? <Badge>{badge}</Badge> : null}
      detail={<DeviceId id={device.id} name={device.name} />}
      meta={<Presence device={device} />}
      actions={
        <button
          type="button"
          className="icon-btn"
          aria-label={invited ? `Cancel request to ${name}` : `Unfriend ${name}`}
          title={invited ? "Cancel request" : "Unfriend"}
          aria-expanded={asked}
          onClick={() => {
            if (!removing) onAsk(asked ? null : device.id);
          }}
        >
          <Icon name="trash" />
        </button>
      }
      below={
        asked ? (
          <RowConfirm
            question={invited ? "Cancel this request?" : "Unfriend? Syncing with them stops."}
            confirmLabel={invited ? "Remove" : "Unfriend"}
            busyLabel="Removing…"
            busy={removing}
            onConfirm={onRemove}
            onCancel={() => onAsk(null)}
          />
        ) : null
      }
    />
  );
}
