import { describe, expect, it } from "vitest";
import { deviceName, formatSyncTime, parseConflict, splitPath, timeAgo } from "./format";

describe("splitPath", () => {
  it.each([
    ["/Users/mira/Documents", "/Users/mira", "/Documents"],
    ["C:\\Users\\mira\\Documents", "C:\\Users\\mira", "\\Documents"],
    ["/Users/mira/Documents/", "/Users/mira", "/Documents/"],
    ["/Documents", "", "/Documents"],
    ["notes.txt", "", "notes.txt"],
    ["/", "", "/"],
    ["", "", ""],
  ])("%s", (path, head, tail) => {
    expect(splitPath(path)).toEqual({ head, tail });
  });
});

describe("parseConflict", () => {
  it("reads file, time and device, and puts the ending back", () => {
    expect(parseConflict("budget/2026.sync-conflict-20260318-081204-QF7K2MN.xlsx")).toEqual({
      file: "budget/2026.xlsx",
      when: "2026-03-18T08:12:04Z",
      device: "QF7K2MN",
    });
  });

  it("works for a file without an ending", () => {
    expect(parseConflict("README.sync-conflict-20260713-123045-XYZ")?.file).toBe("README");
  });

  it("gives null for any other name or an impossible time", () => {
    expect(parseConflict("budget/2026.xlsx")).toBeNull();
    expect(parseConflict("a.sync-conflict-20261399-081204-QF7K2MN.txt")).toBeNull();
  });
});

describe("timeAgo", () => {
  const HOUR = 3_600_000;
  it.each([
    [0, "just now"],
    [50_000, "just now"],
    [61_000, "1m ago"],
    [3 * HOUR, "3h ago"],
    [29 * 24 * HOUR, "29d ago"],
    [61 * 24 * HOUR, "2mo ago"],
    [364 * 24 * HOUR, "12mo ago"],
    [800 * 24 * HOUR, "2y ago"],
  ])("%d ms", (ms, text) => {
    expect(timeAgo(new Date(Date.now() - ms).toISOString())).toBe(text);
  });
});

it("calls a device without a name by its short id", () => {
  expect(deviceName({ id: "ATTICATTIC", name: "Attic NAS" })).toBe("Attic NAS");
  expect(deviceName({ id: "ATTICATTIC", name: "" })).toBe("ATTICAT");
});

it("gives the time of a sync, and the date only for another day", () => {
  const now = new Date();
  expect(formatSyncTime(now.toISOString())).toMatch(/^today at /);
  expect(formatSyncTime("2020-05-04T10:00:00Z")).toMatch(/^on .*2020/);
});
