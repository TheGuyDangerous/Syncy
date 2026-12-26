import { useRef, useState } from "react";
import { CopyButton } from "../../components/CopyButton";
import { LoadError, Notice } from "../../components/Notice";
import { Group } from "../../components/SettingRow";
import { api } from "../../lib/api";
import { useApi } from "../../lib/useApi";

export function DeviceIdGroup() {
  const status = useApi(api.status, "status");
  const [failed, setFailed] = useState(false);
  const text = useRef<HTMLParagraphElement>(null);
  const id = status.data?.device_id;
  return (
    <>
      <Group>
        <div className="device-id">
          <div className="setting-text">
            <h3 className="setting-name">Device ID</h3>
            <p className="setting-hint">
              Friends use it to make sure that they connect to this device.
            </p>
          </div>
          {id ? (
            <>
              <CopyButton
                text={id}
                source={text}
                what="device ID"
                onDone={(copied) => setFailed(!copied)}
              />
              <p className="mono device-id-code" ref={text}>
                {id}
              </p>
            </>
          ) : null}
        </div>
      </Group>
      {failed ? (
        <Notice
          title="Couldn't copy the device ID"
          message="The ID is selected now, so you can copy it with the keyboard."
        />
      ) : null}
      {id ? null : <LoadError what="the device ID" from={status} />}
    </>
  );
}
