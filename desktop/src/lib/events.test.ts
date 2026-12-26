import { act, renderHook } from "@testing-library/react";
import { invoke } from "@tauri-apps/api/core";
import { fetch } from "@tauri-apps/plugin-http";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { eventStream, status, sync } from "../test/engineFeed";
import { api, type Status } from "./api";
import { askStatus, followEngine, resetFeed, useFeed } from "./events";

vi.mock("@tauri-apps/plugin-http", () => ({ fetch: vi.fn() }));

let stop = () => {};
beforeEach(() => {
  vi.useFakeTimers();
  vi.mocked(invoke).mockResolvedValue({ base_url: "http://engine", token: "t" });
  vi.mocked(fetch).mockReset();
  resetFeed();
});
afterEach(() => {
  stop();
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const wait = (ms = 0) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
const connect = (times = 1) => {
  const streams = Array.from({ length: times }, eventStream);
  for (const { response } of streams) vi.mocked(fetch).mockResolvedValueOnce(response);
  return streams;
};
const show = async () => {
  const { result } = renderHook(useFeed);
  stop = followEngine();
  await wait();
  return () => result.current?.syncs.map((s) => s.state);
};

it("reads the stream with the token, also when an event comes in pieces", async () => {
  const [stream] = connect();
  const states = await show();
  const [url, init] = vi.mocked(fetch).mock.lastCall!;
  expect(url).toBe("http://engine/events");
  expect(init?.headers).toEqual({ Authorization: "Bearer t" });

  const raw = `event: state\ndata: ${JSON.stringify(status([sync()]))}\n\n`;
  stream.text(raw.slice(0, 30));
  await wait(200);
  expect(states()).toBeUndefined();
  stream.text(`${raw.slice(30)}: keep-alive\n\n`);
  await wait(200);
  expect(states()).toEqual(["idle"]);
});

it("connects again by itself and takes the new state", async () => {
  const [first, second] = connect(2);
  const states = await show();
  first.state(status([sync({ state: "failed", last_error: "x" })]));
  await wait(200);
  first.end();
  await wait(1000);
  expect(fetch).toHaveBeenCalledTimes(2);
  expect(states()).toEqual(["failed"]);
  second.state(status([sync({ state: "up_to_date" })]));
  await wait(200);
  expect(states()).toEqual(["up_to_date"]);
});

it("leaves a stream that has gone silent", async () => {
  connect(2);
  await show();
  await wait(44_000);
  expect(fetch).toHaveBeenCalledTimes(1);
  await wait(3000);
  expect(fetch).toHaveBeenCalledTimes(2);
});

it("stays with a stream that shows life, and leaves it when that ends", async () => {
  const [stream] = connect(2);
  await show();
  for (let i = 0; i < 4; i++) {
    stream.text(": keep-alive\n\n");
    await wait(15_000);
  }
  expect(fetch).toHaveBeenCalledTimes(1);
  await wait(32_000);
  expect(fetch).toHaveBeenCalledTimes(2);
});

it("asks an engine without events only now and then", async () => {
  vi.mocked(fetch).mockImplementation(async () => new Response("404", { status: 404 }));
  const states = await show();
  await wait(60_000);
  expect(states()).toBeUndefined();
  expect(vi.mocked(fetch).mock.calls.length).toBeLessThan(12);
});

it("does not let a late answer replace a newer event", async () => {
  const [stream] = connect();
  const states = await show();
  stream.state(status([sync({ state: "syncing", files_left: 1 })]));
  await wait(200);

  let answer!: (s: Status) => void;
  vi.spyOn(api, "status").mockReturnValue(new Promise((resolve) => (answer = resolve)));
  const asked = askStatus();
  stream.sync("sync_finished", sync({ state: "up_to_date" }));
  await wait(200);
  answer(status([sync({ state: "syncing", files_left: 1 })]));
  await act(async () => void (await asked));
  await wait(200);
  expect(states()).toEqual(["up_to_date"]);

  vi.spyOn(api, "status").mockResolvedValue(status([]));
  await act(async () => void (await askStatus()));
  await wait(200);
  expect(states()).toEqual([]);
});

it("stops when nobody needs it any more", async () => {
  const [stream] = connect();
  await show();
  stream.state(status([]));
  await wait();
  stop();
  await wait(30_000);
  expect(fetch).toHaveBeenCalledTimes(1);
});
