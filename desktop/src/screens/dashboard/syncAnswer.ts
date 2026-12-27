import type { Problem } from "../../components/Notice";
import type { Device, SyncResult } from "../../lib/api";
import { deviceName } from "../../lib/format";
import type { SyncSummary } from "../../lib/syncSummary";
import { listNames, syncWords } from "../../lib/syncWords";

interface SyncAnswer {
  done?: string;
  problem?: Problem;
}

const LATER = "This takes a while. Syncy goes on by itself.";

function outcome(sync: SyncSummary): string | undefined {
  if (sync.kind === "failed" || sync.kind === "stopped") return undefined;
  if (sync.kind === "syncing" || sync.kind === "checking") return LATER;
  return syncWords(sync)?.title ?? "Your other devices look for changes now";
}

export function syncAnswer(
  { finished, unreachable }: SyncResult,
  sync: SyncSummary,
  devices: Device[],
): SyncAnswer {
  if (!finished) return { done: LATER };
  const away = unreachable.map((id) => deviceName(devices.find((d) => d.id === id) ?? { id }));
  if (away.length === 0) return { done: outcome(sync) };
  const problem = {
    title: `Couldn't reach ${listNames(away)}`,
    message: `Is Syncy open there? ${away.length === 1 ? "It syncs" : "They sync"} as soon as this device can reach ${away.length === 1 ? "it" : "them"}.`,
  };
  const all = devices.filter((d) => d.trusted).length;
  return { problem, done: unreachable.length < all ? outcome(sync) : undefined };
}
