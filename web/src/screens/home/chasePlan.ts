// The avatars that chase each other across the hub's floor: who runs, which
// way, and how long a run takes. Pure, with no DOM and no timers, so the gags
// can be tested without a browser. Chase.tsx draws a run; useChase plays them.

import { FRAME_W } from "./slideMath";

/** How a runner holds itself. `flee` has its arms in the air (the cheer
 * picture), `chase` holds its prop out in front (the offer picture). */
export type Gait = "flee" | "chase";

export interface Runner {
  /** An index into the cast. */
  who: number;
  gait: Gait;
  /** How far behind the leader it starts, in design pixels. */
  lag: number;
}

/** What kind of run it is, so the next one can follow on from it. */
export type RunKind = "pair" | "turnabout" | "conga";

export interface Run {
  /** Counts up, so a new run remounts and its animations start over. */
  key: number;
  kind: RunKind;
  /** 1 runs left to right, -1 right to left. */
  dir: 1 | -1;
  /** The leader first. */
  runners: Runner[];
}

/** Runner picture size, in design pixels. */
export const RUNNER_SIZE = 180;
/** How far apart runners start, in design pixels. */
export const RUNNER_GAP = 230;
/** How fast everyone runs, in design pixels a second. */
export const SPEED = 340;

/** How likely the pair just seen comes back the other way, roles swapped. */
const TURNABOUT_ODDS = 0.4;
/** How likely a fresh run has three in it instead of two. */
const CONGA_ODDS = 0.2;
/** The quiet between one run leaving and the next arriving, in milliseconds. */
const GAP_MIN_MS = 1500;
const GAP_MAX_MS = 4500;

/** `count` different cast members in a random order. */
function pickDistinct(castSize: number, count: number, random: () => number): number[] {
  const pool = Array.from({ length: castSize }, (_, i) => i);
  const n = Math.min(count, castSize);
  for (let i = 0; i < n; i++) {
    const j = i + Math.floor(random() * (pool.length - i));
    [pool[i], pool[j]] = [pool[j], pool[i]];
  }
  return pool.slice(0, n);
}

/** A line of runners: the leader flees, everyone behind it gives chase. */
function line(who: number[]): Runner[] {
  return who.map((w, i) => ({ who: w, gait: i === 0 ? "flee" : "chase", lag: i * RUNNER_GAP }));
}

/**
 * The run after `prev` (null for the first). After a pair, sometimes the same
 * two come back the other way with the chaser now the one running away: the
 * old cartoon turnabout. It never turns twice in a row, so the same pair
 * cannot pace back and forth for ever. Otherwise it is a fresh pair, now and
 * then a conga of three. `random` is Math.random in the app and a fixed
 * sequence in tests.
 */
export function nextRun(prev: Run | null, castSize: number, random: () => number = Math.random): Run {
  const key = (prev?.key ?? 0) + 1;
  if (prev?.kind === "pair" && random() < TURNABOUT_ODDS) {
    const [leader, chaser] = prev.runners;
    return { key, kind: "turnabout", dir: prev.dir === 1 ? -1 : 1, runners: line([chaser.who, leader.who]) };
  }
  const dir = random() < 0.5 ? 1 : -1;
  const conga = castSize >= 3 && random() < CONGA_ODDS;
  return {
    key,
    kind: conga ? "conga" : "pair",
    dir,
    runners: line(pickDistinct(castSize, conga ? 3 : 2, random)),
  };
}

/** Where runners start and finish, in design pixels along the frame. */
export interface Track {
  from: number;
  to: number;
}

/**
 * The stretch a run covers: from just off one side of the window to just off
 * the other, measured in the frame's design pixels. A wide window shows more
 * than the frame and a phone shows only its middle, so it depends on both the
 * window's width and the scale the frame is drawn at. The extra margin keeps
 * a runner out of sight even when the layer leans with the mouse.
 */
export function trackFor(windowW: number, u: number, dir: 1 | -1): Track {
  const half = windowW / u / 2;
  const edge = half + RUNNER_SIZE / 2 + 80;
  const centre = FRAME_W / 2;
  return dir === 1 ? { from: centre - edge, to: centre + edge } : { from: centre + edge, to: centre - edge };
}

/** How long one runner takes to cross the track, in milliseconds. */
export function crossingMs(track: Track): number {
  return (Math.abs(track.to - track.from) / SPEED) * 1000;
}

/** When the last runner is off screen, in milliseconds from the run's start. */
export function runMs(run: Run, track: Track): number {
  const lastLag = Math.max(0, ...run.runners.map((r) => r.lag));
  return crossingMs(track) + (lastLag / SPEED) * 1000;
}

/** How long to wait after a run before the next one starts. */
export function gapMs(random: () => number = Math.random): number {
  return GAP_MIN_MS + random() * (GAP_MAX_MS - GAP_MIN_MS);
}
