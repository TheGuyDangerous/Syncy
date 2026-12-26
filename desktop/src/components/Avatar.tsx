import type { AvatarIcon, AvatarTone } from "../lib/profile";
import { Icon } from "./Icon";

export function Avatar({
  icon,
  tone,
  size,
}: {
  icon: AvatarIcon;
  tone: AvatarTone;
  size: number;
}) {
  return (
    <span className={`avatar tone--${tone}`} style={{ width: size, height: size }}>
      <Icon name={icon} size={Math.round((size * 0.56) / 2) * 2} />
    </span>
  );
}
