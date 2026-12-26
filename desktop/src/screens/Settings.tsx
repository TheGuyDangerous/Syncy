import { useId, type ReactNode } from "react";
import { Screen } from "../components/Screen";
import { api } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { AboutSection } from "./settings/AboutSection";
import { AppearanceSection } from "./settings/AppearanceSection";
import { AssistantSection } from "./settings/AssistantSection";
import { Fact } from "./settings/Fact";
import { GeneralSection, loadAutostart, saveAutostart } from "./settings/GeneralSection";
import { NetworkSection } from "./settings/NetworkSection";
import { ProfileSection } from "./settings/ProfileSection";
import { SECTIONS, type SectionId } from "./settings/sections";
import { useAssistant } from "./settings/useAssistant";
import { useSetting } from "./settings/useSetting";

export default function Settings({ onNavigate, section }: NavigateProps & { section?: string }) {
  const open = SECTIONS.find((s) => s.id === section) ?? SECTIONS[0];
  const autostart = useSetting(loadAutostart, saveAutostart, "autostart");
  const network = useSetting(api.discovery, api.saveDiscovery, "discovery");
  const assistant = useAssistant();
  const id = useId();

  const content: Record<SectionId, () => ReactNode> = {
    profile: () => <ProfileSection />,
    general: () => <GeneralSection autostart={autostart} />,
    appearance: () => <AppearanceSection />,
    sync: () => <Fact>New folders send and receive, and rescan automatically.</Fact>,
    network: () => <NetworkSection setting={network} />,
    security: () => <Fact>Only devices you've accepted can connect.</Fact>,
    integrations: () => <AssistantSection assistant={assistant} />,
    about: () => <AboutSection />,
  };

  return (
    <Screen title="Settings">
      <div className="settings">
        <nav className="settings-nav" aria-label="Settings sections">
          {SECTIONS.map((s) => (
            <button
              key={s.id}
              type="button"
              className="settings-nav-item"
              aria-current={open === s ? "true" : undefined}
              onClick={() => onNavigate?.("settings", s.id)}
            >
              {s.label}
            </button>
          ))}
        </nav>
        <section className="settings-body" aria-labelledby={`${id}title`}>
          <h2 className="settings-title" id={`${id}title`}>
            {open.label}
          </h2>
          <div className="settings-content" key={open.id}>
            {content[open.id]()}
          </div>
        </section>
      </div>
    </Screen>
  );
}
