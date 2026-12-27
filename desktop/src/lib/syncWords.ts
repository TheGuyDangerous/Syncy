import { formatBytes, formatSyncTime } from "./format";
import { syncReason } from "./syncReason";
import type { Failure, SyncSummary } from "./syncSummary";

export interface SyncWords {
  title: string;
  detail: string;
}

const count = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

export function listNames(list: string[]): string {
  const last = list[list.length - 1] ?? "";
  return list.length < 2 ? last : `${list.slice(0, -1).join(", ")} and ${last}`;
}

export function failureText({ folders, error }: Failure): string {
  return `${listNames(folders)}: ${syncReason(error)}`;
}

function progress({ filesLeft, bytesLeft, bytesPerSecond }: SyncSummary): string {
  if (filesLeft === 0) return "Almost done.";
  const size = bytesLeft > 0 ? `, ${formatBytes(bytesLeft)}` : "";
  const speed = bytesLeft > 0 && bytesPerSecond > 0 ? ` at ${formatBytes(bytesPerSecond)}/s` : "";
  return `${count(filesLeft, "file", "files")} left${size}${speed}.`;
}

function unfinishedText({ unfinished, unfinishedName, waiting }: SyncSummary): string {
  const files = unfinished > 1 ? `${unfinishedName} and ${unfinished - 1} more` : unfinishedName;
  const rest = waiting === 0 ? " Everything else is up to date." : "";
  return `Still being written: ${files}.${rest}`;
}

export function syncWords(sync: SyncSummary): SyncWords | null {
  switch (sync.kind) {
    case "stopped":
      return { title: "Sync is stopped", detail: "Other devices can't connect to this one." };
    case "syncing":
      return { title: "Syncing…", detail: progress(sync) };
    case "failed": {
      const folders = new Set(sync.failures.flatMap((f) => f.folders)).size;
      return {
        title: `${count(folders, "folder", "folders")} didn't sync`,
        detail: "Syncy tries again by itself.",
      };
    }
    case "checking":
      return { title: "Checking your files", detail: "Syncy compares them with your other devices." };
    case "unfinished":
      return {
        title: `Waiting for ${count(sync.unfinished, "file", "files")}`,
        detail: unfinishedText(sync),
      };
    case "up_to_date":
      return {
        title: "Up to date",
        detail: sync.lastSuccess ? `Last sync ${formatSyncTime(sync.lastSuccess)}.` : "",
      };
    default:
      return null;
  }
}

export function waitingText(waiting: number): string {
  return waiting === 1
    ? "1 folder hasn't synced since Syncy started. It waits for another device."
    : `${waiting} folders haven't synced since Syncy started. They wait for another device.`;
}
