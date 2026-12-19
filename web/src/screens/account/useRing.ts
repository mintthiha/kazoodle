import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type PointerEvent,
  type RefObject,
} from "react";
import {
  between,
  ease,
  type Formation,
  lerp,
  type Place,
  placeIn,
  settleTurn,
  turnTo,
  wrap,
} from "./ring";

const TURN_MS = 700;
const FOLD_MS = 800;
/** A press that moves less than this is a tap. */
const TAP_PX = 8;
/** A drag longer than this is meant, even if it is not halfway to the next one. */
const SWIPE_PX = 40;

interface Options {
  count: number;
  /** Who is at the front to begin with. */
  start: number;
  formation: Formation;
  reducedMotion: boolean;
  /** The character at the front was tapped. */
  onTapFront: () => void;
}

export interface Ring {
  /** Who is at the front. It changes as a turn starts, so the words and the
   * colour lead the movement. */
  active: number;
  floorRef: RefObject<HTMLDivElement | null>;
  figureRef: (i: number) => (el: HTMLElement | null) => void;
  goTo: (i: number) => void;
  step: (dir: 1 | -1) => void;
  onPointerDown: (e: PointerEvent) => void;
}

/** Moves the cast: turning the ring, dragging it, and changing formation.
 *
 * Like the hub's slider it writes styles straight onto the elements from
 * requestAnimationFrame. React only hears about who is at the front. */
export function useRing({
  count,
  start,
  formation,
  reducedMotion,
  onTapFront,
}: Options): Ring {
  const [active, setActive] = useState(start);
  const floorRef = useRef<HTMLDivElement>(null);
  const figures = useRef<(HTMLElement | null)[]>([]);

  // Everything that changes from frame to frame.
  const motion = useRef({
    formation,
    wide: false,
    /** Where the ring is now, and the turn it is making. */
    turn: start,
    turnFrom: start,
    turnGoal: start,
    turnAt: -Infinity,
    /** Where everyone was when the formation last changed, and when that was. */
    foldFrom: [] as Place[],
    foldAt: -Infinity,
    shown: [] as Place[],
    drag: null as { x: number; y: number; turn: number; moved: boolean } | null,
    frame: 0,
  });

  const draw = useCallback(
    (now: number) => {
      const m = motion.current;
      const fold = ease((now - m.foldAt) / FOLD_MS);
      if (!m.drag)
        m.turn = lerp(m.turnFrom, m.turnGoal, ease((now - m.turnAt) / TURN_MS));
      for (let i = 0; i < count; i++) {
        const goal = placeIn(m.formation, i, m.turn, count, m.wide);
        const p =
          fold < 1 && m.foldFrom[i] ? between(m.foldFrom[i], goal, fold) : goal;
        m.shown[i] = p;
        const el = figures.current[i];
        if (!el) continue;
        const x = `calc(var(--ring) * ${p.x.toFixed(4)})`;
        const y = `calc(var(--s) * ${(-p.y).toFixed(4)})`;
        el.style.transform = `translate(${x}, ${y}) scale(${p.scale.toFixed(4)})`;
        el.style.opacity = p.opacity.toFixed(3);
        // In steps, because redrawing a blur costs more than moving a picture.
        const blur = Math.round(p.blur * 2) / 2;
        el.style.filter = blur > 0 ? `blur(${blur}px)` : "";
        el.style.zIndex = String(p.z + 1);
      }
    },
    [count],
  );

  /** Draws until everything has arrived. */
  const wake = useCallback(() => {
    const m = motion.current;
    if (m.frame) return;
    const tick = (now: number) => {
      draw(now);
      const moving = now - m.turnAt < TURN_MS || now - m.foldAt < FOLD_MS;
      m.frame = moving ? requestAnimationFrame(tick) : 0;
    };
    m.frame = requestAnimationFrame(tick);
  }, [draw]);

  useEffect(() => {
    const m = motion.current;
    return () => {
      cancelAnimationFrame(m.frame);
      m.frame = 0;
    };
  }, []);

  // A floor that changes shape may change who stands where.
  useLayoutEffect(() => {
    const floor = floorRef.current;
    if (!floor) return;
    const measure = () => {
      // Everything on the floor is sized from these two (stage.css).
      floor.style.setProperty("--w", `${floor.clientWidth}px`);
      floor.style.setProperty("--h", `${floor.clientHeight}px`);
      motion.current.wide = floor.clientWidth > floor.clientHeight * 2.4;
      draw(performance.now());
    };
    measure(); // before the first paint, so nobody is seen out of place
    const watcher = new ResizeObserver(measure);
    watcher.observe(floor);
    return () => watcher.disconnect();
  }, [draw]);

  useLayoutEffect(() => {
    const m = motion.current;
    if (m.formation === formation) return;
    m.formation = formation;
    m.drag = null;
    m.foldFrom = [...m.shown];
    m.foldAt = reducedMotion ? -Infinity : performance.now();
    wake();
  }, [formation, reducedMotion, wake]);

  /** Starts a turn from wherever the ring is, even halfway through another. */
  const turnRing = useCallback(
    (goal: number) => {
      const m = motion.current;
      m.drag = null;
      m.turnFrom = m.turn;
      m.turnGoal = goal;
      m.turnAt = reducedMotion ? -Infinity : performance.now();
      setActive(wrap(goal, count));
      wake();
    },
    [count, reducedMotion, wake],
  );

  // Both count from where the ring is going, not from where it is, so two quick
  // taps on an arrow move two.
  const goTo = useCallback(
    (i: number) => turnRing(turnTo(motion.current.turnGoal, i, count)),
    [count, turnRing],
  );
  const step = useCallback(
    (dir: 1 | -1) => turnRing(motion.current.turnGoal + dir),
    [turnRing],
  );

  useEffect(() => {
    if (formation !== "ring") return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "ArrowLeft") step(-1);
      if (e.key === "ArrowRight") step(1);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [formation, step]);

  const onPointerDown = useCallback((e: PointerEvent) => {
    const m = motion.current;
    if (m.formation !== "ring" || !e.isPrimary || e.button !== 0) return;
    m.drag = { x: e.clientX, y: e.clientY, turn: m.turn, moved: false };
  }, []);

  // A drag starts on the floor but may go anywhere, so the rest of it is heard on
  // the window.
  useEffect(() => {
    const onMove = (e: globalThis.PointerEvent) => {
      const m = motion.current;
      const floor = floorRef.current;
      if (!m.drag || !floor || !e.isPrimary) return;
      const dx = e.clientX - m.drag.x;
      if (!m.drag.moved && Math.abs(dx) < TAP_PX) return;
      m.drag.moved = true;
      // About what it takes for the next character to follow the finger in.
      m.turn = m.drag.turn - dx / Math.min(floor.clientWidth * 0.45, 320);
      setActive(wrap(Math.round(m.turn), count));
      wake();
    };
    const onEnd = (e: globalThis.PointerEvent) => {
      const m = motion.current;
      const floor = floorRef.current;
      if (!m.drag || !floor || !e.isPrimary) return;
      const { x, y, turn, moved } = m.drag;
      if (moved) {
        turnRing(
          settleTurn(
            Math.round(turn),
            m.turn,
            Math.abs(e.clientX - x) > SWIPE_PX,
          ),
        );
        return;
      }
      turnRing(m.turnGoal); // carry on with whatever the press interrupted
      // A cancel means the browser took the press over, to scroll the page.
      if (e.type === "pointercancel" || Math.abs(e.clientY - y) > TAP_PX)
        return;
      // Pictures overlap and are mostly empty, so a tap is judged by where it
      // is: the middle is the one in front, either side turns the ring that way.
      const box = floor.getBoundingClientRect();
      const reach = Math.min(box.width * 0.25, box.height * 0.4);
      const off = x - (box.left + box.width / 2);
      if (Math.abs(off) > reach) step(off > 0 ? 1 : -1);
      else onTapFront();
    };
    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", onEnd);
    window.addEventListener("pointercancel", onEnd);
    return () => {
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", onEnd);
      window.removeEventListener("pointercancel", onEnd);
    };
  }, [count, onTapFront, step, turnRing, wake]);

  const figureRef = useCallback(
    (i: number) => (el: HTMLElement | null) => {
      figures.current[i] = el;
    },
    [],
  );

  return { active, floorRef, figureRef, goTo, step, onPointerDown };
}
