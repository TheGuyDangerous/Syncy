import { Select } from "../../components/Select";
import type { AiKind } from "../../lib/api";
import { AI_PROVIDERS } from "./providers";
import type { Assistant } from "./useAssistant";

export function AssistantFields({ assistant }: { assistant: Assistant }) {
  const { form, edit, hasKey } = assistant;
  const provider = AI_PROVIDERS.find((p) => p.value === form.kind) ?? AI_PROVIDERS[0];
  const { defaultUrl, needsKey } = provider;
  const keyNote = hasKey ? ", saved" : needsKey ? "" : " (not required)";
  const keyExample = hasKey
    ? "Leave blank to keep it"
    : needsKey
      ? "sk-…"
      : "Not needed for local providers";

  return (
    <div className="settings-fields">
      <div className="field">
        <span className="field-label">Provider</span>
        <Select
          value={form.kind}
          onChange={(kind) => edit({ kind: kind as AiKind })}
          options={AI_PROVIDERS}
          ariaLabel="Provider"
        />
      </div>
      <label className="field">
        <span className="field-label">Model</span>
        <input
          className="input input--mono"
          value={form.model}
          onChange={(e) => edit({ model: e.target.value })}
          placeholder="gpt-4o-mini"
          spellCheck={false}
          autoCapitalize="off"
        />
      </label>
      <label className="field">
        <span className="field-label">Base URL{defaultUrl ? " (optional)" : ""}</span>
        <input
          className="input input--mono"
          value={form.base_url}
          onChange={(e) => edit({ base_url: e.target.value })}
          placeholder={defaultUrl || "https://your-endpoint/v1"}
          spellCheck={false}
          autoCapitalize="off"
        />
      </label>
      <label className="field">
        <span className="field-label">API key{keyNote}</span>
        <input
          className="input"
          type="password"
          value={form.api_key}
          onChange={(e) => edit({ api_key: e.target.value })}
          placeholder={keyExample}
          autoComplete="off"
        />
      </label>
    </div>
  );
}
