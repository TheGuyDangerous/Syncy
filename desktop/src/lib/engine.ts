import { useSyncExternalStore } from "react";

export type EngineState = "connecting" | "online" | "offline";

const START_GRACE_MS = 10_000;

let state: EngineState = "connecting";
let starting = true;
const listeners = new Set<() => void>();

function set(next: EngineState) {
  if (next === state) return;
  state = next;
  for (const listener of listeners) listener();
}

export function reportEngine(answered: boolean): void {
  if (answered) {
    starting = false;
    set("online");
  } else if (!starting) {
    set("offline");
  }
}

function endGrace() {
  if (!starting) return;
  starting = false;
  set("offline");
}

let grace = setTimeout(endGrace, START_GRACE_MS);

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function engineState(): EngineState {
  return state;
}

export function useEngine(): EngineState {
  return useSyncExternalStore(subscribe, engineState);
}

export function resetEngine(): void {
  clearTimeout(grace);
  starting = true;
  set("connecting");
  grace = setTimeout(endGrace, START_GRACE_MS);
}
