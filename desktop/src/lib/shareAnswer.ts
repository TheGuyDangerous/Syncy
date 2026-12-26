export const GIVE_UP_MS = 5 * 60_000;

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

  function forget() {
    last = null;
  }

  return { get, forget };
}
