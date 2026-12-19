// The hub slider's numbers: how far the wipe has covered the old slide, where
// each layer sits mid-change, how the stage scales to the window, and how big
// a game's name can be drawn. Pure functions with no DOM, so the feel of the
// slider can be tested without a browser.

/** The design frame everything on a slide is drawn in, in design pixels. */
export const FRAME_W = 1440;
export const FRAME_H = 900;

/** How long the old slide takes to be covered. */
export const WIPE_MS = 970;

/** How far each layer starts from home when a slide arrives, as a share of
 * the frame's width. Things further forward travel further, which is the
 * parallax: the floating pieces fly in past the name behind them. */
export const LAYER_TRAVEL = {
  word: 0.4,
  chase: 0.35,
  shadow: 0.3,
  hero: 0.15,
  pieces: 0.55,
  corner: 0.75,
} as const;

export type Layer = keyof typeof LAYER_TRAVEL;

/** How far the outgoing slide drifts while it is covered. */
const DRIFT = 0.14;

/** The coverage curve, measured from the reference: time fraction -> share of
 * the slide covered. Slow to start, a rush through the middle, a long soft
 * settle. */
const COVER_CURVE: readonly (readonly [number, number])[] = [
  [0, 0],
  [0.031, 0.006],
  [0.134, 0.012],
  [0.206, 0.023],
  [0.278, 0.047],
  [0.34, 0.07],
  [0.412, 0.105],
  [0.485, 0.158],
  [0.546, 0.246],
  [0.583, 0.55],
  [0.62, 0.825],
  [0.69, 0.9],
  [0.79, 0.94],
  [0.85, 0.956],
  [0.93, 0.975],
  [1, 1],
];

const clamp01 = (x: number) => Math.min(1, Math.max(0, x));

/** How much of the outgoing slide is covered at time fraction t (0..1),
 * smoothstepped between the measured points. */
export function coverAt(t: number): number {
  const x = clamp01(t);
  for (let i = 1; i < COVER_CURVE.length; i++) {
    const [t1, c1] = COVER_CURVE[i];
    if (x <= t1) {
      const [t0, c0] = COVER_CURVE[i - 1];
      const k = (x - t0) / (t1 - t0);
      const s = k * k * (3 - 2 * k);
      return c0 + (c1 - c0) * s;
    }
  }
  return 1;
}

/** How settled the incoming slide is at time fraction t: nothing until halfway
 * through the wipe, then an ease-out that lands at t = 0.92. */
export function arrivalAt(t: number): number {
  const k = clamp01((t - 0.5) / 0.42);
  return 1 - (1 - k) * (1 - k);
}

/** Where the outgoing slide's layers sit, in design pixels. dir is +1 going
 * forward, -1 going back; going forward the old content drifts left. */
export function driftX(t: number, dir: 1 | -1): number {
  return -dir * coverAt(t) * DRIFT * FRAME_W;
}

/** Where one of the incoming slide's layers sits, in design pixels. It starts
 * pushed towards the side it comes from and settles to 0. */
export function arriveX(t: number, dir: 1 | -1, layer: Layer): number {
  return dir * (1 - arrivalAt(t)) * LAYER_TRAVEL[layer] * FRAME_W;
}

/** The CSS clip that hides the covered part of the outgoing slide. Going
 * forward its right edge sweeps left; going back its left edge sweeps right. */
export function wipeClip(t: number, dir: 1 | -1): string {
  const pct = `${(coverAt(t) * 100).toFixed(3)}%`;
  return dir === 1 ? `inset(0 ${pct} 0 0)` : `inset(0 0 0 ${pct})`;
}

/** The direction a jump from one slide to another plays in: forward when the
 * target is to the right of where we are, back when it is to the left. */
export function directionTo(from: number, to: number): 1 | -1 {
  return to > from ? 1 : -1;
}

/** The next slide's index, wrapping at either end. */
export function wrap(i: number, count: number): number {
  return ((i % count) + count) % count;
}

/** The phone layout applies on narrow screens and on anything held upright. */
export function isPhoneLayout(w: number, h: number): boolean {
  return w <= 820 || h > w;
}

export interface Stage {
  /** Design pixels -> screen pixels. */
  u: number;
  phone: boolean;
  /** Where the frame's top-left corner lands, in screen pixels. */
  left: number;
  top: number;
  /** How much of the frame's width is actually on screen, in design pixels. */
  visibleW: number;
}

/** Fits the design frame to a window. On a desktop the whole frame fits; on a
 * phone it shows the frame's middle (the hero, the inner pieces, the name)
 * and leaves room above for the nav and below for the actions. */
export function stageFor(w: number, h: number): Stage {
  const phone = isPhoneLayout(w, h);
  const u = phone ? Math.max(0.1, Math.min(w / 640, (h - 300) / 620)) : Math.min(w / FRAME_W, h / FRAME_H);
  // On a phone the frame sits a little high, because the action block at the
  // bottom is taller than the nav at the top.
  const nudge = phone ? -20 : 0;
  return {
    u,
    phone,
    left: w / 2 - (FRAME_W / 2) * u,
    top: h / 2 - (FRAME_H / 2) * u + nudge,
    visibleW: Math.min(FRAME_W, w / u),
  };
}

/** Poppins' cap height and where its baseline sits in a line box of
 * line-height 1, both as a share of the font size. */
const CAP = 0.698;
const ASCENT = 1.05;
const CONTENT = 1.4;
/** The cap line every name is centred on, in design pixels, on a desktop. A
 * phone lifts it above the hero: the covers are wide cards, and centred behind
 * one a name on a narrow screen would vanish. */
export const CAP_CENTRE = 403.5;
export const PHONE_CAP_CENTRE = 215;
const MAX_SIZE = 445;
const LOOSE = 0.005;
const TIGHT = -0.035;
/** The size below which a two-word name is worth splitting over two lines. */
const SPLIT_BELOW = 260;
/** Two stacked lines may not grow taller than this, or they would crowd the
 * nav above and the actions below. */
const TWO_LINE_MAX = 280;
const TWO_LINE_HEIGHT = 0.92;

export interface WordFit {
  lines: string[];
  /** Font size in design pixels. */
  size: number;
  /** Letter spacing, in em. */
  spacing: number;
  lineHeight: number;
  /** The text box's top edge, in design pixels. */
  top: number;
}

/** Measures how wide a string is drawn in the name's font at 100px, from its
 * ink's left edge to its right. Supplied by the caller (a canvas in the app,
 * a stub in tests). */
export type InkMeasure = (text: string) => number;

/** One line's size: the default size if it fits with room to spare, otherwise
 * tighter tracking and the size that fills `limit` exactly. */
function fitLine(text: string, ink100: number, limit: number): { size: number; spacing: number } {
  const gaps = Math.max(0, [...text].length - 1);
  const widthAt = (size: number, spacing: number) => (ink100 / 100) * size + spacing * size * gaps;
  if (widthAt(MAX_SIZE, LOOSE) <= limit * 0.95) return { size: MAX_SIZE, spacing: LOOSE };
  const perPx = ink100 / 100 + TIGHT * gaps;
  return { size: Math.min(MAX_SIZE, limit / perPx), spacing: TIGHT };
}

/** Where the baseline sits from the top of a line box, in em. */
const baselineIn = (lineHeight: number) => (lineHeight - CONTENT) / 2 + ASCENT;

/** Sizes a game's name to fill the frame without leaving it, centred on the
 * same cap line whatever its length. A long two-word name goes on two lines
 * rather than shrinking to a sliver. */
export function fitWord(name: string, measure: InkMeasure, limit: number, capCentre = CAP_CENTRE): WordFit {
  const one = fitLine(name, measure(name), limit);
  const words = name.split(" ");
  if (one.size < SPLIT_BELOW && words.length >= 2) {
    // Split where the two halves come out closest in length.
    let best = 1;
    for (let i = 1; i < words.length; i++) {
      const diff = Math.abs(words.slice(0, i).join(" ").length - words.slice(i).join(" ").length);
      const bestDiff = Math.abs(words.slice(0, best).join(" ").length - words.slice(best).join(" ").length);
      if (diff < bestDiff) best = i;
    }
    const lines = [words.slice(0, best).join(" "), words.slice(best).join(" ")];
    const fits = lines.map((l) => fitLine(l, measure(l), limit));
    const size = Math.min(TWO_LINE_MAX, ...fits.map((f) => f.size));
    const spacing = fits.some((f) => f.spacing === TIGHT) ? TIGHT : LOOSE;
    if (size > one.size) {
      const lh = TWO_LINE_HEIGHT;
      // Centre the block between the first line's cap top and the second
      // line's baseline.
      const firstBaseline = capCentre + (CAP * size - lh * size) / 2;
      return {
        lines,
        size,
        spacing,
        lineHeight: lh,
        top: firstBaseline - baselineIn(lh) * size,
      };
    }
  }
  const baseline = capCentre + (CAP * one.size) / 2;
  return {
    lines: [name],
    ...one,
    lineHeight: 1,
    top: baseline - baselineIn(1) * one.size,
  };
}

/** WCAG relative luminance of a #rrggbb colour. */
function luminance(hex: string): number {
  const n = parseInt(hex.slice(1), 16);
  const channel = (v: number) => {
    const s = v / 255;
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * channel((n >> 16) & 255) + 0.7152 * channel((n >> 8) & 255) + 0.0722 * channel(n & 255);
}

/** Whether small white text reads on this backdrop. Most game colours are
 * light, so the nav and actions get a deep shade of the backdrop instead; the
 * giant name stays white either way, because it is decoration the tab and the
 * heading already say in words. */
export function whiteReadsOn(hex: string): boolean {
  return 1.05 / (luminance(hex) + 0.05) >= 4.5;
}

/** Where a pointer sits in a w x h window, from -1 (left, top) to 1 (right,
 * bottom), 0 being the middle. A pointer outside the window counts as being on
 * its edge, so a cursor dragged past the edge never throws a layer further. */
export function pointerUnit(x: number, y: number, w: number, h: number): { x: number; y: number } {
  const unit = (v: number, size: number) => (size > 0 ? Math.max(-1, Math.min(1, (v / size) * 2 - 1)) : 0);
  return { x: unit(x, w), y: unit(y, h) };
}

/** How long the cursor parallax takes to close half the gap to the cursor. */
export const PARALLAX_HALF_LIFE_MS = 110;

/** Moves `from` part of the way toward `to`, by how much time has passed
 * (`dtMs`), so the layers trail the cursor at the same pace on a 60Hz screen
 * and a 144Hz one. */
export function easeToward(from: number, to: number, dtMs: number, halfLifeMs = PARALLAX_HALF_LIFE_MS): number {
  return to + (from - to) * Math.pow(0.5, Math.max(0, dtMs) / halfLifeMs);
}
