import { describe, expect, it } from "vitest";
import {
  MARGIN,
  NET_MS,
  bubbleFrames,
  flightFrames,
  hopRuns,
  jumpFrames,
  lookFrames,
  moveFrames,
  netFrames,
  place,
  poseFrames,
  shownFrames,
  walkFrames,
} from "./keyframes";
import { type Actor, type Flight, SIZE } from "./skits";

const lane = { left: 100, right: 1100 };

describe("place", () => {
  const tests: { name: string; at: Parameters<typeof place>[1]; dx?: number; want: number }[] = [
    { name: "the left edge", at: 0, want: 100 },
    { name: "the middle", at: 0.5, want: 600 },
    { name: "a share of the way, nudged", at: 0.2, dx: -15, want: 285 },
    { name: "out of sight on the left", at: "offL", want: 100 - MARGIN },
    { name: "out of sight on the right", at: "offR", want: 1100 + MARGIN },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(place(lane, tt.at, tt.dx)).toBe(tt.want));
  }

  it("is far enough out that a whole character is hidden", () => {
    expect(place(lane, "offL") + SIZE / 2).toBeLessThan(lane.left);
    expect(place(lane, "offR") - SIZE / 2).toBeGreaterThan(lane.right);
  });
});

const walker: Actor = {
  who: 0,
  legs: [
    { t0: 0, t1: 1000, from: "offL", to: 0.5, hop: true },
    { t0: 1000, t1: 3000, from: 0.5, to: 0.5, hop: false },
    { t0: 3000, t1: 4000, from: 0.5, to: "offL", hop: true },
  ],
  jumps: [{ t0: 1500, t1: 2000, height: 80, to: 0 }],
  poses: [
    { t: 0, value: "offer" },
    { t: 1500, value: "cheer" },
  ],
  facings: [
    { t: 0, value: "right" },
    { t: 3000, value: "left" },
  ],
  hits: [],
  moves: [],
  says: [],
  wears: [{ t: 0, value: null }],
};

describe("walkFrames", () => {
  it("places the box by its left edge, at each leg's ends, over the whole scene", () => {
    const frames = walkFrames(walker.legs, 4000, lane);
    expect(frames.map((f) => f.offset)).toEqual([0, 0.25, 0.25, 0.75, 0.75, 1]);
    expect(frames[1].transform).toBe(`translateX(${600 - SIZE / 2}px)`);
    expect(frames[0].transform).toBe(`translateX(${100 - MARGIN - SIZE / 2}px)`);
  });
});

describe("jumpFrames", () => {
  it("stays on the floor except for the jump, which peaks halfway", () => {
    const frames = jumpFrames(walker.jumps, 4000);
    expect(frames.map((f) => f.offset)).toEqual([0, 0.375, 0.4375, 0.5, 1]);
    expect(frames[2].transform).toBe("translateY(-80px)");
    expect(frames[1].transform).toBe("translateY(0px)");
    expect(frames.at(-1)?.transform).toBe("translateY(0px)");
  });
});

describe("jumping onto something", () => {
  const frames = jumpFrames(
    [
      { t0: 1000, t1: 2000, height: 200, to: 100 },
      { t0: 3000, t1: 3400, height: 100, to: 0 },
    ],
    4000,
  );
  const y = (f: Keyframe) => Number(/translateY\((.*)px\)/.exec(String(f.transform))?.[1]);

  it("stays up there until the next jump, which starts from there", () => {
    expect(frames.map(y)).toEqual([0, 0, -200, -100, -100, -100, 0, 0]);
  });

  it("peaks later on the way up to something, and straight away when it just drops", () => {
    expect(Number(frames[2].offset)).toBeGreaterThan(1500 / 4000);
    expect(frames[5].offset).toBe(3000 / 4000);
  });
});

describe("moveFrames", () => {
  it.each(["slip", "flip", "flat", "duck", "charred", "dangle"] as const)("%s ends standing normally", (kind) => {
    for (const dir of [1, -1] as const) {
      const last = moveFrames({ kind, dir }).at(-1);
      expect(String(last?.transform ?? last?.filter)).toMatch(
        /^(translateY\(0px\) rotate\(-?0deg\)|scale\(1, 1\)|brightness\(1\) saturate\(1\)|translateY\(-76px\) rotate\(-?(0|360)deg\) translateY\(76px\))$/,
      );
    }
  });

  it("slips over backwards, whichever way it was going", () => {
    const lying = (dir: 1 | -1) => moveFrames({ kind: "slip", dir }).find((f) => f.offset === 0.4)?.transform;
    expect(lying(1)).toContain("rotate(-90deg)");
    expect(lying(-1)).toContain("rotate(90deg)");
  });
});

describe("hopRuns", () => {
  it("fits a whole number of hops into each walk and none into standing", () => {
    const runs = hopRuns(walker.legs);
    expect(runs).toEqual([
      { delay: 0, duration: 1000 / 3, iterations: 3 },
      { delay: 3000, duration: 1000 / 3, iterations: 3 },
    ]);
  });

  it("gives even a very short walk one hop", () => {
    expect(hopRuns([{ t0: 0, t1: 50, from: 0, to: 0.1, hop: true }])[0].iterations).toBe(1);
  });
});

describe("lookFrames", () => {
  const frames = lookFrames(walker, 4000, lane);

  it("mirrors the picture while it faces right, and leans the way it walks", () => {
    expect(frames[0]).toMatchObject({ offset: 0, transform: "rotate(7deg) scaleX(-1)" });
  });

  it("stands up straight while standing", () => {
    expect(frames.find((f) => f.offset === 0.25)?.transform).toBe("rotate(0deg) scaleX(-1)");
  });

  it("turns round and leans back the other way to walk off", () => {
    expect(frames.find((f) => f.offset === 0.75)?.transform).toBe("rotate(-7deg) scaleX(1)");
    expect(frames.at(-1)).toMatchObject({ offset: 1, transform: "rotate(-7deg) scaleX(1)" });
  });

  it("switches rather than turning gradually", () => {
    expect(frames.slice(0, -1).every((f) => f.easing === "steps(1, end)")).toBe(true);
  });
});

describe("poseFrames", () => {
  it("shows the arms-up picture from its change on", () => {
    const frames = poseFrames(walker, 4000, "cheer");
    expect(frames.map((f) => [f.offset, f.opacity])).toEqual([
      [0, 0],
      [0.375, 1],
      [1, 1],
    ]);
  });

  it("hides the holding-out picture at the same moment, so only one ever shows", () => {
    const offer = poseFrames(walker, 4000, "offer");
    const cheer = poseFrames(walker, 4000, "cheer");
    expect(offer.map((f) => f.offset)).toEqual(cheer.map((f) => f.offset));
    offer.forEach((f, i) => expect(Number(f.opacity) + Number(cheer[i].opacity)).toBe(1));
  });
});

describe("shownFrames", () => {
  it("shows a costume only while it is on, and holds the last state to the end", () => {
    const changes = [
      { t: 0, value: null },
      { t: 1000, value: "disguise" },
      { t: 2000, value: null },
    ];
    const frames = shownFrames(changes, "disguise", 4000);
    expect(frames.map((f) => [f.offset, f.opacity])).toEqual([
      [0, 0],
      [0.25, 1],
      [0.5, 0],
      [1, 0],
    ]);
  });
});

describe("bubbleFrames", () => {
  it.each([100, 800, 2000])("opens, holds and closes in order when up for %ims", (ms) => {
    const offsets = bubbleFrames(ms).map((f) => Number(f.offset));
    expect(offsets).toEqual([...offsets].sort((a, b) => a - b));
    expect(new Set(offsets).size).toBe(4);
    expect(bubbleFrames(ms).map((f) => f.opacity)).toEqual([0, 1, 1, 0]);
  });
});

describe("flightFrames", () => {
  const flight = (fromY: number, toY: number): Flight => ({
    t0: 0,
    t1: 1000,
    from: { at: 0.2, dx: 10, y: fromY },
    to: { at: 0.8, dx: 0, y: toY },
    apex: 200,
    kind: "snow",
    splat: false,
  });

  it("goes straight across from one point to the other", () => {
    const { x } = flightFrames(flight(100, 100), lane);
    expect(x.map((k) => k.transform)).toEqual(["translateX(310px)", "translateX(900px)"]);
  });

  it("stays its own size unless told to grow", () => {
    expect(flightFrames(flight(0, 0), lane).grow.map((k) => k.transform)).toEqual(["scale(1)", "scale(1)"]);
    const { grow } = flightFrames({ ...flight(0, 0), scale: [0.5, 2] }, lane);
    expect(grow.map((k) => k.transform)).toEqual(["scale(0.5)", "scale(2)"]);
  });

  it("peaks halfway between equal heights", () => {
    const { y } = flightFrames(flight(100, 100), lane);
    expect(y[1]).toMatchObject({ offset: 0.5, transform: "translateY(-200px)" });
  });

  it("peaks earlier when it lands lower than it started", () => {
    const { y } = flightFrames(flight(100, 0), lane);
    expect(Number(y[1].offset)).toBeLessThan(0.5);
    expect(y[2].transform).toBe("translateY(0px)");
  });
});

describe("netFrames", () => {
  it("is flat, comes up, stays up, and goes down again", () => {
    const frames = netFrames({ at: 0.5, up: 1000, down: 3000 }, 4000);
    expect(frames.map((f) => [f.offset, f.transform])).toEqual([
      [0, "scaleY(0)"],
      [0.25, "scaleY(0)"],
      [(1000 + NET_MS) / 4000, "scaleY(1)"],
      [0.75, "scaleY(1)"],
      [(3000 + NET_MS) / 4000, "scaleY(0)"],
      [1, "scaleY(0)"],
    ]);
  });
});
