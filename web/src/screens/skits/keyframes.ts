// Turns a scene's script (skits.ts) into Web Animations keyframes for
// SkitStage. Pure, so the arithmetic can be tested without a browser.
//
// Most tracks run the length of the whole scene, with each keyframe's offset
// being its time over the scene's duration. Every animation of a scene is
// then started at the scene's own start time, wherever and whenever it is
// drawn, which is what keeps every copy of a scene in step.

import {
  type Actor,
  type Facing,
  type Flight,
  type Jump,
  type Leg,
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

/** An actor's jumps, all scene long: on the floor except while jumping. */
export function jumpFrames(jumps: Jump[], duration: number): Keyframe[] {
  const ground = (t: number, easing = "linear"): Keyframe => ({
    offset: t / duration,
    transform: "translateY(0px)",
    easing,
  });
  const frames: Keyframe[] = [ground(0)];
  for (const j of jumps) {
    frames.push(ground(j.t0, RISE));
    frames.push({ offset: (j.t0 + j.t1) / 2 / duration, transform: `translateY(${-j.height}px)`, easing: FALL });
    frames.push(ground(j.t1));
  }
  frames.push(ground(duration));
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
  const frames: Keyframe[] = actor.poses.map((p) => ({
    offset: p.t / duration,
    opacity: p.value === pose ? 1 : 0,
    easing: HOLD,
  }));
  frames.push({ offset: 1, opacity: frames.at(-1)?.opacity ?? 0 });
  return frames;
}

/** Knocked back and shaken by a hit. Runs once, from the moment it lands. */
export const HIT_FRAMES: Keyframe[] = [
  { transform: "none" },
  { transform: "translateX(-10px) rotate(-9deg) scale(1.06, 0.94)", offset: 0.25 },
  { transform: "translateX(7px) rotate(5deg)", offset: 0.6 },
  { transform: "none" },
];
export const HIT_MS = 420;

/** A thrown thing: straight across, and up and down along its arc. The apex
 * comes earlier when it lands lower than it started, as a real throw's does. */
export function flightFrames(f: Flight, lane: Lane): { x: Keyframe[]; y: Keyframe[] } {
  const up = Math.sqrt(Math.max(0, f.apex - f.from.y));
  const down = Math.sqrt(Math.max(0, f.apex - f.to.y));
  const peak = up + down > 0 ? up / (up + down) : 0.5;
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
