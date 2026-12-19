import { type RefObject, useEffect } from "react";
import { easeToward, gazeAt, type Point } from "./gaze";

/** Where the faces are in the pictures, as a share of their square: the eyes all
 * sit a little under half way down. */
const FACE_X = 0.5;
const FACE_Y = 0.44;
/** Closer to a face than this share of its picture's width, and it starts to look
 * at you rather than at the cursor. */
const NEAR = 0.32;
/** Below this gap the eyes are where they want to be, and the loop stops. */
const SETTLED = 0.002;

/**
 * Makes the cast in `ref` watch the mouse. For each `.ac-fig` inside it, it writes
 * `--lx`/`--ly` (where that one looks, -1..1) and `--follow` (0 to 1, how much the
 * pupils obey that instead of their own drawn look); the SVGs turn those into how
 * far each pupil moves. The mouse leaving the window lets go, and they drift back
 * to looking wherever they were drawn looking.
 *
 * Only a mouse counts: on a phone there is no cursor to watch, and eyes jumping to
 * wherever a tap landed would look like a glitch.
 *
 * Like the hub's parallax, it runs on requestAnimationFrame and writes styles
 * directly rather than through React state, because the mouse moves far more often
 * than React needs to know about. The loop runs only while some eyes are still
 * catching up, so a still mouse costs nothing.
 */
export function useGaze(ref: RefObject<HTMLElement | null>, enabled: boolean) {
  useEffect(() => {
    const root = ref.current;
    if (!enabled || !root) return;

    let cursor: Point | null = null;
    /** Each figure's eyes as they are now, by element. */
    const now = new Map<HTMLElement, { x: number; y: number; follow: number }>();
    /** The frame waiting to run, or 0 when every pair of eyes is at rest. */
    let frame = 0;
    let last = 0;

    const tick = (time: number) => {
      const dt = last ? time - last : 16;
      last = time;
      let moving = false;
      for (const fig of root.querySelectorAll<HTMLElement>(".ac-fig")) {
        // Read every frame, not once: the figures rise, sway and duck.
        const box = fig.getBoundingClientRect();
        const face = {
          x: box.left + box.width * FACE_X,
          y: box.top + box.height * FACE_Y,
        };
        const want = cursor ? gazeAt(face, cursor, box.width * NEAR) : null;
        const cur = now.get(fig) ?? { x: 0, y: 0, follow: 0 };
        // Letting go keeps the last direction and only fades the follow, so the
        // pupils slide back to their own look rather than through the middle.
        const to = {
          x: want ? want.x : cur.x,
          y: want ? want.y : cur.y,
          follow: want ? 1 : 0,
        };
        const next = {
          x: easeToward(cur.x, to.x, dt),
          y: easeToward(cur.y, to.y, dt),
          follow: easeToward(cur.follow, to.follow, dt),
        };
        if (
          Math.abs(next.x - to.x) > SETTLED ||
          Math.abs(next.y - to.y) > SETTLED ||
          Math.abs(next.follow - to.follow) > SETTLED
        ) {
          moving = true;
        } else {
          Object.assign(next, to);
        }
        now.set(fig, next);
        fig.style.setProperty("--lx", next.x.toFixed(3));
        fig.style.setProperty("--ly", next.y.toFixed(3));
        fig.style.setProperty("--follow", next.follow.toFixed(3));
      }
      if (moving) {
        frame = requestAnimationFrame(tick);
      } else {
        frame = 0;
        last = 0;
      }
    };

    const wake = () => {
      if (!frame) frame = requestAnimationFrame(tick);
    };

    const onMove = (e: PointerEvent) => {
      if (e.pointerType !== "mouse") return;
      cursor = { x: e.clientX, y: e.clientY };
      wake();
    };
    const onLeave = () => {
      cursor = null;
      wake();
    };

    window.addEventListener("pointermove", onMove);
    document.documentElement.addEventListener("mouseleave", onLeave);
    return () => {
      window.removeEventListener("pointermove", onMove);
      document.documentElement.removeEventListener("mouseleave", onLeave);
      cancelAnimationFrame(frame);
      for (const fig of now.keys()) {
        fig.style.removeProperty("--lx");
        fig.style.removeProperty("--ly");
        fig.style.removeProperty("--follow");
      }
    };
  }, [ref, enabled]);
}
