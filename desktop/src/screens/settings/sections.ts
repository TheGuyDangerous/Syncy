export const SECTIONS = [
  { id: "profile", label: "Profile" },
  { id: "general", label: "General" },
  { id: "appearance", label: "Appearance" },
  { id: "sync", label: "Sync" },
  { id: "network", label: "Network" },
  { id: "security", label: "Security" },
  { id: "integrations", label: "Integrations" },
  { id: "about", label: "About" },
] as const;

export type SectionId = (typeof SECTIONS)[number]["id"];
