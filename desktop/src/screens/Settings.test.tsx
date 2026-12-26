import { useState } from "react";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { disable, enable, isEnabled } from "@tauri-apps/plugin-autostart";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, type AiConfigView, type DiscoverySettings } from "../lib/api";
import { editProfile, reloadProfile, AVATAR_ICONS, AVATAR_TONES } from "../lib/profile";
import { clearApiCache } from "../lib/useApi";
import Settings from "./Settings";

vi.mock("@tauri-apps/plugin-autostart", () => ({
  isEnabled: vi.fn(async () => true),
  enable: vi.fn(async () => {}),
  disable: vi.fn(async () => {}),
}));

const AI: AiConfigView = {
  enabled: true,
  kind: "anthropic",
  base_url: "",
  model: "sample-model",
  has_api_key: true,
};

beforeEach(() => {
  clearApiCache();
  editProfile({ name: "", icon: "person", tone: "slate" });
  vi.spyOn(api, "status").mockResolvedValue({ device_id: "SELFSELF", folders: 0, devices: 0 });
  vi.spyOn(api, "aiConfig").mockResolvedValue(AI);
  vi.spyOn(api, "discovery").mockResolvedValue({ local: true, internet: false });
});
afterEach(() => vi.restoreAllMocks());

const toggle = (name: string) => screen.getByRole<HTMLInputElement>("switch", { name });
const field = (name: string | RegExp) => screen.getByLabelText<HTMLInputElement>(name);
const button = (name: string) => screen.getByRole<HTMLButtonElement>("button", { name });
function Shown({ first }: { first?: string }) {
  const [section, setSection] = useState(first);
  return <Settings section={section} onNavigate={(_, next) => setSection(next)} />;
}
const open = async (section?: string) => {
  render(<Shown first={section} />);
  await act(async () => {});
  return userEvent.setup({ pointerEventsCheck: 0 });
};

it("opens every section, and the one it is asked for", async () => {
  await open("security");
  expect(screen.getByText("Only devices you've accepted can connect.")).toBeTruthy();
  for (const name of ["Profile", "General", "Appearance", "Sync", "Network", "Security", "Integrations", "About"]) {
    const entry = screen.getByRole("button", { name });
    fireEvent.click(entry);
    expect(entry.getAttribute("aria-current")).toBe("true");
    expect(document.querySelector("h2")?.textContent).toBe(name);
  }
});

it("changes start at login, and takes it back with a reason when that fails", async () => {
  const user = await open("general");
  expect(toggle("Start Syncy at login").checked).toBe(true);
  vi.mocked(isEnabled).mockResolvedValue(false);
  await user.click(toggle("Start Syncy at login"));
  expect(disable).toHaveBeenCalledOnce();
  expect(toggle("Start Syncy at login").checked).toBe(false);

  vi.mocked(enable).mockRejectedValueOnce("not allowed");
  await user.click(toggle("Start Syncy at login"));
  expect(toggle("Start Syncy at login").checked).toBe(false);
  expect(screen.getByRole("alert").textContent).toBe("Couldn't change this settingnot allowed");
});

it("undoes a network change that could not be saved", async () => {
  const save = vi.spyOn(api, "saveDiscovery").mockRejectedValueOnce(new Error("address in use"));
  const user = await open("network");
  await user.click(toggle("Internet discovery"));
  expect(save).toHaveBeenCalledWith({ local: true, internet: true });
  expect(toggle("Internet discovery").checked).toBe(false);
  expect(screen.getByRole("alert").textContent).toContain("Couldn't save network settings");

  save.mockImplementation(async (s) => s);
  await user.click(toggle("Internet discovery"));
  expect(toggle("Internet discovery").checked).toBe(true);
  expect(screen.queryByRole("alert")).toBeNull();
});

it("keeps both network changes when they follow each other quickly", async () => {
  const answers: (() => void)[] = [];
  const save = vi
    .spyOn(api, "saveDiscovery")
    .mockImplementation((s) => new Promise<DiscoverySettings>((done) => answers.push(() => done(s))));
  const user = await open("network");
  await user.click(toggle("Local network discovery"));
  await user.click(toggle("Internet discovery"));
  expect(save).toHaveBeenLastCalledWith({ local: false, internet: true });
  await act(async () => answers.forEach((answer) => answer()));
  expect(toggle("Local network discovery").checked).toBe(false);
  expect(toggle("Internet discovery").checked).toBe(true);
});

it("says when the assistant's settings are not saved yet, also after a look elsewhere", async () => {
  const save = vi
    .spyOn(api, "saveAiConfig")
    .mockImplementation(async ({ api_key, ...rest }) => ({ ...rest, has_api_key: api_key !== "" }));
  const user = await open("integrations");
  expect(screen.queryByText("Not saved yet")).toBeNull();
  await user.type(field("Model"), " ");
  expect(screen.queryByText("Not saved yet")).toBeNull();
  await user.type(field("Model"), "2");
  await user.type(field(/^API key/), "secret");
  await user.click(button("About"));
  await user.click(button("Integrations"));
  expect(field("Model").value).toBe("sample-model 2");
  expect(screen.getByText("Not saved yet")).toBeTruthy();

  await user.click(button("Save"));
  expect(save).toHaveBeenCalledWith({
    enabled: true,
    kind: "anthropic",
    base_url: "",
    model: "sample-model 2",
    api_key: "secret",
  });
  expect(screen.getByText("Saved.")).toBeTruthy();
  expect(screen.queryByText("Not saved yet")).toBeNull();
  expect(field("API key, saved").value).toBe("");

  await user.click(toggle("Enable AI assistant"));
  expect(screen.queryByText("Saved.")).toBeNull();
  expect(screen.getByText("Not saved yet")).toBeTruthy();
});

it("keeps what is typed while it is saving", async () => {
  let done = () => {};
  vi.spyOn(api, "saveAiConfig").mockImplementation(
    ({ api_key: _, ...rest }) =>
      new Promise((resolve) => (done = () => resolve({ ...rest, has_api_key: true }))),
  );
  const user = await open("integrations");
  await user.type(field("Model"), "2");
  await user.click(button("Save"));
  await user.type(field("Model"), "3");
  await act(async () => done());
  expect(field("Model").value).toBe("sample-model23");
  expect(screen.getByText("Not saved yet")).toBeTruthy();
});

it("tests the values in the form, and shows why it failed", async () => {
  const test = vi.spyOn(api, "testAi").mockRejectedValueOnce(new Error("401 Unauthorized"));
  const user = await open("integrations");
  await user.clear(field("Model"));
  await user.type(field("Model"), "other");
  await user.click(button("Test connection"));
  expect(test.mock.calls[0][0].model).toBe("other");
  expect(screen.getByRole("alert").textContent).toBe("401 Unauthorized");

  let done = (_: { ok: boolean }) => {};
  test.mockImplementationOnce(() => new Promise((resolve) => (done = resolve)));
  await user.click(button("Test connection"));
  expect(button("Testing…")).toBeTruthy();
  expect(screen.queryByRole("alert")).toBeNull();
  await act(async () => done({ ok: true }));
  expect(screen.getByText("Connected. The provider replied.")).toBeTruthy();

  test.mockResolvedValueOnce({ ok: true });
  await user.click(button("Test connection"));
  expect(screen.queryByRole("alert")).toBeNull();
  expect(screen.getByText("Connected. The provider replied.")).toBeTruthy();
});

it("does not let blanks replace settings that could not be loaded", async () => {
  vi.mocked(api.aiConfig).mockRejectedValueOnce(new Error("permission denied"));
  const save = vi.spyOn(api, "saveAiConfig");
  const user = await open("integrations");
  expect(screen.getByRole("alert").textContent).toContain("permission denied");
  expect(toggle("Enable AI assistant").disabled).toBe(true);
  await user.click(button("Save"));
  expect(save).not.toHaveBeenCalled();

  await user.click(button("Retry"));
  expect(field("Model").value).toBe("sample-model");
  expect(field("Model").matches(":disabled")).toBe(false);
});

it("asks for a key only where one is needed", async () => {
  vi.mocked(api.aiConfig).mockResolvedValue({ ...AI, has_api_key: false });
  const user = await open("integrations");
  expect(field("API key").placeholder).toBe("sk-…");
  expect(field("Base URL (optional)").placeholder).toBe("https://api.anthropic.com/v1");
  await user.click(screen.getByRole("button", { name: /^Provider/ }));
  expect(screen.getAllByRole("option")).toHaveLength(7);
  await user.click(screen.getByRole("option", { name: "Custom (OpenAI-compatible)" }));
  expect(field("API key (not required)")).toBeTruthy();
  expect(field("Base URL").placeholder).toBe("https://your-endpoint/v1");
});

it("starts with the profile, with the cursor in an empty name, and keeps what is chosen", async () => {
  const user = await open();
  expect(document.activeElement).toBe(field("Name"));
  await user.keyboard("Sanjay");
  await user.click(screen.getByRole("radio", { name: "Paw" }));
  await user.click(screen.getByRole("radio", { name: "Teal" }));
  act(reloadProfile);
  expect(field("Name").value).toBe("Sanjay");
  expect(screen.getByRole<HTMLInputElement>("radio", { name: "Paw" }).checked).toBe(true);
  expect(screen.getByRole<HTMLInputElement>("radio", { name: "Teal" }).checked).toBe(true);
});

it("offers every avatar and background, one at a time", async () => {
  const user = await open("profile");
  expect(AVATAR_ICONS).toHaveLength(16);
  for (const { label } of [...AVATAR_ICONS, ...AVATAR_TONES]) {
    await user.click(screen.getByRole("radio", { name: label }));
    expect(screen.getByRole<HTMLInputElement>("radio", { name: label }).checked).toBe(true);
    expect(document.querySelectorAll("input:checked")).toHaveLength(2);
  }
});

it("shows the device ID to copy, or why it is not there", async () => {
  const user = await open("profile");
  expect(screen.getByText("SELFSELF")).toBeTruthy();
  await user.click(button("Copy device ID"));
  expect(await navigator.clipboard.readText()).toBe("SELFSELF");
  cleanup();
  clearApiCache();
  vi.mocked(api.status).mockRejectedValue(new Error("gone"));
  await open("profile");
  expect(screen.getByRole("alert").textContent).toContain("Couldn't load the device ID");
  expect(screen.queryByRole("button", { name: "Copy device ID" })).toBeNull();
});

it("takes the copy error away once copying works", async () => {
  const user = await open("profile");
  vi.spyOn(navigator.clipboard, "writeText").mockRejectedValueOnce(new Error("denied"));
  document.execCommand = vi.fn(() => false);
  await user.click(button("Copy device ID"));
  expect(screen.getByRole("alert").textContent).toContain("Couldn't copy the device ID");
  await user.click(button("Copy device ID"));
  expect(screen.queryByRole("alert")).toBeNull();
});

it("does not call the key saved for another address", async () => {
  const user = await open("integrations");
  expect(field("API key, saved")).toBeTruthy();
  await user.type(field(/^Base URL/), "https://other.example/v1");
  expect(field("API key").placeholder).toBe("sk-…");
  await user.clear(field(/^Base URL/));
  expect(field("API key, saved")).toBeTruthy();
});
