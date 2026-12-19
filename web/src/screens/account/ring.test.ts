import { describe, expect, it } from "vitest";
import {
  between,
  ease,
  placeIn,
  settleTurn,
  turnTo,
  wordLines,
  wrap,
} from "./ring";

const N = 8;
const ring = (i: number, turn: number) => placeIn("ring", i, turn, N, false);

describe("the ring", () => {
  it("puts the character it has turned to in front, full size and sharp", () => {
    expect(ring(3, 3)).toMatchObject({ scale: 1, opacity: 1, blur: 0 });
    expect(ring(3, 3).x).toBeCloseTo(0);
    for (let i = 0; i < N; i++) {
      if (i === 3) continue;
      expect(ring(i, 3).scale).toBeLessThan(0.8);
      expect(ring(i, 3).z).toBeLessThan(ring(3, 3).z);
    }
  });

  it("has the next one on the right and the previous one on the left", () => {
    expect(ring(4, 3).x).toBeGreaterThan(0);
    expect(ring(2, 3).x).toBeLessThan(0);
    expect(ring(0, 7).x).toBeGreaterThan(0);
  });

  it("looks the same after a whole turn", () => {
    expect(ring(2, 5 + N).x).toBeCloseTo(ring(2, 5).x);
  });
});

describe("turnTo", () => {
  it.each([
    { name: "on one", turn: 0, to: 1, want: 1 },
    { name: "back one", turn: 1, to: 0, want: 0 },
    { name: "on from the last to the first", turn: 7, to: 0, want: 8 },
    { name: "back from the first to the last", turn: 0, to: 7, want: -1 },
    { name: "to one several turns in", turn: 17, to: 0, want: 16 },
    { name: "nowhere if already there", turn: -8, to: 0, want: -8 },
  ])("goes $name", ({ turn, to, want }) => {
    expect(turnTo(turn, to, N)).toBe(want);
  });
});

describe("settleTurn", () => {
  it.each([
    { name: "a nudge goes back", turn: 3.1, meant: false, want: 3 },
    { name: "a short flick on moves one", turn: 3.2, meant: true, want: 4 },
    { name: "a short flick back moves one", turn: 2.8, meant: true, want: 2 },
    {
      name: "a long drag stops at the nearest",
      turn: 5.3,
      meant: true,
      want: 5,
    },
    { name: "no movement stays", turn: 3, meant: true, want: 3 },
  ])("$name", ({ turn, meant, want }) => {
    expect(settleTurn(3, turn, meant)).toBe(want);
  });
});

describe("the other formations", () => {
  it("has everyone in the photo, and nobody in the same spot", () => {
    for (const wide of [true, false]) {
      const places = Array.from({ length: N }, (_, i) =>
        placeIn("photo", i, 0, N, wide),
      );
      expect(places.every((p) => p.opacity === 1)).toBe(true);
      expect(new Set(places.map((p) => p.x.toFixed(2))).size).toBe(N);
    }
  });

  it("clears everyone away for the one that was picked", () => {
    for (let i = 0; i < N; i++) {
      const p = placeIn("solo", i, 2, N, false);
      expect(p.opacity).toBe(0);
      if (i === 2) expect(p.x).toBeCloseTo(0);
      else expect(Math.abs(p.x)).toBeGreaterThan(1);
    }
  });
});

describe("moving", () => {
  it("starts and ends where it should, and never overshoots", () => {
    const [a, b] = [ring(0, 0), ring(1, 0)];
    expect(between(a, b, ease(0))).toEqual({ ...a, z: b.z });
    expect(between(a, b, ease(1)).x).toBeCloseTo(b.x);
    expect([ease(-1), ease(2)]).toEqual([0, 1]);
  });

  it("wraps both ways", () => {
    expect([wrap(-1, N), wrap(8, N), wrap(3, N)]).toEqual([7, 0, 3]);
  });
});

describe("wordLines", () => {
  it.each([
    { name: "Sam", want: ["Sam"] },
    { name: "Sir Hops", want: ["Sir Hops"] },
    { name: "Bartholomew", want: ["Bartholomew"] },
    { name: "Sam the Great", want: ["Sam the", "Great"] },
    { name: "Jean Christophe", want: ["Jean", "Christophe"] },
  ])("breaks $name sensibly", ({ name, want }) => {
    expect(wordLines(name)).toEqual(want);
  });
});
