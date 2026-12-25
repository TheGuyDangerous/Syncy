import { useSyncExternalStore } from "react";

export type EngineState = "connecting" | "online" | "offline";

// The engine needs a moment after the app starts. Until this much time has
// passed without an answer, that is normal and not an error.
const START_GRACE_MS = 10_000;

let state: EngineState = "connecting";
let starting = true;
const listeners = new Set<() => void>();

function set(next: EngineState) {
  if (next === state) return;
  state = next;
  for (const listener of listeners) listener();
}

/** Called for every request: did the engine answer? The last result decides. */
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

/** For tests: back to the moment the app starts. */
export function resetEngine(): void {
  clearTimeout(grace);
  starting = true;
  set("connecting");
  grace = setTimeout(endGrace, START_GRACE_MS);
}
