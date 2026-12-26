import { useState } from "react";
import type { Device, Folder } from "../../lib/api";
import { FriendSection } from "./FriendSection";
import { useFriendOrder } from "./useFriendOrder";

export function FriendList({
  friends,
  mine,
  onAdded,
}: {
  friends: Device[];
  mine: Folder[];
  onAdded: () => void;
}) {
  const [pointerInside, setPointerInside] = useState(false);
  const [focusInside, setFocusInside] = useState(false);
  const { ordered, onFirstAnswer } = useFriendOrder(friends, pointerInside || focusInside);
  const mineById = new Map(mine.map((f) => [f.id, f]));

  return (
    <div
      className="sharing-friends"
      onPointerEnter={() => setPointerInside(true)}
      onPointerLeave={() => setPointerInside(false)}
      onFocus={() => setFocusInside(true)}
      onBlur={(e) => {
        if (e.target !== document.activeElement && !e.currentTarget.contains(e.relatedTarget)) {
          setFocusInside(false);
        }
      }}
    >
      {ordered.map((f) => (
        <FriendSection
          key={f.id}
          friend={f}
          mine={mineById}
          onFirstAnswer={onFirstAnswer}
          onAdded={onAdded}
        />
      ))}
    </div>
  );
}
