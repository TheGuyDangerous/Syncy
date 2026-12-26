import type { Direction } from "../../lib/api";

export const DIRECTIONS: Record<Direction, { label: string; help: string }> = {
  sendreceive: { label: "Send & receive", help: "Changes go both ways." },
  sendonly: {
    label: "Send only",
    help: "Your changes go out. Changes by others don't come in.",
  },
  receiveonly: {
    label: "Receive only",
    help: "Changes by others come in. Yours don't go out.",
  },
};

export const DIRECTION_OPTIONS = Object.entries(DIRECTIONS).map(([value, { label }]) => ({
  value,
  label,
}));
