import { useCallback, useMemo, useState } from "react";
import type { Device } from "../../lib/api";

export type Rank = 0 | 1 | 2 | 3;
export const HAS_FOLDERS = 0;
export const ASKING = 1;
export const NOTHING_SHARED = 2;
export const NO_ANSWER = 3;

export function useFriendOrder(friends: Device[], held: boolean) {
  const [ranks, setRanks] = useState<Record<string, Rank>>({});
  const onFirstAnswer = useCallback(
    (id: string, rank: Rank) => setRanks((all) => (id in all ? all : { ...all, [id]: rank })),
    [],
  );

  const known = friends
    .map((f) => f.id)
    .sort()
    .join();
  const sorted = useMemo(() => {
    const rank = (f: Device) => ranks[f.id] ?? ASKING;
    return [...friends].sort((a, b) => rank(a) - rank(b)).map((f) => f.id);
  }, [known, ranks]);

  const [order, setOrder] = useState(sorted);
  if (!held && order !== sorted) setOrder(sorted);

  const place = (f: Device) => {
    const at = order.indexOf(f.id);
    return at < 0 ? order.length : at;
  };
  return { ordered: [...friends].sort((a, b) => place(a) - place(b)), onFirstAnswer };
}
