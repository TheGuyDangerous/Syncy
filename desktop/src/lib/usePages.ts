import { useEffect, useRef, useState } from "react";
import { errorMessage } from "./api";
import { joinPage, lastOf, PAGE, type Known } from "./pages";
import { useApi, useRefresh } from "./useApi";

const REFRESH_MS = 10_000;

export function usePages<T extends { id: number }>(
  name: string,
  filter: string,
  load: (filter: string, before?: string) => Promise<T[]>,
) {
  const first = useApi(async () => ({ filter, items: await load(filter) }), name);
  const { data, reload } = first;
  const [known, setKnown] = useState<Known<T> | null>(() => data && joinPage(null, data));
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const asked = useRef(filter);

  useRefresh(first, REFRESH_MS);
  useEffect(() => {
    if (data) setKnown((old) => joinPage(old, data));
  }, [data]);
  useEffect(() => {
    if (asked.current === filter) return;
    asked.current = filter;
    setProblem(null);
    reload();
  }, [filter, reload]);

  const shown = known?.filter === filter ? known : null;

  async function older() {
    const last = lastOf(shown?.items ?? [])?.id;
    if (busy || last === undefined) return;
    setBusy(true);
    setProblem(null);
    try {
      const items = await load(filter, String(last));
      setKnown((old) =>
        old?.filter === filter && lastOf(old.items)?.id === last
          ? { filter, items: [...old.items, ...items], end: items.length < PAGE }
          : old,
      );
    } catch (e) {
      setProblem(errorMessage(e));
    } finally {
      setBusy(false);
    }
  }

  return { first, items: shown?.items ?? null, more: shown !== null && !shown.end, older, busy, problem };
}
