import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { ToastProvider } from "../../components/Toast";
import { api } from "../../lib/api";
import { takeStatus } from "../../lib/feed";
import { summarize } from "../../lib/syncSummary";
import { folder, status, sync } from "../../test/engineFeed";
import { SyncProblems } from "./SyncProblems";

const REPLACED =
  "cannot read the folder: /Photos is not the folder that was added, it is empty or was replaced";

afterEach(() => void vi.restoreAllMocks());

const show = (last_error: string) => {
  const feed = takeStatus(null, status([sync({ state: "failed", last_error })]));
  render(
    <ToastProvider>
      <SyncProblems sync={summarize(feed, [folder("Photos", { label: "Pictures" })])} devices={[]} />
    </ToastProvider>,
  );
};
const button = () => screen.queryByRole("button", { name: "This is the right folder" });

it("goes on with a folder that was replaced on purpose", async () => {
  const confirm = vi.spyOn(api, "confirmFolder").mockRejectedValueOnce(new Error("read-only"));
  vi.spyOn(api, "status").mockResolvedValue(status([sync()]));
  show(REPLACED);
  await userEvent.click(button()!);
  expect(await screen.findByText("Couldn't go on with Pictures")).toBeTruthy();

  confirm.mockResolvedValue(undefined);
  await userEvent.click(button()!);
  expect(await screen.findByText("Syncy goes on with Pictures in the next round")).toBeTruthy();
  expect(confirm).toHaveBeenLastCalledWith("Photos");
  expect(api.status).toHaveBeenCalledOnce();
  expect(screen.queryByText("Couldn't go on with Pictures")).toBeNull();
});

it("does not ask when the folder is missing", () => {
  show("cannot read the folder: open /Photos: no such file or directory");
  expect(button()).toBeNull();
});
