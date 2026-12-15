import { describe, expect, it } from "vitest";
import {
  FRAME_W,
  LAYER_TRAVEL,
  arrivalAt,
  arriveX,
  coverAt,
  directionTo,
  driftX,
  easeToward,
  fitWord,
  isPhoneLayout,
  pointerUnit,
  stageFor,
  whiteReadsOn,
  wipeClip,
  wrap,
} from "./slideMath";

// A stand-in for Poppins Bold: every character 57.6px wide at 100px, the
// average the spec's own "Strawberry" works out to.
const measure = (text: string) => [...text].length * 57.6;

describe("coverAt", () => {
  const points = [
    { t: 0, want: 0 },
    { t: 0.134, want: 0.012 },
    { t: 0.583, want: 0.55 },
    { t: 0.62, want: 0.825 },
    { t: 1, want: 1 },
  ];
  it.each(points)("hits the measured point at t=$t", ({ t, want }) => {
    expect(coverAt(t)).toBeCloseTo(want, 6);
  });

  it("clamps outside 0..1", () => {
    expect(coverAt(-1)).toBe(0);
    expect(coverAt(2)).toBe(1);
  });

  it("never goes backwards", () => {
    let last = 0;
    for (let t = 0; t <= 1; t += 0.001) {
      const c = coverAt(t);
      expect(c).toBeGreaterThanOrEqual(last);
      last = c;
    }
  });

  it("is slow, then fast, then soft: half the time to cover the first quarter", () => {
    expect(coverAt(0.5)).toBeLessThan(0.25);
    expect(coverAt(0.55)).toBeGreaterThan(0.25);
    expect(coverAt(0.62) - coverAt(0.546)).toBeGreaterThan(0.5);
  });
});

describe("arrival", () => {
  it("does not move before halfway and lands by t=0.92", () => {
    expect(arrivalAt(0.3)).toBe(0);
    expect(arrivalAt(0.5)).toBe(0);
    expect(arrivalAt(0.92)).toBe(1);
    expect(arrivalAt(1)).toBe(1);
  });

  it("starts each layer from its own distance, the pieces further than the name", () => {
    expect(arriveX(0, 1, "word")).toBe(LAYER_TRAVEL.word * FRAME_W);
    expect(arriveX(0, 1, "pieces")).toBeGreaterThan(arriveX(0, 1, "word"));
    expect(arriveX(0, -1, "hero")).toBe(-LAYER_TRAVEL.hero * FRAME_W);
    expect(arriveX(1, 1, "corner")).toBe(0);
  });
});

describe("the outgoing slide", () => {
  it("drifts left going forward and right going back", () => {
    expect(driftX(1, 1)).toBeCloseTo(-0.14 * FRAME_W);
    expect(driftX(1, -1)).toBeCloseTo(0.14 * FRAME_W);
    expect(driftX(0, 1) === 0).toBe(true);
  });

  it("is clipped from the right going forward and from the left going back", () => {
    expect(wipeClip(1, 1)).toBe("inset(0 100.000% 0 0)");
    expect(wipeClip(1, -1)).toBe("inset(0 0 0 100.000%)");
    expect(wipeClip(0, 1)).toBe("inset(0 0.000% 0 0)");
  });
});

describe("ordering", () => {
  it.each([
    { from: 0, to: 3, want: 1 },
    { from: 3, to: 0, want: -1 },
    { from: 2, to: 5, want: 1 },
  ])("jumps from $from to $to in direction $want", ({ from, to, want }) => {
    expect(directionTo(from, to)).toBe(want);
  });

  it("wraps at both ends", () => {
    expect(wrap(8, 8)).toBe(0);
    expect(wrap(-1, 8)).toBe(7);
    expect(wrap(3, 8)).toBe(3);
  });
});

describe("stageFor", () => {
  it("fits the whole frame on a desktop window", () => {
    const s = stageFor(1440, 900);
    expect(s).toMatchObject({
      u: 1,
      phone: false,
      left: 0,
      top: 0,
      visibleW: 1440,
    });
  });

  it("fits by height when the window is wide", () => {
    const s = stageFor(1920, 900);
    expect(s.u).toBe(1);
    expect(s.left).toBe(240);
  });

  it("shows the middle of the frame on a phone", () => {
    const s = stageFor(390, 844);
    expect(s.phone).toBe(true);
    expect(s.visibleW).toBeCloseTo(640);
    // The frame's centre stays at the screen's centre.
    expect(s.left + (FRAME_W / 2) * s.u).toBeCloseTo(195);
  });

  it("keeps a short landscape phone on the desktop layout", () => {
    expect(isPhoneLayout(844, 390)).toBe(false);
    expect(isPhoneLayout(820, 600)).toBe(true);
    expect(isPhoneLayout(1000, 1200)).toBe(true);
  });
});

describe("fitWord", () => {
  it("draws a short name at full size with loose tracking", () => {
    const f = fitWord("Berry", measure, 1400);
    expect(f).toMatchObject({
      lines: ["Berry"],
      size: 445,
      spacing: 0.005,
      lineHeight: 1,
    });
    // The spec's own number: Berry's box top is 181 at 1440 wide.
    expect(f.top).toBeCloseTo(403.5 + (0.698 * 445) / 2 - 0.85 * 445, 6);
  });

  it("shrinks and tightens a longer name to fill the limit exactly", () => {
    const f = fitWord("Wavelength", measure, 1400);
    expect(f.spacing).toBe(-0.035);
    const width = 0.576 * 10 * f.size - 0.035 * f.size * 9;
    expect(width).toBeCloseTo(1400);
  });

  it("splits a long two-word name over two lines when that draws it bigger", () => {
    const f = fitWord("Internet Meltdown", measure, 1400);
    expect(f.lines).toEqual(["Internet", "Meltdown"]);
    expect(f.size).toBeGreaterThan(fitWord("InternetMeltdown", measure, 1400).size);
    expect(f.size).toBeLessThanOrEqual(280);
  });

  it("keeps a long single word on one line", () => {
    expect(fitWord("Supercalifragilistic", measure, 1400).lines).toHaveLength(1);
  });

  it("centres on whichever cap line it is given", () => {
    const desk = fitWord("Berry", measure, 1400);
    const phone = fitWord("Berry", measure, 1400, 215);
    expect(desk.top - phone.top).toBeCloseTo(403.5 - 215);
  });

  it("fits a narrower limit on a phone", () => {
    expect(fitWord("Imposter", measure, 589).size).toBeLessThan(fitWord("Imposter", measure, 1400).size);
  });
});

describe("whiteReadsOn", () => {
  it.each([
    { hex: "#5b6cff", want: false },
    { hex: "#1a1a6e", want: true },
    { hex: "#ffd60a", want: false },
    { hex: "#000000", want: true },
  ])("says $want for $hex", ({ hex, want }) => {
    expect(whiteReadsOn(hex)).toBe(want);
  });
});

describe("pointerUnit", () => {
  const cases = [
    { name: "the middle is 0", x: 500, y: 300, want: { x: 0, y: 0 } },
    { name: "the top-left corner is -1", x: 0, y: 0, want: { x: -1, y: -1 } },
    {
      name: "the bottom-right corner is 1",
      x: 1000,
      y: 600,
      want: { x: 1, y: 1 },
    },
    {
      name: "a quarter of the way is -0.5",
      x: 250,
      y: 450,
      want: { x: -0.5, y: 0.5 },
    },
    {
      name: "past the edge holds at the edge",
      x: -80,
      y: 900,
      want: { x: -1, y: 1 },
    },
  ];
  it.each(cases)("$name", ({ x, y, want }) => {
    expect(pointerUnit(x, y, 1000, 600)).toEqual(want);
  });

  it("is 0 in a window with no size", () => {
    expect(pointerUnit(10, 10, 0, 0)).toEqual({ x: 0, y: 0 });
  });
});

describe("easeToward", () => {
  const cases = [
    { name: "no time, no move", from: 0, to: 1, dt: 0, want: 0 },
    {
      name: "one half-life closes half the gap",
      from: 0,
      to: 1,
      dt: 100,
      want: 0.5,
    },
    {
      name: "two half-lives close three quarters",
      from: 1,
      to: -1,
      dt: 200,
      want: -0.5,
    },
    {
      name: "already there stays there",
      from: 0.3,
      to: 0.3,
      dt: 50,
      want: 0.3,
    },
    {
      name: "a clock running backwards does not overshoot",
      from: 0,
      to: 1,
      dt: -40,
      want: 0,
    },
  ];
  it.each(cases)("$name", ({ from, to, dt, want }) => {
    expect(easeToward(from, to, dt, 100)).toBeCloseTo(want, 10);
  });

  it("is the same after one long frame or several short ones", () => {
    let stepped = 0;
    for (let i = 0; i < 6; i++) stepped = easeToward(stepped, 1, 16);
    expect(stepped).toBeCloseTo(easeToward(0, 1, 96), 10);
  });
});
