import { beforeEach, expect, it, vi } from "vitest";

const KEY = "syncy.profile";

async function load() {
  vi.resetModules();
  const { useProfile, editProfile, NAME_MAX } = await import("./profile");
  const { renderHook, act } = await import("@testing-library/react");
  const { result } = renderHook(() => useProfile());
  return { now: () => result.current, edit: (c: object) => act(() => editProfile(c)), NAME_MAX };
}

beforeEach(() => localStorage.clear());

it("starts with a plain avatar and no name", async () => {
  const { now } = await load();
  expect(now()).toEqual({ name: "", icon: "person", tone: "slate" });
});

it("keeps a profile on this device", async () => {
  const { edit } = await load();
  edit({ name: "سنجاي 🌿" });
  edit({ icon: "moon", tone: "plum" });
  expect((await load()).now()).toEqual({ name: "سنجاي 🌿", icon: "moon", tone: "plum" });
});

it.each(["{", "null", "[]", '{"name":7,"icon":"skull","tone":null}'])(
  "survives broken data: %s",
  async (saved) => {
    localStorage.setItem(KEY, saved);
    expect((await load()).now()).toEqual({ name: "", icon: "person", tone: "slate" });
  },
);

it("cuts a name that is far too long", async () => {
  localStorage.setItem(KEY, JSON.stringify({ name: "x".repeat(500) }));
  const { now, NAME_MAX } = await load();
  expect(now().name).toHaveLength(NAME_MAX);
});

it("still works when nothing can be saved", async () => {
  const { now, edit } = await load();
  const save = vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
    throw new Error("full");
  });
  edit({ name: "Sanjay" });
  save.mockRestore();
  expect(now().name).toBe("Sanjay");
});
