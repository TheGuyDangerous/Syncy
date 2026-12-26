import { useSyncExternalStore } from "react";
import { api, openEvents, type Status } from "./api";
import { readEvents } from "./eventStream";
import { takeEvent, takeStatus, type Feed } from "./feed";

const SHOW_MS = 200;
const SILENT_MS = 45_000;
const FIRST_WAIT_MS = 1000;
const LONGEST_WAIT_MS = 10_000;

let feed: Feed | null = null;
let shown: Feed | null = null;
let changes = 0;
let waiting: ReturnType<typeof setTimeout> | undefined;
const listeners = new Set<() => void>();

function publish() {
  clearTimeout(waiting);
  waiting = undefined;
  shown = feed;
  for (const listener of listeners) listener();
}

function take(next: Feed | null) {
  feed = next;
  changes += 1;
  if (!shown) publish();
  else waiting ??= setTimeout(publish, SHOW_MS);
}

export function useFeed(): Feed | null {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => void listeners.delete(listener);
    },
    () => shown,
  );
}

export function resetFeed(): void {
  feed = null;
  publish();
}

export async function askStatus(): Promise<Status> {
  const before = changes;
  const status = await api.status();
  if (changes === before) take(takeStatus(feed, status));
  return status;
}

async function follow(connection: AbortController, onAlive: () => void) {
  const { signal } = connection;
  const giveUp = () => connection.abort();
  let silence = setTimeout(giveUp, SILENT_MS);
  try {
    for await (const events of readEvents(await openEvents(signal), signal)) {
      clearTimeout(silence);
      silence = setTimeout(giveUp, SILENT_MS);
      onAlive();
      for (const event of events) take(takeEvent(feed, event));
    }
  } finally {
    clearTimeout(silence);
  }
}

export function followEngine(): () => void {
  let stopped = false;
  let connection = new AbortController();
  let wait = FIRST_WAIT_MS;

  async function run() {
    while (!stopped) {
      connection = new AbortController();
      await follow(connection, () => (wait = FIRST_WAIT_MS)).catch(() => {});
      await new Promise((resolve) => setTimeout(resolve, wait));
      wait = Math.min(wait * 2, LONGEST_WAIT_MS);
    }
  }

  void run();
  return () => {
    stopped = true;
    connection.abort();
  };
}
