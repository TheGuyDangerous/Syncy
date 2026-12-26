import { useState } from "react";
import { Segmented } from "../../components/Segmented";
import { Group, SettingRow } from "../../components/SettingRow";
import { getThemePref, setThemePref, type ThemePref } from "../../lib/theme";

const THEMES: readonly { value: ThemePref; label: string }[] = [
  { value: "system", label: "System" },
  { value: "dark", label: "Dark" },
  { value: "light", label: "Light" },
];

export function AppearanceSection() {
  const [theme, setTheme] = useState<ThemePref>(getThemePref);
  return (
    <Group>
      <SettingRow
        title="Theme"
        hint="Match the system, or pick one."
        control={
          <Segmented
            label="Theme"
            value={theme}
            options={THEMES}
            onChange={(pref) => {
              setThemePref(pref);
              setTheme(pref);
            }}
          />
        }
      />
    </Group>
  );
}
