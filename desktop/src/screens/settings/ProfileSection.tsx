import { useId, useState } from "react";
import { Avatar } from "../../components/Avatar";
import { Group } from "../../components/SettingRow";
import { editProfile, NAME_MAX, useProfile } from "../../lib/profile";
import { AvatarPicker } from "./AvatarPicker";
import { DeviceIdGroup } from "./DeviceIdGroup";

export function ProfileSection() {
  const { name, icon, tone } = useProfile();
  const [nameless] = useState(name.trim() === "");
  const helpId = useId();
  return (
    <>
      <Group>
        <div className="profile-card">
          <Avatar icon={icon} tone={tone} size={64} />
          <div className="field">
            <label className="field-label" htmlFor={`${helpId}name`}>
              Name
            </label>
            <input
              id={`${helpId}name`}
              className="input"
              dir="auto"
              value={name}
              onChange={(e) => editProfile({ name: e.target.value })}
              maxLength={NAME_MAX}
              placeholder="Your name"
              autoFocus={nameless}
              aria-describedby={helpId}
              spellCheck={false}
              autoComplete="off"
            />
            <p className="field-help" id={helpId}>
              Shown in the sidebar. Your name and avatar stay on this device and are not sent to
              friends.
            </p>
          </div>
        </div>
        <AvatarPicker icon={icon} tone={tone} />
      </Group>
      <DeviceIdGroup />
    </>
  );
}
