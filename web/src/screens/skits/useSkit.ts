import { useEffect, useSyncExternalStore } from "react";
import { CAST } from "../../avatars/cast";
import { useReducedMotion } from "../../motion";
import { type Showing, createDirector } from "./director";

/** The page's animation clock, which every scene's animations are started on. */
export function animationNow(): number {
  return Number(document.timeline.currentTime ?? performance.now());
}

/** The one show for the whole app: the hub and the join screen both watch it. */
const director = createDirector({ cast: CAST.map((c) => c.id), now: animationNow });

const noWatch = () => () => {};
const nothing = () => null;

/** The scene on stage, or null between scenes. `game` is the game on screen and
 * `chosen` whether a person picked it (see Director.visit). A scene that
 * belongs to one game has its `skit.game` set and is drawn only there. A device set to reduce motion
 * gets no show at all, and does not keep one running. */
export function useSkit(game: string, chosen: boolean): Showing | null {
  const reduced = useReducedMotion();
  const showing = useSyncExternalStore(
    reduced ? noWatch : director.subscribe,
    reduced ? nothing : director.getSnapshot,
  );
  // After the subscription above, so that the show is already running.
  useEffect(() => director.visit(game, chosen), [game, chosen]);
  return showing;
}
