import { describe, expect, it } from "vitest";
import { orbitPoint } from "./orbit";

const ring = (n: number) => Array.from({ length: n }, (_, i) => orbitPoint(i, n));

/** Distance between two seats on a 16:9 screen, in percent of its height. */
const apart = (a: { x: number; y: number }, b: { x: number; y: number }) =>
  Math.hypot((a.x - b.x) * (16 / 9), a.y - b.y);

describe("orbitPoint", () => {
  it("puts two players either side of the question, level with it", () => {
    expect(ring(2)).toEqual([
      { x: 93, y: 50 },
      { x: 7, y: 50 },
    ]);
  });

  it("gives the right side the odd one out", () => {
    const xs = ring(5).map((p) => p.x);
    expect(xs.filter((x) => x > 50)).toHaveLength(3);
    expect(xs.filter((x) => x < 50)).toHaveLength(2);
  });

  it("goes clockwise: down the right side, then up the left", () => {
    const [a, b, c, d, e] = ring(5);
    expect(a.y).toBeLessThan(b.y);
    expect(b.y).toBeLessThan(c.y);
    expect(d.x).toBeLessThan(50);
    expect(d.y).toBeGreaterThan(e.y);
  });

  it.each([1, 2, 3, 4, 5, 6, 8, 10, 12])("keeps %i seats in the box, off the top and bottom, and apart", (n) => {
    const points = ring(n);
    for (const p of points) {
      expect(p.x).toBeGreaterThanOrEqual(3);
      expect(p.x).toBeLessThanOrEqual(97);
      expect(p.y).toBeGreaterThanOrEqual(10);
      expect(p.y).toBeLessThanOrEqual(90);
      // Never straight above or below the question.
      expect(Math.abs(p.x - 50)).toBeGreaterThanOrEqual(14);
    }
    for (const [a, p] of points.entries()) {
      for (const q of points.slice(a + 1)) expect(apart(p, q)).toBeGreaterThanOrEqual(16);
    }
  });
});
