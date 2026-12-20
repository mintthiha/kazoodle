// Moves that several scenes share: coming on in a pair, cheering, throwing
// something across, and going off again.

import { type Flight, Part, type Point, SPOTS, type Skit, type Spot, WALK_MS } from "./skits";

/** The parts of a scene its writer fills in. */
export type Script = Pick<Skit, "duration" | "actors" | "flights">;

/** Two walk on from either side, to stand and face each other from WALK_MS on. */
export function facingPair([a, b]: number[]): [Part, Part] {
  return [
    new Part(a, "offL").walk(0, WALK_MS, SPOTS[0]).face(WALK_MS, "right"),
    new Part(b, "offR").walk(0, WALK_MS, SPOTS[1]).face(WALK_MS, "left"),
  ];
}

/** Both walk off the way they came, from t, and the scene is over. */
export function walkOff(sides: [Part, Part], t: number, flights: Flight[] = []): Script {
  const end = t + WALK_MS;
  sides[0].walk(t, end, "offL");
  sides[1].walk(t, end, "offR");
  return { duration: end, actors: sides.map((s) => s.done(end)), flights };
}

/** Two happy jumps with the arms up, 1000ms from start to finish. */
export function celebrate(who: Part, t: number) {
  who
    .pose(t, "cheer")
    .jump(t, 420, 75)
    .jump(t + 480, 420, 75)
    .pose(t + 1000, "offer");
}

/** A throw across the stage from one of the pair at the other, let go at t0. */
export function toss(from: 0 | 1, t0: number, ms: number, kind: Flight["kind"], splat = false): Flight {
  const toward = from === 0 ? 1 : -1;
  return {
    t0,
    t1: t0 + ms,
    from: { at: SPOTS[from], dx: toward * 55, y: 110 },
    to: { at: SPOTS[1 - from], dx: -toward * 15, y: 95 },
    apex: 230,
    kind,
    splat,
  };
}

/** Something that stays where it is from t0 until t1. */
export function rest(kind: Flight["kind"], t0: number, t1: number, at: Point): Flight {
  return { t0, t1, from: at, to: at, apex: at.y, kind, splat: false };
}

/** Something carried along by a walker that goes between two spots, held dx to
 * one side of it and y above the floor. */
export function carry(
  kind: Flight["kind"],
  [t0, t1]: [number, number],
  [from, to]: [Spot, Spot],
  { dx, y }: { dx: number; y: number },
): Flight {
  return { t0, t1, from: { at: from, dx, y }, to: { at: to, dx, y }, apex: y, kind, splat: false };
}
