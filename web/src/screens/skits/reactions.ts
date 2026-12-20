// What each of the cast does when someone taps it. Every one has its own, to
// go with the line it has on the profile page. Pure data, like the scenes.
//
// A reaction plays on boxes of its own (SkitStage.tsx), on top of whatever the
// scene has the character doing, so a tap never knocks a scene out of step.

import { FALL, RISE, about } from "./keyframes";
import type { Mark } from "./skits";

export interface Reaction {
  duration: number;
  /** Moves the character and its speech bubble together. */
  lift?: Keyframe[];
  /** Turns, squashes or fades the picture alone, so the bubble stays readable. */
  turn?: Keyframe[];
  /** Arms in the air for the length of it. */
  cheer: boolean;
  mark: Mark;
}

const FLOOR = "translateY(0px)";

/** One leap and back down, squashing as it lands. */
function leap(height: number): Pick<Reaction, "lift" | "turn"> {
  return {
    lift: [
      { offset: 0, transform: FLOOR },
      { offset: 0.16, transform: FLOOR, easing: RISE },
      { offset: 0.5, transform: `translateY(${-height}px)`, easing: FALL },
      { offset: 0.84, transform: FLOOR },
      { offset: 1, transform: FLOOR },
    ],
    turn: [
      { offset: 0, transform: "scale(1)" },
      { offset: 0.12, transform: "scale(1.16, 0.78)" },
      { offset: 0.26, transform: "scale(0.92, 1.1)" },
      { offset: 0.8, transform: "scale(0.96, 1.05)" },
      { offset: 0.88, transform: "scale(1.14, 0.84)" },
      { offset: 1, transform: "scale(1)" },
    ],
  };
}

/** Back and forth between two transforms, ending at rest. */
function shake(a: string, b: string, times: number): Keyframe[] {
  const middle = Array.from({ length: times * 2 }, (_, i) => ({ transform: i % 2 === 0 ? a : b }));
  return [{ transform: "none" }, ...middle, { transform: "none" }];
}

export const REACTIONS: Record<string, Reaction> = {
  // Plays the kazoo at you.
  duck: {
    duration: 1000,
    cheer: true,
    mark: "note",
    turn: shake("rotate(-9deg) scale(1.04, 0.97)", "rotate(9deg) scale(0.97, 1.04)", 2),
  },
  // Sir Hops.
  frog: { duration: 950, cheer: true, mark: { text: "!" }, ...leap(230) },
  // Just wants a hug.
  cactus: {
    duration: 1200,
    cheer: true,
    mark: "heart",
    turn: shake("rotate(-7deg) scale(1.07)", "rotate(7deg) scale(1.07)", 2),
  },
  // Frightened out of sight for a moment.
  ghost: {
    duration: 1300,
    cheer: true,
    mark: { text: "!!!" },
    lift: [
      { offset: 0, transform: FLOOR, easing: "ease-out" },
      { offset: 0.14, transform: "translateY(-70px)" },
      { offset: 0.6, transform: "translateY(-60px)", easing: "ease-in-out" },
      { offset: 1, transform: FLOOR },
    ],
    turn: [
      { offset: 0, opacity: 1 },
      { offset: 0.14, opacity: 1 },
      { offset: 0.4, opacity: 0.12 },
      { offset: 0.65, opacity: 0.12 },
      { offset: 1, opacity: 1 },
    ],
  },
  // Up out of a toaster.
  toast: { duration: 850, cheer: true, mark: { text: "POP!" }, ...leap(150) },
  // Ate the remote. Very pleased about it.
  monster: {
    duration: 900,
    cheer: true,
    mark: { text: "!?" },
    lift: [
      { offset: 0, transform: FLOOR, easing: RISE },
      { offset: 0.5, transform: "translateY(-110px)", easing: FALL },
      { offset: 1, transform: FLOOR },
    ],
    turn: [{ transform: about(0) }, { transform: about(360) }],
  },
  // Turns its back on you, and thinks better of it.
  cat: {
    duration: 1500,
    cheer: false,
    mark: { text: "…" },
    turn: [
      { offset: 0, transform: "scaleX(1)" },
      { offset: 0.12, transform: "scaleX(-1)" },
      { offset: 0.86, transform: "scaleX(-1)" },
      { offset: 1, transform: "scaleX(1)" },
    ],
  },
  // Always cold.
  penguin: {
    duration: 1000,
    cheer: false,
    mark: "flake",
    turn: shake("translateX(-5px)", "translateX(5px)", 8),
  },
};
