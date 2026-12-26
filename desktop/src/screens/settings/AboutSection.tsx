import { invoke } from "@tauri-apps/api/core";
import { BrandMark } from "../../components/BrandMark";
import { Group, SettingRow } from "../../components/SettingRow";
import { useApi } from "../../lib/useApi";

const loadVersion = () =>
  invoke<string>("app_version").then(
    (version) => `v${version}`,
    () => "dev",
  );

export function AboutSection() {
  const version = useApi(loadVersion, "version").data;
  return (
    <Group>
      <div className="settings-about">
        <BrandMark size={44} />
        <div>
          <p className="settings-about-name">
            Syncy <span className="mono">{version}</span>
          </p>
          <p className="settings-about-line">Local-first, peer-to-peer folder sync.</p>
        </div>
      </div>
      <SettingRow title="Icons" value="Iconsax, MIT license" />
    </Group>
  );
}
