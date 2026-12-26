import { useId } from "react";
import type { DiscoverySettings } from "../../lib/api";
import { Badge } from "../../components/Badge";
import { LoadError, Notice } from "../../components/Notice";
import { Group, SettingRow } from "../../components/SettingRow";
import { Switch } from "../../components/Switch";
import type { useSetting } from "./useSetting";

export function NetworkSection({
  setting,
}: {
  setting: ReturnType<typeof useSetting<DiscoverySettings>>;
}) {
  const { value, change, saveError, loaded } = setting;
  const id = useId();
  const control = (key: keyof DiscoverySettings, label: string, unknown: boolean) => (
    <Switch
      label={label}
      describedBy={id + key}
      checked={value?.[key] ?? unknown}
      disabled={!value}
      onChange={(on) => value && change({ ...value, [key]: on })}
    />
  );
  return (
    <>
      <Group>
        <SettingRow
          title="Local network"
          hint="Find devices on the same Wi-Fi automatically."
          hintId={`${id}local`}
          control={control("local", "Local network discovery", true)}
        />
        <SettingRow
          title="Internet"
          badge={<Badge>Alpha</Badge>}
          hint="Reach friends on other networks. Works when your router supports UPnP or you've forwarded the port. It doesn't work yet when both sides are behind carrier NAT."
          hintId={`${id}internet`}
          control={control("internet", "Internet discovery", false)}
        />
      </Group>
      {saveError ? (
        <Notice title="Couldn't save network settings" message={saveError} />
      ) : (
        <LoadError what="network settings" from={loaded} />
      )}
    </>
  );
}
