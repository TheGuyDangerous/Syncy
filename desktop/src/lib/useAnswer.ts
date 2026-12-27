import { useState } from "react";
import type { Answer, NumberedAnswer } from "../components/Explanation";
import { errorMessage } from "./api";

export function useAnswer(question: () => Promise<{ text: string }>) {
  const [busy, setBusy] = useState(false);
  const [answer, setAnswer] = useState<NumberedAnswer | null>(null);

  async function ask() {
    if (busy) return;
    setBusy(true);
    const show = (next: Answer) => setAnswer((old) => ({ ...next, id: (old?.id ?? 0) + 1 }));
    try {
      const { text } = await question();
      show({ kind: "text", text });
    } catch (e) {
      const text = errorMessage(e);
      show(text.includes("disabled") ? { kind: "off" } : { kind: "error", text });
    } finally {
      setBusy(false);
    }
  }

  return { busy, answer, ask };
}
