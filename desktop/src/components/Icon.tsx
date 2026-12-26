import { actionIcons } from "../icons/actions";
import { avatarIcons } from "../icons/avatars";
import type { Glyph } from "../icons/glyph";
import { navIcons } from "../icons/nav";

const glyphs = { ...navIcons, ...actionIcons, ...avatarIcons };

export type IconName = keyof typeof glyphs;

const linePx = (size: number) => (size > 20 ? 1.5 : 1.25);

export function Icon({
  name,
  size = 16,
  bold = false,
}: {
  name: IconName;
  size?: number;
  bold?: boolean;
}) {
  const { line, dots, solid }: Glyph = glyphs[name];
  const width = (linePx(size) * 24) / size;
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
      {bold && solid ? (
        <path d={solid} fill="currentColor" />
      ) : (
        <g
          fill="none"
          stroke="currentColor"
          strokeWidth={width}
          strokeLinecap="round"
          strokeLinejoin="round"
        >
          <path d={line} />
          {dots ? <path d={dots} strokeWidth={width * 1.33} /> : null}
        </g>
      )}
    </svg>
  );
}
