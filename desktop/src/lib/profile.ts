import { useSyncExternalStore } from "react";
import type { IconName } from "../components/Icon";

const KEY = "syncy.profile";

export const NAME_MAX = 60;

export const AVATAR_ICONS = [
  { value: "person", label: "Person" },
  { value: "smile", label: "Smile" },
  { value: "ghost", label: "Ghost" },
  { value: "paw", label: "Paw" },
  { value: "coffee", label: "Coffee" },
  { value: "music", label: "Music" },
  { value: "headphones", label: "Headphones" },
  { value: "camera", label: "Camera" },
  { value: "game", label: "Game" },
  { value: "book", label: "Book" },
  { value: "plane", label: "Plane" },
  { value: "ship", label: "Ship" },
  { value: "tree", label: "Tree" },
  { value: "flash", label: "Lightning" },
  { value: "sun", label: "Sun" },
  { value: "moon", label: "Moon" },
] as const satisfies readonly { value: IconName; label: string }[];

export const AVATAR_TONES = [
  { value: "slate", label: "Slate" },
  { value: "blue", label: "Blue" },
  { value: "teal", label: "Teal" },
  { value: "sand", label: "Sand" },
  { value: "rose", label: "Rose" },
  { value: "plum", label: "Plum" },
] as const;

export type AvatarIcon = (typeof AVATAR_ICONS)[number]["value"];
export type AvatarTone = (typeof AVATAR_TONES)[number]["value"];

export interface Profile {
  name: string;
  icon: AvatarIcon;
  tone: AvatarTone;
}

function known<T extends string>(options: readonly { value: T }[], value: unknown): T {
  return (options.find((o) => o.value === value) ?? options[0]).value;
}

function read(): Profile {
  let saved: Partial<Record<keyof Profile, unknown>> = {};
  try {
    saved = JSON.parse(localStorage.getItem(KEY) ?? "{}") ?? {};
  } catch {}
  return {
    name: typeof saved.name === "string" ? saved.name.slice(0, NAME_MAX) : "",
    icon: known(AVATAR_ICONS, saved.icon),
    tone: known(AVATAR_TONES, saved.tone),
  };
}

let profile = read();
const listeners = new Set<() => void>();

function publish(next: Profile) {
  profile = next;
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => void listeners.delete(listener);
}

export function editProfile(change: Partial<Profile>): void {
  const next = { ...profile, ...change };
  try {
    localStorage.setItem(KEY, JSON.stringify(next));
  } catch {}
  publish(next);
}

export function reloadProfile(): void {
  publish(read());
}

export function useProfile(): Profile {
  return useSyncExternalStore(subscribe, () => profile);
}
