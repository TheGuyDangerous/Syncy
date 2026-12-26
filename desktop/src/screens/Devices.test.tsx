import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ToastProvider } from "../components/Toast";
import { api, type Device, type FriendRequest } from "../lib/api";
import { clearApiCache } from "../lib/useApi";
import Devices from "./Devices";

const NEVER = "0001-01-01T00:00:00Z";
const device = (id: string, name: string, more: Partial<Device> = {}): Device => ({
  id,
  name,
  trusted: true,
  last_seen: new Date().toISOString(),
  added_at: "2026-01-01T00:00:00Z",
  ...more,
});
const JONAS = device("JONASJONAS", "Jonas", {
  trusted: false,
  pending_outgoing: true,
  last_seen: NEVER,
});

let devices: Device[];
let requests: FriendRequest[];
const user = userEvent.setup();

beforeEach(() => {
  clearApiCache();
  devices = [device("ATTICATTIC", "Attic NAS"), device("PIPIPIPIPI", "", { last_seen: NEVER })];
  requests = ["Priya's desktop", ""].map((name, i) => ({
    from_id: `REQUEST${i}XXX`,
    name,
    created_at: new Date().toISOString(),
  }));
  vi.spyOn(api, "invite").mockResolvedValue({ code: "SYNCY1-mine" });
  vi.spyOn(api, "devices").mockImplementation(async () => [...devices]);
  vi.spyOn(api, "friendRequests").mockImplementation(async () => [...requests]);
  vi.spyOn(api, "acceptFriendRequest").mockImplementation(async (id) => {
    const r = requests.find((x) => x.from_id === id)!;
    requests = requests.filter((x) => x !== r);
    const added = device(id, r.name);
    devices = [...devices, added];
    return { device: added, notified: true };
  });
  vi.spyOn(api, "rejectFriendRequest").mockImplementation(async (id) => {
    requests = requests.filter((x) => x.from_id !== id);
  });
  vi.spyOn(api, "unpairDevice").mockImplementation(async (id) => {
    devices = devices.filter((d) => d.id !== id);
  });
});

afterEach(() => vi.restoreAllMocks());

const show = async (props = {}) => {
  render(
    <ToastProvider>
      <Devices {...props} />
    </ToastProvider>,
  );
  await screen.findByText("Your invite code");
};
const button = (name: string) => screen.getByRole("button", { name });
const row = (text: string) => within(screen.getByText(text).closest("li")!);

it("says how each friend is doing, and names one without a name by its id", async () => {
  devices.push(JONAS, device("ZZZZZZZZZZ", "Stranger", { trusted: false }));
  await show();
  expect(row("Attic NAS").getByText("Online")).toBeTruthy();
  expect(row("Not seen yet").getAllByText("PIPIPIP").length).toBeGreaterThan(0);
  expect(row("Jonas").getByText("Invited")).toBeTruthy();
  expect(row("Jonas").getByText("Waiting for them to accept")).toBeTruthy();
  expect(row("Stranger").getByText("Not trusted")).toBeTruthy();
  expect(row("Stranger").queryByText("Online")).toBeNull();
});

it("accepts one request and ignores the other", async () => {
  await show();
  expect(screen.getByText("2 pending")).toBeTruthy();
  await user.click(row("Priya's desktop").getByRole("button", { name: "Accept" }));
  await screen.findByText("You're now friends with Priya's desktop");
  expect(screen.getByText("1 pending")).toBeTruthy();
  await screen.findByRole("button", { name: "Unfriend Priya's desktop" });
  await user.click(button("Ignore"));
  expect(screen.queryByText("Incoming requests")).toBeNull();
  expect(api.rejectFriendRequest).toHaveBeenCalledExactlyOnceWith("REQUEST1XXX");
});

it("sends an answer only once, and keeps the request when it fails", async () => {
  let fail = (_: Error) => {};
  vi.mocked(api.acceptFriendRequest).mockReturnValueOnce(new Promise((_, no) => (fail = no)));
  await show();
  const accept = row("Priya's desktop").getByRole("button", { name: "Accept" });
  await user.click(accept);
  expect(accept.getAttribute("aria-disabled")).toBe("true");
  accept.click();
  expect(api.acceptFriendRequest).toHaveBeenCalledOnce();
  await act(async () => fail(new Error("no such request")));
  expect(screen.getByRole("alert").textContent).toBe("Couldn't accept the requestno such request");
  expect(accept.hasAttribute("aria-disabled")).toBe(false);
});

it("asks before it unfriends or cancels a request", async () => {
  devices.push(JONAS);
  await show();
  await user.click(button("Cancel request to Jonas"));
  expect(screen.getByText("Cancel this request?")).toBeTruthy();
  await user.click(button("Cancel"));
  await user.click(button("Unfriend Attic NAS"));
  expect(screen.getByText("Unfriend? Syncing with them stops.")).toBeTruthy();
  expect(api.unpairDevice).not.toHaveBeenCalled();
  await user.click(button("Unfriend"));
  expect(api.unpairDevice).toHaveBeenCalledExactlyOnceWith("ATTICATTIC");
  expect(screen.queryByText("Attic NAS")).toBeNull();
  expect(document.activeElement).toBe(button("Unfriend PIPIPIP"));
});

it("copies the invite code, also without access to the clipboard", async () => {
  await show();
  await user.click(button("Copy"));
  expect(await navigator.clipboard.readText()).toBe("SYNCY1-mine");
  expect(button("Copied")).toBeTruthy();

  vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("denied"));
  let selected = "";
  document.execCommand = vi.fn(() => {
    selected = String(window.getSelection());
    return true;
  });
  await user.click(button("Copied"));
  expect(selected).toBe("SYNCY1-mine");

  document.execCommand = vi.fn(() => false);
  await user.click(button("Copied"));
  expect((await screen.findByRole("alert")).textContent).toContain("Couldn't copy your invite code");
  document.execCommand = vi.fn(() => true);
  await user.click(button("Copied"));
  expect(screen.queryByRole("alert")).toBeNull();
});

it("keeps the notice about something else when a copy works", async () => {
  vi.spyOn(api, "rejectFriendRequest").mockRejectedValue(new Error("disk full"));
  await show();
  await user.click(screen.getAllByRole("button", { name: /^Ignore/ })[0]);
  expect((await screen.findByRole("alert")).textContent).toContain("disk full");
  await user.click(button("Copy"));
  expect(button("Copied")).toBeTruthy();
  expect(screen.getByRole("alert").textContent).toContain("disk full");
});

async function send(code = " SYNCY1-theirs ") {
  await user.type(screen.getByLabelText("Their invite code"), code + "{Enter}");
}

it.each([
  ["Request sent. They need to accept it on their device.", JONAS, true],
  [
    "Request saved. Their device isn't reachable right now, so Syncy will keep trying.",
    JONAS,
    false,
  ],
  ["You're already friends with Attic NAS.", device("ATTICATTIC", "Attic NAS"), true],
  [
    "Sofia had already sent you a request, so you're now friends.",
    device("SOFIASOFIA", "Sofia"),
    true,
  ],
])("explains the answer: %s", async (text, added, delivered) => {
  vi.spyOn(api, "addFriend").mockResolvedValue({ device: added, delivered });
  await show();
  await user.click(button("Add a friend"));
  expect(button("Send request")).toHaveProperty("disabled", true);
  await send();
  expect(api.addFriend).toHaveBeenCalledExactlyOnceWith("SYNCY1-theirs");
  expect(await screen.findByText(text)).toBeTruthy();
  expect(document.activeElement).toBe(button("Done"));

  await user.click(button("Add another"));
  const field = screen.getByLabelText<HTMLInputElement>("Their invite code");
  expect(field.value).toBe("");
  expect(document.activeElement).toBe(field);
  await user.click(button("Cancel"));
  expect(document.activeElement).toBe(button("Add a friend"));
});

it("keeps the text after an error and explains a wrong code", async () => {
  vi.spyOn(api, "addFriend").mockRejectedValueOnce(new Error("invite: not a Syncy invite code"));
  await show();
  await user.click(button("Add a friend"));
  await send("hello");
  expect((await screen.findByRole("alert")).textContent).toBe(
    "That isn't a Syncy invite code. Check that you copied all of it.",
  );
  const field = screen.getByLabelText<HTMLInputElement>("Their invite code");
  expect(field.value).toBe("hello");
  expect(field.getAttribute("aria-invalid")).toBe("true");
  await user.type(field, "!");
  expect(screen.queryByRole("alert")).toBeNull();
});

it("starts with the form when another screen asked for it", async () => {
  await show({ autoOpen: true });
  expect(screen.getByRole("dialog", { name: "Add a friend" })).toBeTruthy();
  await user.keyboard("{Escape}");
  expect(document.activeElement).toBe(button("Add a friend"));
});

it.each([
  ["a toast", true, "status", "Request saved."],
  ["a notice", false, "alert", "Couldn't send the request: disk full"],
])("can be closed while it sends, and tells the result later in %s", async (_, works, role, text) => {
  let finish = () => {};
  vi.spyOn(api, "addFriend").mockReturnValue(
    new Promise((done, fail) => {
      finish = () =>
        works ? done({ device: JONAS, delivered: false }) : fail(new Error("disk full"));
    }),
  );
  await show();
  await user.click(button("Add a friend"));
  await send();
  await user.click(screen.getByText("Close"));
  expect(screen.queryByRole("dialog")).toBeNull();
  if (works) devices.push(JONAS);
  await act(async () => finish());
  const shown = screen.getAllByRole(role).map((el) => el.textContent);
  expect(shown.join()).toContain(text);
  expect(screen.queryByText("Jonas") !== null).toBe(works);
});
