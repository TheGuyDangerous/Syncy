import { useState } from "react";
import { api, errorMessage, type AiConfigInput, type AiConfigView } from "../../lib/api";
import { useApi } from "../../lib/useApi";

type AiForm = Omit<AiConfigInput, "api_key">;
type AiEdits = Partial<AiConfigInput>;

function formOf(view: AiConfigView | null): AiForm {
  return {
    enabled: view?.enabled ?? false,
    kind: view?.kind || "openai",
    base_url: view?.base_url ?? "",
    model: view?.model ?? "",
  };
}

export function useAssistant() {
  const loaded = useApi(api.aiConfig, "ai");
  const [saved, setSaved] = useState<AiConfigView | null>(null);
  const [edits, setEdits] = useState<AiEdits>({});
  const [busy, setBusy] = useState<"save" | "test" | null>(null);
  const [result, setResult] = useState<{ ok: boolean; text: string } | null>(null);

  const view = saved ?? loaded.data;
  const before = formOf(view);
  const form: AiConfigInput = { ...before, api_key: "", ...edits };
  const input: AiConfigInput = {
    ...form,
    base_url: form.base_url.trim(),
    model: form.model.trim(),
  };

  function edit(change: AiEdits) {
    setEdits((all) => ({ ...all, ...change }));
    setResult((r) => (r?.ok ? null : r));
  }

  async function run(task: "save" | "test", action: () => Promise<string>) {
    if (busy || !view) return;
    setBusy(task);
    setResult(null);
    try {
      setResult({ ok: true, text: await action() });
    } catch (e) {
      setResult({ ok: false, text: errorMessage(e) });
    } finally {
      setBusy(null);
    }
  }

  const save = () =>
    run("save", async () => {
      setSaved(await api.saveAiConfig(input));
      setEdits((now) => (now === edits ? {} : now));
      loaded.reload();
      return "Saved.";
    });

  const test = () =>
    run("test", async () => {
      await api.testAi(input);
      return "Connected. The provider replied.";
    });

  return {
    ready: view !== null,
    loaded,
    hasKey:
      (view?.has_api_key ?? false) &&
      input.kind === before.kind &&
      input.base_url === before.base_url,
    unsaved:
      form.api_key !== "" ||
      (Object.keys(before) as (keyof AiForm)[]).some((key) => input[key] !== before[key]),
    form,
    edit,
    busy,
    result,
    save,
    test,
  };
}

export type Assistant = ReturnType<typeof useAssistant>;
