import type { Navigate } from "../../lib/navigation";
import type { Snapshot } from "./snapshot";

export interface Headline {
  title: string;
  lead: string;
  urgent?: boolean;
  action?: { label: string; go: Parameters<Navigate> };
}

export const wantToConnect = (n: number) =>
  n === 1 ? "1 device wants to connect" : `${n} devices want to connect`;

export function headline({ conflicts, requests, folders, devices }: Snapshot): Headline {
  if (conflicts.length > 0) {
    const one = conflicts.length === 1;
    return {
      urgent: true,
      title: one ? "1 file needs a decision" : `${conflicts.length} files need a decision`,
      lead: `${one ? "It was" : "They were"} changed in two places at once. Syncy kept both copies.`,
      action: { label: "Review conflicts", go: ["conflicts"] },
    };
  }
  if (requests.length > 0) {
    return {
      urgent: true,
      title: wantToConnect(requests.length),
      lead: `${requests.length === 1 ? "It" : "They"} used your invite code. Accept only people you know.`,
      action: { label: "See requests", go: ["devices"] },
    };
  }
  if (folders.length === 0) {
    return {
      title: "Add your first folder",
      lead: "Syncy keeps it in step with the devices you connect.",
      action: { label: "Add folder", go: ["folders", "add"] },
    };
  }
  if (devices.length === 0) {
    return {
      title: "Connect your first device",
      lead: "Share your invite code, or add a friend's code.",
      action: { label: "Add a friend", go: ["devices", "add"] },
    };
  }
  return {
    title: "Nothing needs your attention",
    lead: "No conflicts, and no one is waiting for an answer.",
  };
}
