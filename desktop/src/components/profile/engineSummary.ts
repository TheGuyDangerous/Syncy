import type { EngineState } from "../../lib/engine";

export type Mark = "ok" | "attention" | "waiting" | "off";

export interface EngineSummary {
  mark: Mark;
  line: string;
  detail: string;
}

const count = (n: number, one: string, many: string) => (n === 1 ? `1 ${one}` : `${n} ${many}`);

export function engineSummary(
  engine: EngineState,
  conflicts: number,
  requests: number,
  known: boolean,
): EngineSummary {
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
  if (requests > 0) {
    return {
      mark: "ok",
      line: count(requests, "request", "requests"),
      detail: `${count(requests, "device wants", "devices want")} to connect.`,
    };
  }
  return {
    mark: "ok",
    line: "Running",
    detail: known
      ? "No conflicts, and no one is waiting for an answer."
      : "The sync engine answers.",
  };
}
