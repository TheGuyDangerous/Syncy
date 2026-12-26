import { useCallback, useState } from "react";
import type { Navigate, View } from "../lib/navigation";
import { clearSelection } from "../lib/pageHabits";

export interface Place {
  view: View;
  section?: string;
  visit: number;
}

export function usePlace() {
  const [place, setPlace] = useState<Place>({ view: "dashboard", visit: 0 });

  const navigate = useCallback<Navigate>((view, section) => {
    clearSelection();
    setPlace((p) => {
      if (p.view !== view) return { view, section, visit: p.visit + 1 };
      return section && section !== p.section ? { ...p, section } : p;
    });
  }, []);

  return { place, navigate };
}
