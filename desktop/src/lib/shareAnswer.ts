/** After this long, a request without an answer no longer holds up the next one. */
export const GIVE_UP_MS = 5 * 60_000;

/**
 * Lets several parts of the window use one answer: whoever asks while a request
 * is running, or within `freshMs` after its answer, gets the same one. For
 * questions that are a lot of work for the engine. Errors are not kept.
 */
export function shareAnswer<T>(ask: () => Promise<T>, freshMs: number) {
  let last: { answer: Promise<T>; until: number } | null = null;

  function get(): Promise<T> {
    if (last && Date.now() < last.until) return last.answer;
    const mine = { answer: ask(), until: Date.now() + GIVE_UP_MS };
    last = mine;
    mine.answer.then(
      () => {
        mine.until = Date.now() + freshMs;
      },
      () => {
        if (last === mine) last = null;
      },
    );
    return mine.answer;
  }

  /** What was asked before is out of date now. */
  function forget() {
    last = null;
  }

  return { get, forget };
}
