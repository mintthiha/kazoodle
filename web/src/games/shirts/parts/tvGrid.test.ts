import { describe, expect, it } from "vitest";
import { bestGrid } from "./tvGrid";

describe("bestGrid", () => {
  it.each([
    // n, box aspect, item aspect, expected cols x rows
    [1, 2, 1, 1, 1],
    [4, 2.6, 1, 4, 1], // a wide TV: one row
    [4, 1.2, 1, 2, 2], // a tall, narrow window: two by two
    [3, 0.6, 1, 1, 3], // taller than wide: a column
    [12, 2.6, 1, 6, 2],
    [12, 1.2, 1, 4, 3],
    [8, 1.2, 0.75, 4, 2], // bulbs are taller than wide, so more fit across
  ])("%i items in a %f box (items %f) → %i x %i", (n, aspect, cell, cols, rows) => {
    expect(bestGrid(n, aspect, cell)).toEqual({ cols, rows });
  });

  it("always has room for every item", () => {
    for (let n = 1; n <= 12; n++) {
      for (const aspect of [0.5, 1, 1.6, 2.4, 4]) {
        const g = bestGrid(n, aspect);
        expect(g.cols * g.rows).toBeGreaterThanOrEqual(n);
        expect(g.cols * (g.rows - 1)).toBeLessThan(n); // no empty last row
      }
    }
  });
});
