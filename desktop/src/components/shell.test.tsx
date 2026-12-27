import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { summarize } from "../lib/syncSummary";
import { takeStatus, type Sync } from "../lib/feed";
import { folder, status, sync } from "../test/engineFeed";
import type { Shell } from "../shell/useShell";

const inSync = (entry: Partial<Sync>) =>
  summarize(takeStatus(null, status([sync(entry)])), [folder("Photos")]);

const DEVICE = "2G7BC27KQ4WXVNMHJPL2S6ETY3RD8FAC";

async function load(platform: string) {
  document.documentElement.dataset.platform = platform;
  vi.resetModules();
  vi.clearAllMocks();
  const { TitleBar, DialogTitleBar } = await import("./TitleBar");
  const { getCurrentWindow } = await import("@tauri-apps/api/window");
  return { TitleBar, DialogTitleBar, appWindow: getCurrentWindow() };
}

afterEach(() => {
  delete document.documentElement.dataset.platform;
});

describe("title bar", () => {
  it("leaves the window buttons to macOS", async () => {
    const { TitleBar, DialogTitleBar } = await load("macos");
    const { container } = render(<TitleBar />);
    expect(container.innerHTML).toBe("");
    render(<DialogTitleBar />);
    expect(screen.queryAllByRole("button")).toEqual([]);
  });

  it.each(["windows", "linux"])("draws working buttons on %s", async (platform) => {
    const { TitleBar, appWindow } = await load(platform);
    render(<TitleBar />);
    await act(async () => {});
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Minimize" }));
    await user.click(screen.getByRole("button", { name: "Maximize" }));
    await user.click(screen.getByRole("button", { name: "Close" }));
    expect(appWindow.minimize).toHaveBeenCalledOnce();
    expect(appWindow.toggleMaximize).toHaveBeenCalledOnce();
    expect(appWindow.close).toHaveBeenCalledOnce();
  });

  it("offers Restore when the window is maximized", async () => {
    const { TitleBar, appWindow } = await load("windows");
    vi.mocked(appWindow.isMaximized).mockResolvedValue(true);
    render(<TitleBar />);
    expect(await screen.findByRole("button", { name: "Restore" })).toBeTruthy();
    expect(document.documentElement.hasAttribute("data-maximized")).toBe(true);
  });
});

describe("sidebar", () => {
  let Sidebar: typeof import("./Sidebar").Sidebar;
  let editProfile: typeof import("../lib/profile").editProfile;
  beforeEach(async () => {
    localStorage.clear();
    vi.resetModules();
    ({ Sidebar } = await import("./Sidebar"));
    ({ editProfile } = await import("../lib/profile"));
  });

  const onNavigate = vi.fn();
  const retry = vi.fn();
  const show = (shell: Partial<Shell> = {}) =>
    render(
      <Sidebar
        view="folders"
        onNavigate={onNavigate}
        shell={{
          engine: "online",
          deviceId: DEVICE,
          conflicts: 0,
          requests: 0,
          known: true,
          sync: summarize(null, []),
          busy: false,
          retry,
          ...shell,
        }}
      />,
    );

  it("has every screen, and marks the open one", () => {
    show();
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual([
      "Dashboard",
      "Folders",
      "Devices",
      "Sharing",
      "Conflicts",
      "Versions",
      "History",
      "Logs",
      "Add your nameRunning",
    ]);
    expect(screen.getByRole("button", { current: "page" }).textContent).toBe("Folders");
  });

  it("says what the counts mean", () => {
    show({ conflicts: 120, requests: 1 });
    expect(
      screen.getByRole("button", { name: "Conflicts, 120 files need a decision" }).textContent,
    ).toBe("Conflicts99+");
    expect(screen.getByRole("button", { name: "Devices, 1 request" })).toBeTruthy();
  });

  it("uses the singular for one file", () => {
    show({ conflicts: 1 });
    expect(screen.getByRole("button", { name: "Conflicts, 1 file needs a decision" })).toBeTruthy();
  });

  it("shows the person, and leads to their profile in Settings", async () => {
    editProfile({ name: " संजय " });
    show();
    const row = screen.getByRole("button", { name: "Settings, संजय" });
    expect(row.textContent).toBe("संजयRunning");
    await userEvent.click(row);
    expect(onNavigate).toHaveBeenCalledWith("settings", "profile");
  });

  it("asks for a name as long as there is none", () => {
    editProfile({ name: "   " });
    show();
    expect(screen.getByRole("button", { name: "Settings, add your name" })).toBeTruthy();
  });

  it.each([
    [{ engine: "connecting" }, "Connecting…"],
    [{ engine: "offline", conflicts: 3 }, "Not running"],
    [{ conflicts: 3, requests: 2 }, "3 conflicts"],
    [{ conflicts: 1 }, "1 conflict"],
    [{ requests: 2 }, "2 requests"],
    [{}, "Running"],
    [{ sync: inSync({}) }, "Running"],
    [{ sync: inSync({ state: "up_to_date" }) }, "Up to date"],
    [{ sync: inSync({ state: "up_to_date" }), requests: 2 }, "2 requests"],
    [{ sync: inSync({ state: "waiting", files_waiting: 2 }) }, "Waiting for 2 files"],
    [{ sync: inSync({ state: "syncing", files_left: 12 }) }, "Syncing…"],
    [{ sync: inSync({ state: "failed", last_error: "x" }), requests: 2 }, "1 folder didn't sync"],
    [{ sync: inSync({ state: "failed", last_error: "x" }), conflicts: 1 }, "1 conflict"],
  ] as [Partial<Shell>, string][])("says the one thing that matters: %o", (shell, line) => {
    show(shell);
    expect(screen.getByRole("status").textContent).toBe(line);
    expect(screen.getByRole("button", { name: /^Settings/ }).textContent).toContain(line);
  });

  it("offers another try only when the engine is gone", async () => {
    const { unmount } = show();
    expect(screen.queryByRole("button", { name: /^Try to reach/ })).toBeNull();
    unmount();
    show({ engine: "offline" });
    await userEvent.click(screen.getByRole("button", { name: /^Try to reach/ }));
    expect(retry).toHaveBeenCalledOnce();
  });

  it("opens the details for the keyboard, copies the id, and closes them with Escape", async () => {
    const user = userEvent.setup();
    show();
    screen.getByRole("button", { name: "Logs" }).focus();
    await user.tab();
    const details = await screen.findByRole("group", { name: "This device" });
    expect(details.textContent).toContain("2G7BC27");
    await user.tab();
    await user.keyboard("{Enter}");
    expect(await navigator.clipboard.readText()).toBe(DEVICE);
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("group", { name: "This device" })).toBeNull();
    expect(document.activeElement).toBe(screen.getByRole("button", { name: /^Settings, / }));
  });

  it("opens the details under the pointer, with a way to Settings", async () => {
    const user = userEvent.setup();
    show();
    await user.hover(screen.getByRole("button", { name: /^Settings, / }));
    await screen.findByRole("group", { name: "This device" });
    await user.click(screen.getByText("Settings"));
    expect(onNavigate).toHaveBeenCalledWith("settings", "profile");
    expect(screen.queryByRole("group", { name: "This device" })).toBeNull();
  });
});
