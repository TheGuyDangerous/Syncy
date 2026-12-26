import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api, type Conflict, type Device, type Folder, type FriendRequest } from "../lib/api";
import { reportEngine, resetEngine } from "../lib/engine";
import { clearApiCache } from "../lib/useApi";
import Dashboard from "./Dashboard";

const SELF = "SELFSELFSELF";
const NEVER = "0001-01-01T00:00:00Z";
const now = () => new Date().toISOString();

const folder = (id: string, paused = false): Folder => ({
  id,
  label: id,
  path: `/${id}`,
  direction: "sendreceive",
  paused,
  added_at: now(),
});
const device = (id: string, more: Partial<Device> = {}): Device => ({
  id,
  name: `Name of ${id}`,
  trusted: true,
  last_seen: now(),
  added_at: now(),
  ...more,
});
const conflict = (path: string): Conflict => ({ folder_id: "a", path });
const request = (from_id: string): FriendRequest => ({ from_id, name: "", created_at: now() });

interface Data {
  folders: Folder[];
  devices: Device[];
  conflicts: Conflict[];
  requests: FriendRequest[];
}

function serve(data: Partial<Data> = {}) {
  const all: Data = {
    folders: [folder("a")],
    devices: [device("LAPTOP")],
    conflicts: [],
    requests: [],
    ...data,
  };
  vi.spyOn(api, "status").mockResolvedValue({
    device_id: SELF,
    folders: all.folders.length,
    devices: all.devices.length,
  });
  vi.spyOn(api, "folders").mockResolvedValue(all.folders);
  vi.spyOn(api, "devices").mockResolvedValue(all.devices);
  vi.spyOn(api, "conflicts").mockResolvedValue(all.conflicts);
  vi.spyOn(api, "friendRequests").mockResolvedValue(all.requests);
}

const title = () => screen.getByRole("heading", { level: 1 }).textContent;

beforeEach(() => {
  clearApiCache();
  resetEngine();
  reportEngine(true);
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe("headline", () => {
  const requests = [request("x")];
  const conflicts = [conflict("one.txt")];

  it.each([
    ["conflicts first", { conflicts, requests }, "1 file needs a decision", "Review conflicts", ["conflicts"]],
    ["then requests", { requests, folders: [] }, "1 device wants to connect", "See requests", ["devices"]],
    ["then a first folder", { folders: [], devices: [] }, "Add your first folder", "Add folder", ["folders", "add"]],
    ["then a first device", { devices: [] }, "Connect your first device", "Add a friend", ["devices", "add"]],
  ])("%s", async (_, data, expected, button, target) => {
    serve(data);
    const onNavigate = vi.fn();
    render(<Dashboard onNavigate={onNavigate} />);
    await waitFor(() => expect(title()).toBe(expected));
    const [primary] = screen.getAllByRole("button", { name: button });
    await userEvent.click(primary);
    expect(onNavigate).toHaveBeenCalledWith(...target);
  });

  it("says when nothing has to be done", async () => {
    serve();
    render(<Dashboard />);
    await waitFor(() => expect(title()).toBe("Nothing needs your attention"));
  });

  it("does not hide the requests behind the conflicts", async () => {
    serve({ conflicts: [conflict("a"), conflict("b")], requests: [request("x"), request("y")] });
    const onNavigate = vi.fn();
    render(<Dashboard onNavigate={onNavigate} />);
    await waitFor(() => expect(title()).toBe("2 files need a decision"));
    expect(screen.getByText("2 devices want to connect")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "See requests" }));
    expect(onNavigate).toHaveBeenCalledWith("devices");
  });

  it("claims nothing from old data until the engine has answered", async () => {
    serve();
    const { unmount } = render(<Dashboard />);
    await waitFor(() => expect(title()).toBe("Nothing needs your attention"));
    unmount();
    serve({ conflicts: [conflict("a")] });
    render(<Dashboard />);
    expect(title()).toBe("Dashboard");
    await waitFor(() => expect(title()).toBe("1 file needs a decision"));
  });

  it("claims nothing when the refresh fails, and keeps the old data", async () => {
    vi.useFakeTimers();
    serve();
    render(<Dashboard />);
    await act(async () => {});
    expect(title()).toBe("Nothing needs your attention");

    vi.spyOn(api, "conflicts").mockRejectedValue(new Error("metadata: closed"));
    await act(async () => void vi.advanceTimersByTime(15_000));
    expect(title()).toBe("Dashboard");
    expect(screen.getByRole("alert").textContent).toContain("metadata: closed");
    expect(screen.getByText("Name of LAPTOP")).toBeTruthy();
  });
});

describe("without the engine", () => {
  const stop = () => act(() => reportEngine(false));

  it("claims nothing, and calls nobody online", async () => {
    serve();
    render(<Dashboard />);
    await waitFor(() => expect(title()).toBe("Nothing needs your attention"));
    expect(screen.getByText("Online")).toBeTruthy();
    stop();
    expect(title()).toBe("Dashboard");
    expect(screen.queryByText(/online/i)).toBeNull();
    expect(screen.getByText("Seen just now")).toBeTruthy();
  });

  it("still says what waits for the user", async () => {
    serve({ requests: [request("x")] });
    render(<Dashboard />);
    await waitFor(() => expect(title()).toBe("1 device wants to connect"));
    stop();
    expect(title()).toBe("1 device wants to connect");
    expect(screen.getByRole("button", { name: "See requests" })).toBeTruthy();
  });
});

describe("facts", () => {
  it("only counts the devices when nobody was seen lately", async () => {
    serve({ devices: [device("A", { last_seen: NEVER }), device("B", { last_seen: NEVER })] });
    render(<Dashboard />);
    await screen.findAllByRole("listitem");
    expect(screen.getByText("2")).toBeTruthy();
    expect(screen.queryByText(/line/)).toBeNull();
  });

  it.each([
    [[], "None yet"],
    [[folder("a")], "1, active"],
    [[folder("a", true)], "1, paused"],
    [[folder("a"), folder("b")], "2, all active"],
    [[folder("a"), folder("b", true)], "2, 1 paused"],
    [[folder("a", true), folder("b", true)], "2, all paused"],
  ])("sums up the folders", async (folders, expected) => {
    serve({ folders });
    render(<Dashboard />);
    expect(await screen.findByRole("button", { name: new RegExp(`^Folders ?${expected}$`) })).toBeTruthy();
  });

  it("lists every other device with its state", async () => {
    serve({
      devices: [
        device(SELF),
        device("LAPTOP"),
        device("NAMELESS123", { name: "", last_seen: NEVER }),
        device("INVITED", { trusted: false, pending_outgoing: true, last_seen: NEVER }),
        device("STRANGER", { trusted: false, last_seen: new Date(Date.now() - 3 * 3600_000).toISOString() }),
      ],
    });
    render(<Dashboard />);
    const rows = await screen.findAllByRole("listitem");
    expect(rows).toHaveLength(4);
    expect(within(rows[0]).getByText("Online")).toBeTruthy();
    expect(within(rows[1]).getByText("NAMELES")).toBeTruthy();
    expect(within(rows[1]).getByText("Not seen yet")).toBeTruthy();
    expect(within(rows[2]).getByText("Waiting for them to accept")).toBeTruthy();
    expect(within(rows[2]).queryByText("Not trusted")).toBeNull();
    expect(within(rows[3]).getByText("Not trusted")).toBeTruthy();
    expect(within(rows[3]).getByText("Seen 3h ago")).toBeTruthy();
    expect(screen.getByText("1 of 4 online")).toBeTruthy();
  });
});
