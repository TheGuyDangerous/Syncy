import { useId } from "react";
import { disable, enable, isEnabled } from "@tauri-apps/plugin-autostart";
import { Notice } from "../../components/Notice";
import { Group, SettingRow } from "../../components/SettingRow";
import { Switch } from "../../components/Switch";
import type { useSetting } from "./useSetting";

export const loadAutostart = () => isEnabled().catch(() => false);
export const saveAutostart = (on: boolean) => (on ? enable() : disable()).then(() => on);

export function GeneralSection({
  autostart,
}: {
  autostart: ReturnType<typeof useSetting<boolean>>;
}) {
  const hintId = useId();
  return (
    <>
      <Group>
        <SettingRow
          title="Start Syncy at login"
          hint="Opens Syncy when you sign in, so your folders keep syncing."
          hintId={hintId}
          control={
            <Switch
              label="Start Syncy at login"
              describedBy={hintId}
              checked={autostart.value ?? false}
              disabled={autostart.value === null}
              onChange={autostart.change}
            />
          }
        />
      </Group>
      {autostart.saveError ? (
        <Notice title="Couldn't change this setting" message={autostart.saveError} />
      ) : null}
    </>
  );
}
