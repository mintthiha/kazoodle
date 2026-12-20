import type { CSSProperties } from "react";
import { FRAME_W } from "./home/slideMath";
import { useStage } from "./home/stageHooks";
import { SkitStage } from "./skits/SkitStage";
import { useSkit } from "./skits/useSkit";

interface Props {
  /** The game about to be played, whose own scene can come up here. */
  gameId: string;
}

/**
 * The join screen's backdrop: the game's hub colour across the whole window,
 * and the cast's scene playing along the bottom, the same show the hub was
 * playing (see skits/director.ts), so a scene caught on the hub carries on
 * here after Play.
 *
 * The scene is drawn in the hub's design pixels and scaled as the hub scales
 * them, so the cast is the same size on both pages.
 */
export function JoinBackdrop({ gameId }: Props) {
  const current = useSkit(gameId, true);
  // Another game's own scene, left over from the hub, has no place here.
  const showing = current?.skit.game && current.skit.game !== gameId ? null : current;
  const stage = useStage();
  // The window's width, in design pixels.
  const width = (2 * stage.left) / stage.u + FRAME_W;

  return (
    <div className="join-backdrop" aria-hidden="true">
      {showing && (
        <div className="join-floor" style={{ width, transform: `scale(${stage.u})` } as CSSProperties}>
          <SkitStage key={showing.skit.key} showing={showing} lane={{ left: 0, right: width }} floor={0} />
        </div>
      )}
    </div>
  );
}
