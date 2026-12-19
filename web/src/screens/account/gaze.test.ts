import { describe, expect, it } from "vitest";
import { easeToward, gazeAt } from "./gaze";

describe("gazeAt", () => {
  const face = { x: 100, y: 100 };
  const tests: {
    name: string;
    cursor: { x: number; y: number };
    near: number;
    want: { x: number; y: number };
  }[] = [
    {
      name: "looks all the way right at a cursor far to the right",
      cursor: { x: 900, y: 100 },
      near: 50,
      want: { x: 1, y: 0 },
    },
    {
      name: "looks all the way up at a cursor far above",
      cursor: { x: 100, y: -500 },
      near: 50,
      want: { x: 0, y: -1 },
    },
    {
      name: "looks straight out with the cursor on its face",
      cursor: { x: 100, y: 100 },
      near: 50,
      want: { x: 0, y: 0 },
    },
    {
      name: "looks half way round from half of `near` away",
      cursor: { x: 75, y: 100 },
      near: 50,
      want: { x: -0.5, y: 0 },
    },
    {
      name: "looks all the way round from exactly `near` away",
      cursor: { x: 100, y: 150 },
      near: 50,
      want: { x: 0, y: 1 },
    },
    {
      name: "keeps the direction on a diagonal, at full length",
      cursor: { x: 400, y: 400 },
      near: 50,
      want: { x: Math.SQRT1_2, y: Math.SQRT1_2 },
    },
    {
      name: "looks straight out when `near` is nothing",
      cursor: { x: 300, y: 100 },
      near: 0,
      want: { x: 0, y: 0 },
    },
  ];

  for (const tt of tests) {
    it(tt.name, () => {
      const got = gazeAt(face, tt.cursor, tt.near);
      expect(got.x).toBeCloseTo(tt.want.x);
      expect(got.y).toBeCloseTo(tt.want.y);
    });
  }

  it("never looks further than its eyes go", () => {
    for (const cursor of [
      { x: -9999, y: 3 },
      { x: 40, y: 9999 },
      { x: 512, y: -77 },
    ]) {
      const got = gazeAt(face, cursor, 50);
      expect(Math.hypot(got.x, got.y)).toBeLessThanOrEqual(1 + 1e-9);
    }
  });
});

describe("easeToward", () => {
  it("closes half the gap in one half-life", () => {
    expect(easeToward(0, 1, 70, 70)).toBeCloseTo(0.5);
  });

  it("does not move when no time has passed", () => {
    expect(easeToward(0.2, 1, 0)).toBeCloseTo(0.2);
  });

  it("treats time going backwards as no time", () => {
    expect(easeToward(0.2, 1, -16)).toBeCloseTo(0.2);
  });

  it("gets as close in two short frames as in one long one", () => {
    const twoShort = easeToward(easeToward(0, 1, 8), 1, 8);
    expect(twoShort).toBeCloseTo(easeToward(0, 1, 16));
  });
});
