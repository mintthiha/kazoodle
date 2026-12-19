import { describe, expect, it } from "vitest";
import { RUNNER_GAP, RUNNER_SIZE, type Run, SPEED, crossingMs, gapMs, nextRun, runMs, trackFor } from "./chasePlan";
import { FRAME_W } from "./slideMath";

/** Plays back the given numbers in turn, as Math.random would hand them out. */
function sequence(...values: number[]): () => number {
  let i = 0;
  return () => {
    if (i >= values.length) throw new Error("asked for more random numbers than the test gave");
    return values[i++];
  };
}

const pair: Run = {
  key: 4,
  kind: "pair",
  dir: 1,
  runners: [
    { who: 2, gait: "flee", lag: 0 },
    { who: 5, gait: "chase", lag: RUNNER_GAP },
  ],
};

describe("nextRun", () => {
  const tests: {
    name: string;
    prev: Run | null;
    castSize: number;
    random: () => number;
    want: Omit<Run, "runners"> & { who: number[] };
  }[] = [
    {
      name: "starts with a fresh pair, going right on a low roll",
      prev: null,
      castSize: 8,
      // direction, conga?, then the two picks
      random: sequence(0.1, 0.9, 0, 0),
      want: { key: 1, kind: "pair", dir: 1, who: [0, 1] },
    },
    {
      name: "goes left on a high roll",
      prev: null,
      castSize: 8,
      random: sequence(0.7, 0.9, 0.999, 0.999),
      want: { key: 1, kind: "pair", dir: -1, who: [7, 0] },
    },
    {
      name: "turns a pair about: same two, the chaser now flees, the other way",
      prev: pair,
      castSize: 8,
      random: sequence(0.1),
      want: { key: 5, kind: "turnabout", dir: -1, who: [5, 2] },
    },
    {
      name: "lets a pair go when the turnabout roll misses",
      prev: pair,
      castSize: 8,
      random: sequence(0.9, 0.2, 0.9, 0, 0),
      want: { key: 5, kind: "pair", dir: 1, who: [0, 1] },
    },
    {
      name: "never turns a turnabout about again",
      prev: { ...pair, kind: "turnabout" },
      castSize: 8,
      // no turnabout roll: straight to direction, conga?, picks
      random: sequence(0.2, 0.9, 0, 0),
      want: { key: 5, kind: "pair", dir: 1, who: [0, 1] },
    },
    {
      name: "makes a conga of three on a low roll",
      prev: null,
      castSize: 8,
      random: sequence(0.2, 0.05, 0, 0, 0),
      want: { key: 1, kind: "conga", dir: 1, who: [0, 1, 2] },
    },
    {
      name: "cannot make a conga with only two in the cast",
      prev: null,
      castSize: 2,
      random: sequence(0.2, 0, 0),
      want: { key: 1, kind: "pair", dir: 1, who: [0, 1] },
    },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      const got = nextRun(tt.prev, tt.castSize, tt.random);
      const { who, ...rest } = tt.want;
      expect({ key: got.key, kind: got.kind, dir: got.dir }).toEqual(rest);
      expect(got.runners.map((r) => r.who)).toEqual(who);
    });
  }

  it("has the leader flee and everyone behind it chase, each a gap further back", () => {
    const got = nextRun(null, 8, sequence(0.2, 0.05, 0, 0, 0));
    expect(got.runners).toEqual([
      { who: 0, gait: "flee", lag: 0 },
      { who: 1, gait: "chase", lag: RUNNER_GAP },
      { who: 2, gait: "chase", lag: 2 * RUNNER_GAP },
    ]);
  });

  it("never puts the same character in a run twice", () => {
    let run: Run | null = null;
    for (let i = 0; i < 500; i++) {
      run = nextRun(run, 8);
      const who = run.runners.map((r) => r.who);
      expect(new Set(who).size).toBe(who.length);
      for (const w of who) expect(w).toBeGreaterThanOrEqual(0);
      for (const w of who) expect(w).toBeLessThan(8);
    }
  });
});

describe("trackFor", () => {
  it("runs from just off one side of the window to just off the other, around the frame's middle", () => {
    // A desktop window exactly the frame's size, drawn at 1:1.
    const right = trackFor(FRAME_W, 1, 1);
    const edge = FRAME_W / 2 + RUNNER_SIZE / 2 + 80;
    expect(right).toEqual({ from: FRAME_W / 2 - edge, to: FRAME_W / 2 + edge });
    expect(right.from).toBeLessThan(-RUNNER_SIZE / 2);
    expect(right.to).toBeGreaterThan(FRAME_W + RUNNER_SIZE / 2);
  });

  it("swaps the ends for a run to the left", () => {
    const right = trackFor(1000, 0.8, 1);
    expect(trackFor(1000, 0.8, -1)).toEqual({ from: right.to, to: right.from });
  });

  it("is shorter on a phone, which shows only the frame's middle", () => {
    // 412px wide, drawn at 0.644.
    const phone = trackFor(412, 0.644, 1);
    const desk = trackFor(1440, 1, 1);
    expect(phone.to - phone.from).toBeLessThan(desk.to - desk.from);
    expect(phone.from + phone.to).toBeCloseTo(FRAME_W);
  });
});

describe("timing", () => {
  const track = { from: 0, to: SPEED * 3 };

  it("takes as long to cross as the track is long at the running speed", () => {
    expect(crossingMs(track)).toBeCloseTo(3000);
    expect(crossingMs({ from: track.to, to: track.from })).toBeCloseTo(3000);
  });

  it("lasts until the last runner, who starts later by its lag, is across", () => {
    const run = nextRun(null, 8, sequence(0.2, 0.05, 0, 0, 0));
    expect(runMs(run, track)).toBeCloseTo(3000 + ((2 * RUNNER_GAP) / SPEED) * 1000);
  });

  it("waits between one and a half and four and a half seconds between runs", () => {
    expect(gapMs(() => 0)).toBe(1500);
    expect(gapMs(() => 1)).toBe(4500);
  });
});
