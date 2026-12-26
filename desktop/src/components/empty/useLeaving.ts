import { useEffect, useState } from "react";

export const LEAVE_MS = 160;

export function useLeaving(empty: boolean) {
  const [shown, setShown] = useState(empty);

  useEffect(() => {
    if (empty) {
      setShown(true);
      return;
    }
    const gone = window.setTimeout(() => setShown(false), LEAVE_MS);
    return () => window.clearTimeout(gone);
  }, [empty]);

  return { empty: empty || shown, leaving: shown && !empty };
}
