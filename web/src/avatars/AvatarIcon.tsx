import type { CSSProperties } from "react";
import type { Character } from "./cast";
import "./avatarIcon.css";

// A character as a profile picture: its face on its own colour. Decorative,
// because a name is always written beside it. It is as big as --icon says.
export function AvatarIcon({ character }: { character: Character }) {
  return (
    <span className="avatar-icon" aria-hidden="true" style={{ "--avatar": character.colour } as CSSProperties}>
      <img src={character.icon} alt="" draggable={false} />
    </span>
  );
}
