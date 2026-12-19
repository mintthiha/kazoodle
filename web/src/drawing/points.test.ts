import { describe, expect, it } from "vitest";
import { farEnough, toCanvasPoint } from "./points";

describe("points", () => {
  it("maps screen positions onto the square and clamps the edges", () => {
    expect(toCanvasPoint(150, 75, 300)).toEqual([500, 250]);
    expect(toCanvasPoint(-20, 400, 300)).toEqual([0, 1000]);
  });

  it("drops points too close to the last", () => {
    expect(farEnough([], 0, 0)).toBe(true);
    expect(farEnough([10, 10], 12, 11)).toBe(false);
    expect(farEnough([10, 10], 14, 10)).toBe(true);
  });
});
