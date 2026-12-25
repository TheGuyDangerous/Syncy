import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const DEVICE = "2G7BC27KQ4WXVNMHJPL2S6ETY3RD8FAC";

// The platform is read once at the start, so every test loads the parts again.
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
  beforeEach(async () => {
    ({ Sidebar } = await import("./Sidebar"));
  });

  const show = (props: Partial<React.ComponentProps<typeof Sidebar>> = {}) =>
    render(
      <Sidebar
        view="folders"
        onNavigate={() => {}}
        engine="online"
        deviceId={DEVICE}
        conflicts={0}
        requests={0}
        {...props}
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
      "Settings",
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

  it("keeps the id when the engine is gone", () => {
    show({ engine: "offline" });
    expect(screen.getByText("Engine offline")).toBeTruthy();
    expect(screen.getByText("2G7BC27")).toBeTruthy();
  });
});
