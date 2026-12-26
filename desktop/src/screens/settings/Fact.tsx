import type { ReactNode } from "react";
import { Group } from "../../components/SettingRow";

export function Fact({ children }: { children: ReactNode }) {
  return (
    <Group>
      <p className="settings-fact">{children}</p>
    </Group>
  );
}
