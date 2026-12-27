import { failureText, syncWords, waitingText } from "../../lib/syncWords";
import type { SyncSummary } from "../../lib/syncSummary";
import type { Shell } from "../../shell/useShell";

export type Mark = "ok" | "attention" | "failed" | "sync" | "waiting" | "off";

export interface EngineSummary {
  mark: Mark;
  line: string;
  detail: string;
}

const MARKS: Partial<Record<SyncSummary["kind"], Mark>> = { up_to_date: "ok", unfinished: "waiting" };

const count = (n: number, one: string, many: string) => (n === 1 ? `1 ${one}` : `${n} ${many}`);

function syncSummary(sync: SyncSummary, mark: Mark): EngineSummary | null {
  const words = syncWords(sync);
  if (!words) return null;
  const [failure] = sync.failures;
  const detail = mark === "failed" && failure ? failureText(failure) : words.detail;
  return { mark, line: words.title, detail };
}

export function engineSummary({
  engine,
  conflicts,
  requests,
  known,
  sync,
}: Pick<Shell, "engine" | "conflicts" | "requests" | "known" | "sync">): EngineSummary {
  if (engine === "offline") {
    return { mark: "off", line: "Not running", detail: "The sync engine doesn't answer." };
  }
  if (engine === "connecting") {
    return { mark: "waiting", line: "Connecting…", detail: "Waiting for the sync engine." };
  }
  if (conflicts > 0) {
    return {
      mark: "attention",
      line: count(conflicts, "conflict", "conflicts"),
      detail: `${count(conflicts, "file needs", "files need")} a decision.`,
    };
  }
  const broken = sync.kind === "failed" || sync.kind === "stopped";
  const state = syncSummary(sync, broken ? "failed" : (MARKS[sync.kind] ?? "sync"));
  if (state && broken) return state;
  if (requests > 0) {
    return {
      mark: "ok",
      line: count(requests, "request", "requests"),
      detail: `${count(requests, "device wants", "devices want")} to connect.`,
    };
  }
  if (state) return state;
  if (sync.kind === "waiting") {
    return { mark: "ok", line: "Running", detail: waitingText(sync.waiting) };
  }
  return {
    mark: "ok",
    line: "Running",
    detail: known ? "No conflicts and no open requests." : "The sync engine answers.",
  };
}
