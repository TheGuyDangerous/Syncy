import { expect, it } from "vitest";
import { portReason, syncReason } from "./syncReason";

it.each([
  [
    "cannot read the folder: lstat /Volumes/Photos: no such file or directory",
    "The folder isn't there. Was it moved, or is its drive away?",
  ],
  [
    "cannot read the folder: CreateFile D:\\Photos: The system cannot find the path specified.",
    "The folder isn't there. Was it moved, or is its drive away?",
  ],
  [
    "cannot read the folder: open /a/b: permission denied",
    "Syncy isn't allowed to read everything in this folder.",
  ],
  [
    "cannot read the folder: /Volumes/Photos is not the folder that was added, it is empty or was replaced",
    "This is not the folder you added, or it was emptied. If its drive is away, connect it and Syncy goes on by itself.",
  ],
  ["lost the connection to the device: timeout: no recent network activity", "The connection was lost."],
  ["write /a/.part: no space left on device", "The disk is full."],
  [
    "files left out: 1, such as a/b.txt: permission denied",
    "a/b.txt was left out. Syncy isn't allowed to open or change it.",
  ],
  [
    "files left out: 12, such as b.txt: the content that arrived does not match the file list",
    "12 files were left out, such as b.txt. The content that arrived does not match the file list.",
  ],
  [
    "files left out: 1, such as a/note: one.txt: permission denied",
    "a/note: one.txt was left out. Syncy isn't allowed to open or change it.",
  ],
  [
    "files left out: 1, such as ../b.txt: fsafe: path escapes its root",
    "../b.txt was left out. Path escapes its root.",
  ],
  ["the other device did not send it", "The other device did not send it."],
  ["session: got ack instead of index", "Got ack instead of index."],
])("%s", (error, reason) => {
  expect(syncReason(error)).toBe(reason);
});

it("says what to do about a port that is not open", () => {
  expect(portReason("listen udp :22067: bind: address already in use")).toBe(
    "Another program uses it. Close that program, then restart Syncy.",
  );
  expect(portReason("no route")).toBe("No route. Restart Syncy to try again.");
});
