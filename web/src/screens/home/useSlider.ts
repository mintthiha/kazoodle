import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { readStored, writeStored } from "../../storage";
import { type Layer, WIPE_MS, arriveX, directionTo, driftX, wipeClip, wrap } from "./slideMath";

const AUTOPLAY_MS = 2600;
/** How long any touch, click or key holds autoplay off. */
const HANDS_OFF_MS = 6000;
/** A drag shorter than this, or more up-down than sideways, is not a swipe. */
const SWIPE_PX = 45;
/** Holds "off" on a device where someone has stopped autoplay. */
const AUTOPLAY_KEY = "pg.hub.autoplay";

export interface Slider {
  /** The slide the nav and actions describe. It changes the moment a change
   * starts, so the tab underline and the Play button lead the wipe. */
  active: number;
  /** Whether a person put this slide on screen, or stopped the slides on it,
   * rather than autoplay passing through. */
  chosen: boolean;
  /** Hands each slide's element to the slider, which owns its visibility,
   * clip and layer positions from then on. */
  slideRef: (i: number) => (el: HTMLElement | null) => void;
  /** A person asked for this slide: go there, and hold autoplay off. */
  goTo: (to: number) => void;
  step: (dir: 1 | -1) => void;
  onStagePointerDown: (e: React.PointerEvent) => void;
  /** Whether the slides change on their own. Off stays off on this device. */
  autoplay: boolean;
  toggleAutoplay: () => void;
  /** Keeps autoplay from moving on for as long as it is set. */
  hold: (on: boolean) => void;
}

/** Moves one slide's layers sideways, each layer by its own distance. */
function placeLayers(slide: HTMLElement, x: (layer: Layer) => number) {
  for (const el of slide.querySelectorAll<HTMLElement>("[data-layer]")) {
    el.style.transform = `translateX(${x(el.dataset.layer as Layer)}px)`;
  }
}

/** Shows slide `shown` alone, at rest: no clip, no offsets, every other slide
 * hidden. visibility: hidden also takes a slide out of the tab order and the
 * accessibility tree, so a screen reader only ever meets the current game. */
function settle(slides: (HTMLElement | null)[], shown: number) {
  slides.forEach((el, i) => {
    if (!el) return;
    el.style.visibility = i === shown ? "visible" : "hidden";
    el.style.zIndex = i === shown ? "2" : "0";
    el.style.clipPath = "";
    placeLayers(el, () => 0);
  });
}

/** The hub's slide show: the panel wipe between games, autoplay, arrow keys
 * and swipes.
 *
 * The wipe runs on requestAnimationFrame, writing styles straight onto the
 * slide elements, not through React state. Sixty React renders a second of
 * eight slides would be wasted work for something only the compositor needs
 * to know about. React state holds only `active`, which the nav reads. */
export function useSlider(count: number, reducedMotion: boolean): Slider {
  const [active, setActive] = useState(0);
  const [autoplay, setAutoplay] = useState(() => readStored(() => localStorage, AUTOPLAY_KEY) !== "off");

  /** Whether the slide on show was asked for by a person. */
  const [picked, setPicked] = useState(false);
  /** Set while something on the slide wants autoplay to wait. */
  const held = useRef(false);
  const hold = useCallback((on: boolean) => {
    held.current = on;
  }, []);

  const slides = useRef<(HTMLElement | null)[]>([]);
  /** The slide that is on screen at rest. Differs from `active` only mid-wipe. */
  const current = useRef(0);
  /** Set while a wipe is playing. Requests that arrive then are dropped. */
  const busy = useRef(false);
  /** The animation frame waiting to run, so unmounting can cancel it. */
  const frame = useRef(0);
  /** When a person last touched anything, for autoplay to stay out of the way. */
  const lastTouch = useRef(-Infinity);

  const slideRef = useCallback(
    (i: number) => (el: HTMLElement | null) => {
      slides.current[i] = el;
    },
    [],
  );

  // Before the first paint, so no slide ever flashes on top of the first.
  useLayoutEffect(() => {
    settle(slides.current, current.current);
  }, []);

  // Stop a wipe that is mid-flight when the hub unmounts.
  useEffect(() => () => cancelAnimationFrame(frame.current), []);

  const change = useCallback(
    (to: number, dir: 1 | -1) => {
      const from = current.current;
      if (busy.current || to === from) return;
      const a = slides.current[from];
      const b = slides.current[to];
      if (!a || !b) return;
      setActive(to);

      if (reducedMotion) {
        current.current = to;
        settle(slides.current, to);
        return;
      }

      busy.current = true;
      // The new slide waits underneath, the old one stays on top and is
      // wiped away to reveal it.
      b.style.visibility = "visible";
      b.style.zIndex = "1";
      a.style.zIndex = "2";

      const start = performance.now();
      const tick = (now: number) => {
        const t = (now - start) / WIPE_MS;
        a.style.clipPath = wipeClip(t, dir);
        placeLayers(a, () => driftX(t, dir));
        placeLayers(b, (layer) => arriveX(t, dir, layer));
        if (t < 1) {
          frame.current = requestAnimationFrame(tick);
          return;
        }
        current.current = to;
        busy.current = false;
        settle(slides.current, to);
      };
      frame.current = requestAnimationFrame(tick);
    },
    [reducedMotion],
  );

  const touched = () => {
    lastTouch.current = performance.now();
  };

  const goTo = useCallback(
    (to: number) => {
      touched();
      setPicked(true);
      change(to, directionTo(current.current, to));
    },
    [change],
  );

  // Arrows and swipes wrap round, and keep their own direction while doing
  // so: "next" from the last game plays forwards into the first.
  const step = useCallback(
    (dir: 1 | -1) => {
      touched();
      setPicked(true);
      change(wrap(current.current + dir, count), dir);
    },
    [change, count],
  );

  const toggleAutoplay = useCallback(() => {
    const on = !autoplay;
    setAutoplay(on);
    writeStored(() => localStorage, AUTOPLAY_KEY, on ? null : "off");
    // Asking for the slides to move is the opposite of hands off, so a tap
    // just before it must not keep them still.
    if (on) {
      lastTouch.current = -Infinity;
      setPicked(false);
    }
  }, [autoplay]);

  // Autoplay. Stopping it removes the interval. While it runs, the checks
  // inside decide whether a tick does anything.
  useEffect(() => {
    if (!autoplay) return;
    const id = setInterval(() => {
      if (document.visibilityState !== "visible") return;
      if (performance.now() - lastTouch.current < HANDS_OFF_MS) return;
      if (held.current) return;
      setPicked(false);
      change(wrap(current.current + 1, count), 1);
    }, AUTOPLAY_MS);
    return () => clearInterval(id);
  }, [autoplay, change, count]);

  // The arrow keys do what the arrow buttons do.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "ArrowLeft") step(-1);
      if (e.key === "ArrowRight") step(1);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [step]);

  // A swipe starts on the stage but may end anywhere, even over a button or
  // off the window's edge, so the end is heard on the window.
  const swipeFrom = useRef<{ x: number; y: number } | null>(null);
  useEffect(() => {
    const onUp = (e: PointerEvent) => {
      const from = swipeFrom.current;
      swipeFrom.current = null;
      if (!from) return;
      const dx = e.clientX - from.x;
      const dy = e.clientY - from.y;
      if (Math.abs(dx) > SWIPE_PX && Math.abs(dx) > Math.abs(dy)) step(dx < 0 ? 1 : -1);
      else touched();
    };
    window.addEventListener("pointerup", onUp);
    return () => window.removeEventListener("pointerup", onUp);
  }, [step]);

  const onStagePointerDown = useCallback((e: React.PointerEvent) => {
    swipeFrom.current = { x: e.clientX, y: e.clientY };
  }, []);

  return {
    active,
    chosen: picked || !autoplay,
    slideRef,
    goTo,
    step,
    onStagePointerDown,
    autoplay,
    toggleAutoplay,
    hold,
  };
}
