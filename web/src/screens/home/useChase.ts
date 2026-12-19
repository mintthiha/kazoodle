import { useEffect, useRef, useState } from "react";
import { CAST } from "../../avatars/cast";
import { type Run, gapMs, nextRun, runMs, trackFor } from "./chasePlan";

/** The first run waits for the opening to finish (HomeScreen). */
const FIRST_RUN_MS = 1600;

/**
 * Plays the hub's chase: one run at a time, then a quiet gap, then the next.
 * Returns the run on screen, or null between runs and when `enabled` is false
 * (reduced motion asks for no decoration that moves).
 *
 * The run's own movement is CSS animation; this only decides when to swap in
 * the next one. It needs the window's width and the frame's scale to know how
 * long a run lasts, and reads them through a ref so a resize does not restart
 * the timer.
 */
export function useChase(enabled: boolean, u: number): Run | null {
  const [run, setRun] = useState<Run | null>(null);
  const scale = useRef(u);
  useEffect(() => {
    scale.current = u;
  }, [u]);

  useEffect(() => {
    if (!enabled) return;
    let prev: Run | null = null;
    /** The one timer waiting: either for a run to finish or for a gap to end. */
    let timer = 0;

    const start = () => {
      const next = nextRun(prev, CAST.length);
      prev = next;
      setRun(next);
      const ms = runMs(next, trackFor(window.innerWidth, scale.current, next.dir));
      timer = window.setTimeout(rest, ms);
    };
    const rest = () => {
      setRun(null);
      timer = window.setTimeout(start, gapMs());
    };

    timer = window.setTimeout(start, FIRST_RUN_MS);
    return () => window.clearTimeout(timer);
  }, [enabled]);

  // A run left over from before motion was turned off is not shown.
  return enabled ? run : null;
}
