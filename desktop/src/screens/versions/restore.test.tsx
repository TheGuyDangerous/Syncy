import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api } from "../../lib/api";
import { clearApiCache } from "../../lib/useApi";
import Versions from "../Versions";
import { file, folder, version } from "./testData";

const older = version("20260318-091500-02", "2026-03-01T07:00:00Z", 2048);
const newer = version("20260318-091500-010", "2026-03-18T09:15:00Z", 512);
const before = version("20260319-080000-01", "2026-03-19T08:00:00Z", 1);

beforeEach(() => {
  clearApiCache();
  vi.spyOn(api, "folders").mockResolvedValue([folder("documents", "Documents")]);
  vi.spyOn(api, "versionedFiles").mockResolvedValue([file("notes/plan.md", 2), file("b.txt")]);
  vi.spyOn(api, "versions").mockResolvedValue([newer, older]);
});
afterEach(() => vi.restoreAllMocks());

const restoreButtons = () => screen.findAllByRole("button", { name: /^Restore the version from/ });

async function openPlan() {
  const user = userEvent.setup();
  render(<Versions />);
  await user.type(await screen.findByRole("textbox", { name: "Search files" }), "plan");
  await user.click(await screen.findByRole("button", { name: "Show versions of plan.md" }));
  return user;
}

it("restores a version of a chosen file, undoes it and goes back", async () => {
  const call = vi.spyOn(api, "restoreVersion").mockResolvedValue({ kept: before.stamp });
  const user = await openPlan();
  expect(api.versions).toHaveBeenCalledWith("documents", "notes/plan.md");
  const rows = await restoreButtons();
  expect(screen.getAllByRole("listitem")[0].textContent).toContain("512 B");

  vi.mocked(api.versions).mockResolvedValue([before, newer, older]);
  await user.click(rows[1]);
  expect(call).toHaveBeenLastCalledWith("documents", "notes/plan.md", older.stamp);
  expect((await screen.findByRole("status")).textContent).toMatch(/^Restored the version from/);
  expect(await screen.findByRole("heading", { name: "3 earlier versions" })).toBeTruthy();

  await user.click(screen.getByRole("button", { name: "Undo" }));
  expect(call).toHaveBeenLastCalledWith("documents", "notes/plan.md", before.stamp);

  await user.click(screen.getByRole("button", { name: "Back to files" }));
  expect(document.activeElement).toBe(screen.getByRole("heading", { level: 1 }));
  expect(await screen.findByRole("heading", { name: "1 file" })).toBeTruthy();
  expect(screen.getByRole<HTMLInputElement>("textbox").value).toBe("plan");
});

it("offers no undo when there was no file before", async () => {
  vi.spyOn(api, "restoreVersion").mockResolvedValue({ kept: "" });
  const user = await openPlan();
  await user.click((await restoreButtons())[0]);
  expect((await screen.findByRole("status")).textContent).toMatch(/^Restored/);
  expect(screen.queryByRole("button", { name: "Undo" })).toBeNull();
});

it("says why a version was not restored, and asks for the list again", async () => {
  vi.spyOn(api, "restoreVersion").mockRejectedValue(new Error("no space left on device"));
  const user = await openPlan();
  await user.click((await restoreButtons())[0]);
  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toContain("Couldn't restore plan.md");
  expect(alert.textContent).toContain("no space left on device");
  expect(api.versions).toHaveBeenCalledTimes(2);
  expect(screen.getByRole("status").textContent).toBe("");
});

it("restores once at a time", async () => {
  const call = vi.spyOn(api, "restoreVersion").mockReturnValue(new Promise(() => {}));
  const user = await openPlan();
  const [first, second] = await restoreButtons();
  await user.click(first);
  expect(second.getAttribute("aria-disabled")).toBe("true");
  second.click();
  expect(call).toHaveBeenCalledTimes(1);
});
