// Turns a scene's script (skits.ts) into Web Animations keyframes for
// SkitStage. Pure, so the arithmetic can be tested without a browser.
//
// Most tracks run the length of the whole scene, with each keyframe's offset
// being its time over the scene's duration. Every animation of a scene is
// then started at the scene's own start time, wherever and whenever it is
// drawn, which is what keeps every copy of a scene in step.

import {
  type Actor,
  type Change,
  type Facing,
  type Flight,
  type Jump,
  type Leg,
  type Move,
  type Net,
  type Pose,
  type Spot,
  SIZE,
} from "./skits";

/** The stretch of the stage a scene plays across: its visible left and right
 * edges, in the stage's own pixels. */
export interface Lane {
  left: number;
  right: number;
}

/** How far past an edge "off screen" is, from a character's middle: far
 * enough that none of it shows, even when the layer leans with the mouse. */
export const MARGIN = SIZE / 2 + 80;

/** A hop's length when walking. A walk is a whole number of hops. */
const HOP_MS = 300;
/** How far a walker leans into its walk. */
const LEAN_DEG = 7;
/** How long a net takes to come up or go down. */
export const NET_MS = 300;

/** A thrown thing's two halves, as the curves of a parabola: slowing on the
 * way up, speeding up on the way down. */
export const RISE = "cubic-bezier(0.33, 0.67, 0.67, 1)";
export const FALL = "cubic-bezier(0.33, 0, 0.67, 0.33)";
/** Holds each keyframe's value until the next one: a switch, not a fade. */
const HOLD = "steps(1, end)";

/** Where a spot is on the lane, nudged by dx. */
export function place(lane: Lane, at: Spot, dx = 0): number {
  if (at === "offL") return lane.left - MARGIN + dx;
  if (at === "offR") return lane.right + MARGIN + dx;
  return lane.left + at * (lane.right - lane.left) + dx;
}

/** Where an actor is across the screen, all scene long. Its box is SIZE wide
 * and placed by its left edge, so its middle lands on the spot. */
export function walkFrames(legs: Leg[], duration: number, lane: Lane): Keyframe[] {
  const x = (at: Spot) => `translateX(${place(lane, at) - SIZE / 2}px)`;
  return legs.flatMap((l) => [
    { offset: l.t0 / duration, transform: x(l.from) },
    { offset: l.t1 / duration, transform: x(l.to) },
  ]);
}

/** When something thrown from one height to another is at its highest, as a
 * share of the way through: earlier when it lands lower than it started, as a
 * real throw's is. */
function peakAt(from: number, apex: number, to: number): number {
  const up = Math.sqrt(Math.max(0, apex - from));
  const down = Math.sqrt(Math.max(0, apex - to));
  return up + down > 0 ? up / (up + down) : 0.5;
}

/** An actor's jumps, all scene long. Between them it stays at the height the
 * last one landed at: the floor, unless it landed on something. */
export function jumpFrames(jumps: Jump[], duration: number): Keyframe[] {
  const at = (t: number, y: number, easing = "linear"): Keyframe => ({
    offset: t / duration,
    // "-0px" is valid but reads badly.
    transform: `translateY(${y === 0 ? 0 : -y}px)`,
    easing,
  });
  let level = 0;
  const frames: Keyframe[] = [at(0, level)];
  for (const j of jumps) {
    const peak = j.t0 + (j.t1 - j.t0) * peakAt(level, j.height, j.to);
    frames.push(at(j.t0, level, RISE), at(peak, j.height, FALL), at(j.t1, j.to));
    level = j.to;
  }
  frames.push(at(duration, level));
  return frames;
}

/** The hops of each walk: when each starts, and how many hops of what length
 * fit in it. */
export function hopRuns(legs: Leg[]): { delay: number; duration: number; iterations: number }[] {
  return legs
    .filter((l) => l.hop && l.t1 > l.t0)
    .map((l) => {
      const iterations = Math.max(1, Math.round((l.t1 - l.t0) / HOP_MS));
      return { delay: l.t0, duration: (l.t1 - l.t0) / iterations, iterations };
    });
}

/** The picture's own turn: which way it faces, and its lean while walking. */
export function lookFrames(actor: Actor, duration: number, lane: Lane): Keyframe[] {
  const times = [...new Set([0, ...actor.legs.map((l) => l.t0), ...actor.facings.map((f) => f.t)])]
    .filter((t) => t < duration)
    .sort((a, b) => a - b);
  const facingAt = (t: number): Facing => actor.facings.filter((f) => f.t <= t).at(-1)?.value ?? "left";
  const leanAt = (t: number) => {
    const leg = actor.legs.find((l) => l.t0 <= t && t < l.t1);
    if (!leg?.hop) return 0;
    return Math.sign(place(lane, leg.to) - place(lane, leg.from)) * LEAN_DEG;
  };
  // Mirrored after it is leaned, so the lean always points the way it walks.
  // The pictures are drawn holding their prop out on their left, so facing
  // right is the mirror image.
  const look = (t: number) => `rotate(${leanAt(t)}deg) scaleX(${facingAt(t) === "right" ? -1 : 1})`;
  const frames: Keyframe[] = times.map((t) => ({ offset: t / duration, transform: look(t), easing: HOLD }));
  frames.push({ offset: 1, transform: look(times.at(-1) ?? 0) });
  return frames;
}

/** When one of an actor's two pictures shows. Both are drawn, one over the
 * other, and only one is ever visible: the other's arms and prop would show
 * through round the edges. */
export function poseFrames(actor: Actor, duration: number, pose: Pose): Keyframe[] {
  return shownFrames(actor.poses, pose, duration);
}

/** Shows a thing for as long as a track of changes is at its value, and hides
 * it the rest of the time, with no fade. */
export function shownFrames<T>(changes: Change<T>[], value: T, duration: number): Keyframe[] {
  const frames: Keyframe[] = changes.map((c) => ({
    offset: c.t / duration,
    opacity: c.value === value ? 1 : 0,
    easing: HOLD,
  }));
  frames.push({ offset: 1, opacity: frames.at(-1)?.opacity ?? 0 });
  return frames;
}

/** How long a speech bubble takes to open, and to close. */
const BUBBLE_MS = 130;

/** A speech bubble that is up for `ms`: it opens out of the head, holds, and
 * closes again. */
export function bubbleFrames(ms: number): Keyframe[] {
  const edge = Math.min(0.4, BUBBLE_MS / ms);
  return [
    { offset: 0, transform: "scale(0.2)", opacity: 0, easing: "ease-out" },
    { offset: edge, transform: "scale(1)", opacity: 1 },
    { offset: 1 - edge, transform: "scale(1)", opacity: 1, easing: "ease-in" },
    { offset: 1, transform: "scale(0.6)", opacity: 0 },
  ];
}

/** Knocked back and shaken by a hit. Runs once, from the moment it lands. */
export const HIT_FRAMES: Keyframe[] = [
  { transform: "none" },
  { transform: "translateX(-10px) rotate(-9deg) scale(1.06, 0.94)", offset: 0.25 },
  { transform: "translateX(7px) rotate(5deg)", offset: 0.6 },
  { transform: "none" },
];
export const HIT_MS = 420;

/** Turned about the middle of the body. The boxes turn about the feet, so the
 * picture is lifted by half its height round the turn. */
export const about = (deg: number) => `translateY(-76px) rotate(${deg}deg) translateY(76px)`;

/** A move of the whole body. Each starts and ends standing normally, so that it
 * can be dropped in anywhere. */
export function moveFrames({ kind, dir }: Pick<Move, "kind" | "dir">): Keyframe[] {
  switch (kind) {
    case "slip": {
      // Over backwards: the feet go on ahead and the head is left behind.
      const tip = (offset: number, y: number, deg: number, easing = "linear"): Keyframe => ({
        offset,
        transform: `translateY(${y}px) rotate(${-deg * dir}deg)`,
        easing,
      });
      return [
        tip(0, 0, 0, "ease-out"),
        tip(0.14, -95, 55, "ease-in"),
        tip(0.28, -42, 90, "ease-out"),
        tip(0.34, -54, 84, "ease-in"),
        tip(0.4, -42, 90),
        tip(0.78, -42, 90, "ease-in"),
        tip(0.9, -30, 30, "ease-out"),
        tip(1, 0, 0),
      ];
    }
    case "flip":
      return [{ transform: about(0) }, { transform: about(360 * dir) }];
    case "flat":
      return [
        { offset: 0, transform: "scale(1, 1)" },
        { offset: 0.05, transform: "scale(1.4, 0.13)" },
        { offset: 0.1, transform: "scale(1.3, 0.2)" },
        { offset: 0.15, transform: "scale(1.4, 0.13)" },
        { offset: 0.78, transform: "scale(1.4, 0.13)", easing: "ease-out" },
        { offset: 0.87, transform: "scale(0.82, 1.24)" },
        { offset: 0.94, transform: "scale(1.08, 0.92)" },
        { offset: 1, transform: "scale(1, 1)" },
      ];
    case "duck":
      return [
        { offset: 0, transform: "scale(1, 1)", easing: "ease-out" },
        { offset: 0.2, transform: "scale(1.16, 0.62)" },
        { offset: 0.75, transform: "scale(1.16, 0.62)", easing: "ease-in" },
        { offset: 1, transform: "scale(1, 1)" },
      ];
    case "charred":
      return [
        { offset: 0, filter: "brightness(0.22) saturate(0.3)" },
        { offset: 0.8, filter: "brightness(0.22) saturate(0.3)" },
        { offset: 1, filter: "brightness(1) saturate(1)" },
      ];
    case "dangle":
      return [0, -16, 14, -14, 16, -10, 0].map((deg) => ({ transform: about(deg * dir), easing: "ease-in-out" }));
  }
}

/** A thrown thing: straight across, up and down along its arc, and growing. */
export function flightFrames(f: Flight, lane: Lane): { x: Keyframe[]; y: Keyframe[]; grow: Keyframe[] } {
  const peak = peakAt(f.from.y, f.apex, f.to.y);
  return {
    x: [
      { transform: `translateX(${place(lane, f.from.at, f.from.dx)}px)` },
      { transform: `translateX(${place(lane, f.to.at, f.to.dx)}px)` },
    ],
    y: [
      { offset: 0, transform: `translateY(${-f.from.y}px)`, easing: RISE },
      { offset: peak, transform: `translateY(${-f.apex}px)`, easing: FALL },
      { offset: 1, transform: `translateY(${-f.to.y}px)` },
    ],
    grow: (f.scale ?? [1, 1]).map((n) => ({ transform: `scale(${n})` })),
  };
}

/** A net, all scene long: flat, then up, then flat again. */
export function netFrames(net: Net, duration: number): Keyframe[] {
  const at = (t: number, scale: number, easing = "linear"): Keyframe => ({
    offset: Math.min(1, t / duration),
    transform: `scaleY(${scale})`,
    easing,
  });
  return [
    at(0, 0),
    at(net.up, 0, "ease-out"),
    at(net.up + NET_MS, 1),
    at(net.down, 1, "ease-in"),
    at(net.down + NET_MS, 0),
    at(duration, 0),
  ];
}
