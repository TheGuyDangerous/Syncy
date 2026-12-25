import { useId, useRef, useState, type FormEvent, type ReactNode } from "react";
import { invoke } from "@tauri-apps/api/core";
import { disable, enable, isEnabled } from "@tauri-apps/plugin-autostart";
import {
  api,
  errorMessage,
  type AiConfigInput,
  type AiConfigView,
  type AiKind,
  type DiscoverySettings,
} from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { getThemePref, setThemePref, type ThemePref } from "../lib/theme";
import { useApi } from "../lib/useApi";
import { Badge } from "../components/Badge";
import { BrandMark } from "../components/BrandMark";
import { BusyLabel } from "../components/BusyLabel";
import { Notice } from "../components/Notice";
import { Screen } from "../components/Screen";
import { Segmented } from "../components/Segmented";
import { Select } from "../components/Select";
import { Group, SettingRow } from "../components/SettingRow";
import { Switch } from "../components/Switch";

const SECTIONS = [
  { id: "general", label: "General" },
  { id: "appearance", label: "Appearance" },
  { id: "sync", label: "Sync" },
  { id: "network", label: "Network" },
  { id: "security", label: "Security" },
  { id: "integrations", label: "Integrations" },
  { id: "about", label: "About" },
] as const;

type SectionId = (typeof SECTIONS)[number]["id"];

const THEMES: readonly { value: ThemePref; label: string }[] = [
  { value: "system", label: "System" },
  { value: "dark", label: "Dark" },
  { value: "light", label: "Light" },
];

const AI_PROVIDERS: { value: AiKind; label: string; defaultUrl: string; needsKey: boolean }[] = [
  { value: "openai", label: "OpenAI", defaultUrl: "https://api.openai.com/v1", needsKey: true },
  { value: "anthropic", label: "Anthropic", defaultUrl: "https://api.anthropic.com/v1", needsKey: true },
  {
    value: "gemini",
    label: "Google Gemini",
    defaultUrl: "https://generativelanguage.googleapis.com/v1beta",
    needsKey: true,
  },
  { value: "openrouter", label: "OpenRouter", defaultUrl: "https://openrouter.ai/api/v1", needsKey: true },
  { value: "ollama", label: "Ollama (local)", defaultUrl: "http://localhost:11434/v1", needsKey: false },
  { value: "lmstudio", label: "LM Studio (local)", defaultUrl: "http://localhost:1234/v1", needsKey: false },
  { value: "custom", label: "Custom (OpenAI-compatible)", defaultUrl: "", needsKey: false },
];

/**
 * A setting that is saved as soon as it changes. The new value shows at once and
 * goes back when saving fails. `value` is null until it is known.
 */
function useSetting<T>(load: () => Promise<T>, save: (value: T) => Promise<T>, cacheKey: string) {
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
      loaded.reload(); // so that the screen opens with the new value next time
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
    loadError: loaded.error,
    saveError,
    reload: loaded.reload,
  };
}

const loadAutostart = () => isEnabled().catch(() => false);
const saveAutostart = (on: boolean) => (on ? enable() : disable()).then(() => on);
const loadVersion = () =>
  invoke<string>("app_version").then(
    (version) => `v${version}`,
    () => "dev",
  );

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

/**
 * The assistant is a form with a Save button. Only what differs from the saved
 * settings is kept here, so the edits survive a look at another section.
 */
function useAssistant() {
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
    // "Saved." is no longer true. An error stays until the next try.
    setResult((r) => (r?.ok ? null : r));
  }

  async function run(task: "save" | "test", action: () => Promise<string>) {
    if (busy || !view) return;
    setBusy(task);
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
      // Keep what was typed while it was saving.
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
    loadError: view ? null : loaded.error,
    reload: loaded.reload,
    hasKey: view?.has_api_key ?? false,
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

function NetworkSettings({
  setting,
}: {
  setting: ReturnType<typeof useSetting<DiscoverySettings>>;
}) {
  const { value, change, loadError, saveError, reload } = setting;
  const id = useId();
  const control = (key: keyof DiscoverySettings, label: string, unknown: boolean) => (
    <Switch
      label={label}
      describedBy={id + key}
      checked={value?.[key] ?? unknown}
      disabled={!value}
      onChange={(on) => value && change({ ...value, [key]: on })}
    />
  );
  return (
    <>
      <Group>
        <SettingRow
          title="Local network"
          hint="Find devices on the same Wi-Fi automatically."
          hintId={`${id}local`}
          control={control("local", "Local network discovery", true)}
        />
        <SettingRow
          title="Internet"
          badge={<Badge>Alpha</Badge>}
          hint="Reach friends on other networks. Works when your router supports UPnP or you've forwarded the port. It doesn't work yet when both sides are behind carrier NAT."
          hintId={`${id}internet`}
          control={control("internet", "Internet discovery", false)}
        />
      </Group>
      {saveError ? (
        <Notice title="Couldn't save network settings" message={saveError} />
      ) : loadError ? (
        <Notice title="Couldn't load network settings" message={loadError} onRetry={reload} />
      ) : null}
    </>
  );
}

function AssistantSettings({ assistant }: { assistant: ReturnType<typeof useAssistant> }) {
  const { form, edit, busy, result, hasKey } = assistant;
  const hintId = useId();
  const provider = AI_PROVIDERS.find((p) => p.value === form.kind) ?? AI_PROVIDERS[0];

  function submit(e: FormEvent) {
    e.preventDefault();
    void assistant.save();
  }

  return (
    <>
      <Group>
        <SettingRow
          title="AI assistant"
          hint="Bring your own provider to explain conflicts. Off by default. Your key stays on this device and is used only when this is on."
          hintId={hintId}
          control={
            <Switch
              label="Enable AI assistant"
              describedBy={hintId}
              checked={form.enabled}
              disabled={!assistant.ready}
              onChange={(enabled) => edit({ enabled })}
            />
          }
        />
        <form onSubmit={submit}>
          {/* Off until the saved settings are known, so that Save cannot replace them with blanks. */}
          <fieldset className="settings-form" disabled={!assistant.ready}>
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
                <span className="field-label">Base URL{provider.defaultUrl ? " (optional)" : ""}</span>
                <input
                  className="input input--mono"
                  value={form.base_url}
                  onChange={(e) => edit({ base_url: e.target.value })}
                  placeholder={provider.defaultUrl || "https://your-endpoint/v1"}
                  spellCheck={false}
                  autoCapitalize="off"
                />
              </label>
              <label className="field">
                <span className="field-label">
                  API key{hasKey ? ", saved" : provider.needsKey ? "" : " (not required)"}
                </span>
                <input
                  className="input"
                  type="password"
                  value={form.api_key}
                  onChange={(e) => edit({ api_key: e.target.value })}
                  placeholder={
                    hasKey
                      ? "Leave blank to keep it"
                      : provider.needsKey
                        ? "sk-…"
                        : "Not needed for local providers"
                  }
                  autoComplete="off"
                />
              </label>
            </div>
            <div className="settings-actions">
              <div className="settings-messages" role="status">
                {result?.ok ? <p className="form-ok">{result.text}</p> : null}
                {assistant.unsaved ? <p>Not saved yet</p> : null}
              </div>
              {/* Not `disabled` while busy: that would drop the focus. */}
              <button
                type="button"
                className="btn"
                onClick={() => void assistant.test()}
                aria-disabled={busy !== null || undefined}
              >
                <BusyLabel busy={busy === "test"} idle="Test connection" working="Testing…" />
              </button>
              <button
                type="submit"
                className="btn btn--primary"
                aria-disabled={busy !== null || undefined}
              >
                <BusyLabel busy={busy === "save"} idle="Save" working="Saving…" />
              </button>
            </div>
            {/* Below the buttons, so that these stay under the pointer. */}
            {result && !result.ok ? (
              <p className="form-error" role="alert">
                {result.text}
              </p>
            ) : null}
          </fieldset>
        </form>
      </Group>
      {assistant.loadError ? (
        <Notice
          title="Couldn't load the assistant's settings"
          message={assistant.loadError}
          onRetry={assistant.reload}
        />
      ) : null}
    </>
  );
}

function Fact({ children }: { children: ReactNode }) {
  return (
    <Group>
      <p className="settings-fact">{children}</p>
    </Group>
  );
}

export default function Settings({
  initialSection,
}: NavigateProps & { initialSection?: string }) {
  const [section, setSection] = useState<SectionId>(
    () => SECTIONS.find((s) => s.id === initialSection)?.id ?? "general",
  );
  const [theme, setTheme] = useState<ThemePref>(getThemePref);
  const autostart = useSetting(loadAutostart, saveAutostart, "autostart");
  const network = useSetting(api.discovery, api.saveDiscovery, "discovery");
  const assistant = useAssistant();
  const version = useApi(loadVersion, "version").data;
  const id = useId();

  function content(): ReactNode {
    switch (section) {
      case "general":
        return (
          <>
            <Group>
              <SettingRow
                title="Start Syncy at login"
                hint="Opens Syncy when you sign in, so your folders keep syncing."
                hintId={`${id}login`}
                control={
                  <Switch
                    label="Start Syncy at login"
                    describedBy={`${id}login`}
                    checked={autostart.value ?? false}
                    disabled={autostart.value === null}
                    onChange={autostart.change}
                  />
                }
              />
            </Group>
            {autostart.saveError ? (
              <Notice title="Couldn't change this setting" message={autostart.saveError} />
            ) : null}
          </>
        );
      case "appearance":
        return (
          <Group>
            <SettingRow
              title="Theme"
              hint="Match the system, or pick one."
              control={
                <Segmented
                  label="Theme"
                  value={theme}
                  options={THEMES}
                  onChange={(pref) => {
                    setThemePref(pref);
                    setTheme(pref);
                  }}
                />
              }
            />
          </Group>
        );
      case "sync":
        return <Fact>New folders send and receive, and rescan automatically.</Fact>;
      case "network":
        return <NetworkSettings setting={network} />;
      case "security":
        return <Fact>Only devices you've accepted can connect.</Fact>;
      case "integrations":
        return <AssistantSettings assistant={assistant} />;
      case "about":
        return (
          <Group>
            <div className="settings-about">
              <BrandMark size={44} />
              <div>
                <p className="settings-about-name">
                  Syncy <span className="mono">{version}</span>
                </p>
                <p className="settings-about-line">Local-first, peer-to-peer folder sync.</p>
              </div>
            </div>
          </Group>
        );
    }
  }

  return (
    <Screen title="Settings">
      <div className="settings">
        <nav className="settings-nav" aria-label="Settings sections">
          {SECTIONS.map((s) => (
            <button
              key={s.id}
              type="button"
              className="settings-nav-item"
              aria-current={section === s.id ? "true" : undefined}
              onClick={() => setSection(s.id)}
            >
              {s.label}
            </button>
          ))}
        </nav>
        <section className="settings-body" aria-labelledby={`${id}title`}>
          <h2 className="settings-title" id={`${id}title`}>
            {SECTIONS.find((s) => s.id === section)?.label}
          </h2>
          <div className="settings-content" key={section}>
            {content()}
          </div>
        </section>
      </div>
    </Screen>
  );
}
