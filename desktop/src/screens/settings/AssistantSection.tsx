import { useId, type FormEvent } from "react";
import { LoadError } from "../../components/Notice";
import { Group, SettingRow } from "../../components/SettingRow";
import { Switch } from "../../components/Switch";
import { AssistantActions } from "./AssistantActions";
import { AssistantFields } from "./AssistantFields";
import type { Assistant } from "./useAssistant";

export function AssistantSection({ assistant }: { assistant: Assistant }) {
  const hintId = useId();

  function submit(e: FormEvent) {
    e.preventDefault();
    void assistant.save();
  }

  return (
    <>
      <Group>
        <SettingRow
          title="AI assistant"
          hint="Bring your own provider to explain conflicts and logs. Off by default. Your key stays on this device and is used only when this is on."
          hintId={hintId}
          control={
            <Switch
              label="Enable AI assistant"
              describedBy={hintId}
              checked={assistant.form.enabled}
              disabled={!assistant.ready}
              onChange={(enabled) => assistant.edit({ enabled })}
            />
          }
        />
        <form onSubmit={submit}>
          <fieldset className="settings-form" disabled={!assistant.ready}>
            <AssistantFields assistant={assistant} />
            <AssistantActions assistant={assistant} />
          </fieldset>
        </form>
      </Group>
      {assistant.ready ? null : (
        <LoadError what="the assistant's settings" from={assistant.loaded} />
      )}
    </>
  );
}
