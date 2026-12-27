import type { IconName } from "../../components/Icon";
import type { HistoryEntry } from "../../lib/api";
import { deviceName, formatDateTime, parseConflict, splitPath } from "../../lib/format";
import { portReason, syncReason } from "../../lib/syncReason";

export interface HistoryWords {
  icon: IconName;
  title: string;
  detail: string;
  hint?: string;
}

function place({ folder, path = "" }: HistoryEntry): string {
  const { head } = splitPath(path);
  return head ? `${folder}/${head}` : `${folder}`;
}

const files = (n: number) => (n === 1 ? "1 file" : `${n} files`);

export function wordsOf(entry: HistoryEntry): HistoryWords {
  const { kind, folder = "", device_id = "", path = "", error = "" } = entry;
  const device = deviceName({ id: device_id, name: entry.device === device_id ? "" : entry.device });
  const title = splitPath(parseConflict(path)?.file ?? path).tail.replace(/^\//, "");
  switch (kind) {
    case "received":
      return { icon: "received", title, detail: `From ${device}, in ${place(entry)}`, hint: path };
    case "conflict":
      return {
        icon: "conflicts",
        title,
        detail: `Also changed on ${device}. Both versions are in ${place(entry)}`,
        hint: path,
      };
    case "restored":
      return { icon: "versions", title, detail: `Earlier version put back, in ${place(entry)}`, hint: path };
    case "error":
      return folder
        ? {
            icon: "alert",
            title: device_id ? `${folder} didn't sync with ${device}` : `${folder} can't be synced`,
            detail: syncReason(error),
            hint: error,
          }
        : {
            icon: "alert",
            title: "Syncy couldn't open its network port",
            detail: portReason(error),
            hint: error,
          };
    default:
      return {
        icon: "check",
        title: `${folder} synced`,
        detail: entry.files ? `${files(entry.files)} from ${device}` : `Works again with ${device}`,
      };
  }
}

export function historyText(entries: HistoryEntry[]): string {
  return entries
    .map((entry) => {
      const { title, detail } = wordsOf(entry);
      return [formatDateTime(entry.time), title, detail].join("\t");
    })
    .join("\n");
}
