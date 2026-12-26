import { useRef } from "react";
import { CopyButton } from "../../components/CopyButton";
import { Section } from "../../components/Section";
import { Group } from "../../components/SettingRow";

export function InviteCode({
  code,
  onCopied,
}: {
  code: string;
  onCopied: (copied: boolean) => void;
}) {
  const text = useRef<HTMLParagraphElement>(null);
  return (
    <Section title="Your invite code">
      <Group>
        <div className="devices-invite">
          <p className="setting-hint">
            Share this code with someone to connect. You both approve it once.
          </p>
          <CopyButton text={code} source={text} onDone={onCopied} />
          <p className="mono devices-code" ref={text}>
            {code}
          </p>
        </div>
      </Group>
    </Section>
  );
}
