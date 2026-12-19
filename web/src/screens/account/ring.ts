// Where each character stands. Pure functions with no DOM, so the feel of the
// carousel can be tested without a browser.

/** How the cast is arranged: a group photo, a ring that turns, or one alone with
 * everyone else off to the sides. */
export type Formation = "photo" | "ring" | "solo";

/** Where one character stands. */
export interface Place {
  /** Across the floor: 0 is the middle, 1 and -1 the edges of the ring. */
  x: number;
  /** Up from the floor, as a share of a full-size character. */
  y: number;
  scale: number;
  opacity: number;
  /** In pixels. */
  blur: number;
  /** Who is in front of whom: higher is nearer. */
  z: number;
}

export const lerp = (a: number, b: number, t: number) => a + (b - a) * t;

/** i brought into 0..count-1, however many times round it has gone. */
export const wrap = (i: number, count: number) => ((i % count) + count) % count;

/** Fast away, soft landing, and never past the end. */
export function ease(t: number): number {
  const left = 1 - Math.min(1, Math.max(0, t));
  return 1 - left * left * left;
}

/** The turn that brings character `to` to the front, the short way round. A turn
 * counts characters and never wraps, so going from the last to the first is one
 * step on and not a whole ring back. */
export function turnTo(turn: number, to: number, count: number): number {
  const ahead = wrap(to - turn, count);
  return turn + (ahead > count / 2 ? ahead - count : ahead);
}

/** Where a drag comes to rest: on the nearest character, but always on a new one
 * if it was long enough to be meant. */
export function settleTurn(from: number, turn: number, meant: boolean): number {
  const nearest = Math.round(turn);
  if (nearest !== from || !meant || turn === from) return nearest;
  return from + Math.sign(turn - from);
}

/** Where character i stands when the ring has turned to `turn`. `wide` is for a
 * floor with room for everyone side by side. */
export function placeIn(
  formation: Formation,
  i: number,
  turn: number,
  count: number,
  wide: boolean,
): Place {
  switch (formation) {
    case "photo":
      return inPhoto(i, count, wide);
    case "ring":
      return inRing(i, turn, count);
    case "solo":
      return alone(i, turn, count);
  }
}

/** One row where there is room for one, and two on a phone. */
function inPhoto(i: number, count: number, wide: boolean): Place {
  const still = { opacity: 1, blur: 0 };
  if (wide)
    return {
      ...still,
      x: lerp(-1.05, 1.05, i / (count - 1)),
      y: 0,
      scale: 0.5,
      z: i,
    };
  const front = i % 2 === 0;
  const column = Math.floor(i / 2) / (count / 2 - 1);
  // The back row stands in the gaps of the front one.
  return front
    ? {
        ...still,
        x: lerp(-0.76, 0.66, column),
        y: 0,
        scale: 0.46,
        z: count + i,
      }
    : { ...still, x: lerp(-0.58, 0.86, column), y: 0.3, scale: 0.42, z: i };
}

function inRing(i: number, turn: number, count: number): Place {
  const angle = ((i - turn) / count) * 2 * Math.PI;
  const near = (1 + Math.cos(angle)) / 2; // 1 at the front, 0 at the back
  // The power is what makes one character the star: a real ring seen from this
  // close would leave its neighbours nearly as big.
  const star = near ** 5;
  return {
    x: Math.sin(angle),
    y: (1 - near) * 0.16,
    scale: lerp(0.4, 1, star),
    opacity: lerp(0.42, 1, star),
    blur: lerp(2.5, 0, star),
    z: Math.round(near * 100),
  };
}

function alone(i: number, turn: number, count: number): Place {
  const from = inRing(i, turn, count);
  const isFront = wrap(Math.round(turn), count) === i;
  // The one at the front goes too: its cheering picture takes its place.
  return isFront
    ? { ...from, opacity: 0 }
    : { ...from, x: from.x < 0 ? -1.9 : 1.9, opacity: 0 };
}

/** Part of the way from one place to another. */
export function between(a: Place, b: Place, t: number): Place {
  return {
    x: lerp(a.x, b.x, t),
    y: lerp(a.y, b.y, t),
    scale: lerp(a.scale, b.scale, t),
    opacity: lerp(a.opacity, b.opacity, t),
    blur: lerp(a.blur, b.blur, t),
    z: b.z,
  };
}

/** A name as one line, or as two when it is long and has a space to break at. */
export function wordLines(name: string): string[] {
  const words = name.split(" ");
  if (name.length <= 9 || words.length < 2) return [name];
  let best: string[] = [];
  let width = Infinity;
  for (let i = 1; i < words.length; i++) {
    const lines = [words.slice(0, i).join(" "), words.slice(i).join(" ")];
    const longest = Math.max(...lines.map((l) => l.length));
    if (longest < width) [best, width] = [lines, longest];
  }
  return best;
}
