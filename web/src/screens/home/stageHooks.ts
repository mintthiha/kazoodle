import { useEffect, useState } from "react";
import { type Stage, stageFor } from "./slideMath";

/** The window's size as a fitted stage, kept current as the window changes
 * (a phone turning sideways, a laptop window being dragged). */
export function useStage(): Stage {
  const [stage, setStage] = useState(() => stageFor(window.innerWidth, window.innerHeight));
  useEffect(() => {
    const onResize = () => setStage(stageFor(window.innerWidth, window.innerHeight));
    window.addEventListener("resize", onResize);
    return () => window.removeEventListener("resize", onResize);
  }, []);
  return stage;
}

/** Whether the person has asked their device for less motion. */
export function useReducedMotion(): boolean {
  const query = "(prefers-reduced-motion: reduce)";
  const [reduced, setReduced] = useState(() => window.matchMedia(query).matches);
  useEffect(() => {
    const mq = window.matchMedia(query);
    const onChange = () => setReduced(mq.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);
  return reduced;
}

/** After this long the hub stops waiting for its fonts and shows itself in
 * whatever it has. A slow font must never hide the games. */
const FONT_WAIT_MS = 3000;

/** Becomes true once the slider's fonts have loaded, or once waiting for them
 * has gone on long enough. Names are measured, and the opening plays, only
 * then: a name sized in a fallback font would come out the wrong size. */
export function useFontsReady(): boolean {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    let live = true;
    const done = () => {
      if (live) setReady(true);
    };
    const timer = setTimeout(done, FONT_WAIT_MS);
    // Asked for by name: a font is only fetched once something uses it, and
    // the canvas that measures names does not count.
    Promise.all([document.fonts.load('700 100px "Poppins"'), document.fonts.load('800 51px "Baloo 2"')])
      .then(() => document.fonts.ready)
      .then(done, done);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, []);
  return ready;
}

let canvas: HTMLCanvasElement | undefined;

/** How wide a string's ink is in the name font at 100px. */
export function measureInk(text: string): number {
  canvas ??= document.createElement("canvas");
  const ctx = canvas.getContext("2d");
  if (!ctx) return text.length * 57.6;
  ctx.font = '700 100px "Poppins", system-ui, sans-serif';
  const m = ctx.measureText(text);
  return m.actualBoundingBoxLeft + m.actualBoundingBoxRight;
}
