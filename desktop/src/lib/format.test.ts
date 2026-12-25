import { describe, expect, it } from "vitest";
import { parseConflict, splitPath } from "./format";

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
