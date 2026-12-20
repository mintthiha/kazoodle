import { useSyncExternalStore } from "react";
import { CAST } from "../../avatars/cast";
import { useReducedMotion } from "../../motion";
import { type Showing, createDirector } from "./director";

/** The page's animation clock, which every scene's animations are started on. */
export function animationNow(): number {
  return Number(document.timeline.currentTime ?? performance.now());
}

/** The one show for the whole app: the hub and the join screen both watch it. */
const director = createDirector({ castSize: CAST.length, now: animationNow });

const noWatch = () => () => {};
const nothing = () => null;

/** The scene on stage, or null between scenes. A device set to reduce motion
 * gets no show at all, and does not keep one running. */
export function useSkit(): Showing | null {
  const reduced = useReducedMotion();
  return useSyncExternalStore(reduced ? noWatch : director.subscribe, reduced ? nothing : director.getSnapshot);
}
