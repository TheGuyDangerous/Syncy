import type { ReactNode } from "react";

/** For exceptions such as "Paused". A normal state needs no badge. */
export function Badge({ children }: { children: ReactNode }) {
  return <span className="badge">{children}</span>;
}
