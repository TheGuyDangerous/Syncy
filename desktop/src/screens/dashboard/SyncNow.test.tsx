import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, expect, it, vi } from "vitest";
import { Notice, type Problem } from "../../components/Notice";
import { ToastProvider } from "../../components/Toast";
import { api, type Status } from "../../lib/api";
import { device, folder, status, sync } from "../../test/engineFeed";
import { SyncNow } from "./SyncNow";
import type { Snapshot } from "./snapshot";

afterEach(() => void vi.restoreAllMocks());

const NAS = device("NAS");
const start = (more: Partial<Snapshot> = {}, after: Status = status([sync({ state: "up_to_date" })])) => {
  const snapshot = { status: status(), folders: [folder("Photos")], devices: [NAS], conflicts: [], requests: [], ...more };
  vi.spyOn(api, "status").mockResolvedValue(after);
  function Page() {
    const [problem, setProblem] = useState<Problem | null>(null);
    return (
      <ToastProvider>
        {problem ? <Notice {...problem} /> : null}
        <SyncNow snapshot={snapshot} onProblem={setProblem} />
      </ToastProvider>
    );
  }
  render(<Page />);
};
const button = () => screen.queryByRole("button", { name: "Sync now" });

it("syncs once for each press and says how it went", async () => {
  let answer = (_: { finished: boolean; unreachable: string[] }) => {};
  const now = vi.spyOn(api, "syncNow").mockImplementation(() => new Promise((resolve) => (answer = resolve)));
  start();
  await userEvent.click(button()!);
  await userEvent.click(screen.getByRole("button", { name: "Syncing now…" }));
  expect(now).toHaveBeenCalledOnce();
  answer({ finished: true, unreachable: [] });
  expect(await screen.findByText("Up to date")).toBeTruthy();
  expect(button()).toBeTruthy();
});

it("names a device that is away, and nothing is called up to date", async () => {
  vi.spyOn(api, "syncNow").mockResolvedValue({ finished: true, unreachable: ["NAS"] });
  start();
  await userEvent.click(button()!);
  expect((await screen.findByRole("alert")).textContent).toContain("Couldn't reach Name of NAS");
  expect(screen.queryByText("Up to date")).toBeNull();
});

it.each([
  [{ finished: false, unreachable: [] }, undefined, "This takes a while. Syncy goes on by itself."],
  [{ finished: true, unreachable: [] }, sync({ state: "waiting", files_waiting: 1, waiting_for: "a" }), "Waiting for 1 file"],
  [{ finished: true, unreachable: [] }, sync(), "Your other devices look for changes now"],
])("tells the result %#", async (result, entry, text) => {
  vi.spyOn(api, "syncNow").mockResolvedValue(result);
  start({}, status([entry ?? sync({ state: "syncing" })]));
  await userEvent.click(button()!);
  expect(await screen.findByText(text)).toBeTruthy();
});

it("shows the reason when the engine refuses", async () => {
  vi.spyOn(api, "syncNow").mockRejectedValue(new Error("sync is stopped"));
  start();
  await userEvent.click(button()!);
  expect((await screen.findByRole("alert")).textContent).toBe("Couldn't sync nowsync is stopped");
});

it.each([
  ["all folders are paused", { folders: [folder("Photos", { paused: true })] }],
  ["there is no folder", { folders: [] }],
  ["no device is trusted", { devices: [device("NAS", { trusted: false })] }],
])("is not there when %s", (_, more) => {
  start(more);
  expect(button()).toBeNull();
});
