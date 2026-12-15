import { type RefObject, useEffect } from "react";
import { easeToward, pointerUnit } from "./slideMath";

/** Below this gap the layers are where the cursor wants them, and the loop stops. */
const SETTLED = 0.0005;

/** Makes the slides lean toward the mouse. It writes the cursor's place as
 * `--mx` and `--my` (each -1..1, 0 in the middle) onto `ref`'s element, and
 * home.css turns those into how far each layer shifts and the hero tilts.
 *
 * Only a mouse counts. A finger on a phone already swipes the slides, and a
 * layer jumping to wherever a tap landed would look like a glitch.
 *
 * Like the wipe (useSlider), this runs on requestAnimationFrame and writes
 * styles directly rather than through React state: the cursor moves far more
 * often than anything React needs to know about. The loop only runs while the
 * layers are still catching up with the cursor, so a still mouse costs nothing. */
export function useParallax(ref: RefObject<HTMLElement | null>, enabled: boolean) {
  useEffect(() => {
    const el = ref.current;
    if (!enabled || !el) return;

    const target = { x: 0, y: 0 };
    const now = { x: 0, y: 0 };
    /** The frame waiting to run, or 0 when the layers are at rest. */
    let frame = 0;
    let last = 0;

    const write = () => {
      el.style.setProperty("--mx", now.x.toFixed(4));
      el.style.setProperty("--my", now.y.toFixed(4));
    };

    const tick = (time: number) => {
      // The first frame after a rest has no previous one: count it as one 60Hz frame.
      const dt = last ? time - last : 16;
      last = time;
      now.x = easeToward(now.x, target.x, dt);
      now.y = easeToward(now.y, target.y, dt);
      if (Math.abs(now.x - target.x) < SETTLED && Math.abs(now.y - target.y) < SETTLED) {
        now.x = target.x;
        now.y = target.y;
        write();
        frame = 0;
        last = 0;
        return;
      }
      write();
      frame = requestAnimationFrame(tick);
    };

    const aim = (x: number, y: number) => {
      target.x = x;
      target.y = y;
      if (!frame) frame = requestAnimationFrame(tick);
    };

    const onMove = (e: PointerEvent) => {
      if (e.pointerType !== "mouse") return;
      const p = pointerUnit(e.clientX, e.clientY, window.innerWidth, window.innerHeight);
      aim(p.x, p.y);
    };
    // The mouse left the window: drift back to the middle rather than freezing
    // leaning toward wherever it went out.
    const onLeave = () => aim(0, 0);

    window.addEventListener("pointermove", onMove);
    document.documentElement.addEventListener("mouseleave", onLeave);
    return () => {
      window.removeEventListener("pointermove", onMove);
      document.documentElement.removeEventListener("mouseleave", onLeave);
      cancelAnimationFrame(frame);
      el.style.removeProperty("--mx");
      el.style.removeProperty("--my");
    };
  }, [ref, enabled]);
}
