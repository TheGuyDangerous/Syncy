import { useRef, useState } from "react";
import { errorMessage } from "../../lib/api";
import { useApi } from "../../lib/useApi";

export function useSetting<T>(load: () => Promise<T>, save: (value: T) => Promise<T>, cacheKey: string) {
  const loaded = useApi(load, cacheKey);
  const [chosen, setChosen] = useState<{ value: T } | null>(null);
  const [saveError, setSaveError] = useState<string | null>(null);
  const latest = useRef(0);

  async function change(value: T) {
    const id = ++latest.current;
    setChosen({ value });
    setSaveError(null);
    try {
      const saved = await save(value);
      if (id !== latest.current) return;
      setChosen({ value: saved });
      loaded.reload();
    } catch (e) {
      if (id !== latest.current) return;
      setChosen(null);
      loaded.reload();
      setSaveError(errorMessage(e));
    }
  }

  return {
    value: chosen ? chosen.value : loaded.data,
    change,
    saveError,
    loaded,
  };
}
