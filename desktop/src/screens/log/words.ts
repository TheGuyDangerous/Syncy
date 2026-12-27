import type { LogLine } from "../../lib/api";

export function logText(lines: LogLine[]): string {
  return lines
    .map(({ time, level, message, detail }) => [time, level, message, detail].filter(Boolean).join(" "))
    .reverse()
    .join("\n");
}
