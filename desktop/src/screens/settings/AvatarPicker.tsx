import { Icon } from "../../components/Icon";
import {
  AVATAR_ICONS,
  AVATAR_TONES,
  editProfile,
  type AvatarIcon,
  type AvatarTone,
} from "../../lib/profile";
import { RadioTiles } from "./RadioTiles";

export function AvatarPicker({ icon, tone }: { icon: AvatarIcon; tone: AvatarTone }) {
  return (
    <div className="avatar-picker">
      <RadioTiles
        label="Avatar"
        kind="icon"
        options={AVATAR_ICONS}
        value={icon}
        onChange={(next) => editProfile({ icon: next })}
        render={(name) => <Icon name={name} size={20} />}
      />
      <RadioTiles
        label="Background"
        kind="tone"
        options={AVATAR_TONES}
        value={tone}
        onChange={(next) => editProfile({ tone: next })}
        render={(name) => <span className={`tone-dot tone--${name}`} />}
      />
    </div>
  );
}
