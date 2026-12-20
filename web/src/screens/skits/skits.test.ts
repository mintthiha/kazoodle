import { describe, expect, it } from "vitest";
import { expectPlayable, offScreen, seeded } from "./playable";
import { gapMs, nextSkit } from "./next";
import { type Skit, type SkitKind, chase, jumpoff, pickDistinct, snowball, volleyball } from "./skits";

/** Plays back the given numbers in turn, as Math.random would hand them out. */
function sequence(...values: number[]): () => number {
  let i = 0;
  return () => {
    if (i >= values.length) throw new Error("asked for more random numbers than the test gave");
    return values[i++];
  };
}

describe("every scene", () => {
  it("is playable, over many random runs, and every kind comes up", () => {
    const seen = new Set<SkitKind>();
    let skit: Skit | null = null;
    const random = seeded(7);
    for (let i = 0; i < 400; i++) {
      skit = nextSkit(skit, 8, random);
      expect(skit.key).toBe(i + 1);
      expectPlayable(skit);
      seen.add(skit.kind);
    }
    expect([...seen].sort()).toEqual([
      "avalanche",
      "banana",
      "chase",
      "conga",
      "jumpoff",
      "leapfrog",
      "potato",
      "snowball",
      "tower",
      "trampoline",
      "turnabout",
      "ufo",
      "volleyball",
    ]);
  });
});

describe("chase", () => {
  it("has the leader flee with its arms up and the rest chase, each starting later", () => {
    const skit = chase(1, "conga", [4, 1, 6], 1);
    expect(skit.actors.map((a) => a.who)).toEqual([4, 1, 6]);
    expect(skit.actors.map((a) => a.poses[0].value)).toEqual(["cheer", "offer", "offer"]);
    const starts = skit.actors.map((a) => a.legs.find((l) => l.hop)?.t0);
    expect(starts).toEqual([0, 900, 1800]);
    for (const a of skit.actors) {
      expect(a.legs[0].from).toBe("offL");
      expect(a.legs.at(-1)?.to).toBe("offR");
      expect(a.facings.at(-1)?.value).toBe("right");
    }
  });

  it("runs the other way when asked", () => {
    const skit = chase(1, "chase", [0, 1], -1);
    expect(skit.actors[0].legs[0].from).toBe("offR");
    expect(skit.actors[0].facings[0].value).toBe("left");
  });
});

describe("snowball", () => {
  it("hits: the snowball bursts on the target, who is shaken at that moment", () => {
    // first thrower, number of throws, then per throw: hit?, swap turns?
    const skit = snowball(1, [2, 3], sequence(0.1, 0, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1));
    const hits = skit.flights.filter((f) => f.splat);
    expect(hits).toHaveLength(4);
    for (const f of hits) {
      const target = skit.actors.find((a) => a.hits.includes(f.t1));
      expect(target).toBeDefined();
    }
    // Turns swap: left, right, left, right.
    expect(hits.map((f) => f.from.at)).toEqual([0.14, 0.8, 0.14, 0.8]);
  });

  it("ducks: the target is in the air when it arrives, and it flies on out of sight", () => {
    const skit = snowball(1, [2, 3], sequence(0.1, 0, 0.9, 0.1, 0.9, 0.1, 0.9, 0.1, 0.9, 0.1));
    expect(skit.flights.some((f) => f.splat)).toBe(false);
    const [, right] = skit.actors;
    const first = skit.flights[0];
    const jump = right.jumps.find((j) => j.t0 <= first.t1 && first.t1 <= j.t1);
    expect(jump).toBeDefined();
    expect(skit.flights[1].from).toEqual(first.to);
    expect(skit.flights[1].to.at).toBe("offR");
  });
});

describe("volleyball", () => {
  const skit = volleyball(1, [0, 5], seeded(3));

  it("puts a net up between them for the rally", () => {
    expect(skit.nets).toHaveLength(1);
    const [left, right] = skit.actors.map((a) => a.legs[1].from as number);
    expect(skit.nets[0].at).toBeCloseTo((left + right) / 2);
  });

  it("ends with the ball bouncing out of sight", () => {
    const last = skit.flights.at(-1);
    expect(last?.to.y).toBe(0);
    expect(offScreen(last?.to.at)).toBe(true);
  });

  it("keeps the ball in the air from the serve to the spike", () => {
    skit.flights.forEach((f, i) => {
      if (i > 0) expect(f.t0).toBe(skit.flights[i - 1].t1);
    });
  });
});

describe("jumpoff", () => {
  it("has each jump higher than the last", () => {
    const skit = jumpoff(1, [0, 1], seeded(5));
    const jumps = skit.actors.flatMap((a) => a.jumps).sort((a, b) => a.t0 - b.t0);
    expect(jumps.length).toBeGreaterThanOrEqual(4);
    jumps.forEach((j, i) => {
      if (i > 0) expect(j.height).toBeGreaterThan(jumps[i - 1].height);
    });
  });
});

describe("nextSkit", () => {
  const pair = chase(4, "chase", [2, 5], 1);

  it("turns a chase about: the same two, the chaser now fleeing, the other way", () => {
    const got = nextSkit(pair, 8, sequence(0.1));
    expect(got).toMatchObject({ key: 5, kind: "turnabout" });
    expect(got.actors.map((a) => a.who)).toEqual([5, 2]);
    expect(got.actors[0].legs[0].from).toBe("offR");
  });

  it("never turns a turnabout about again", () => {
    const turned = nextSkit(pair, 8, sequence(0.1));
    // The kind roll comes straight away, with no turnabout roll before it.
    const got = nextSkit(turned, 8, sequence(0, 0.2, 0.9, 0, 0));
    expect(got.kind).toBe("chase");
  });

  it("never plays the same standing scene twice running", () => {
    const random = seeded(11);
    let prev: Skit = snowball(1, [0, 1], random);
    for (let i = 0; i < 200; i++) {
      const next = nextSkit(prev, 8, random);
      if (next.kind !== "chase" && next.kind !== "turnabout" && next.kind !== "conga") {
        expect(next.kind).not.toBe(prev.kind);
      }
      prev = next;
    }
  });

  it("cannot make a conga with only two in the cast", () => {
    const random = seeded(13);
    for (let i = 0; i < 100; i++) expect(nextSkit(null, 2, random).actors.length).toBeLessThanOrEqual(2);
  });
});

describe("pickDistinct", () => {
  it("picks different ones, no more than there are", () => {
    expect(pickDistinct(8, 3, () => 0)).toEqual([0, 1, 2]);
    expect(pickDistinct(2, 3, () => 0)).toEqual([0, 1]);
  });
});

describe("gapMs", () => {
  it("waits between one and a half and four and a half seconds", () => {
    expect(gapMs(() => 0)).toBe(1500);
    expect(gapMs(() => 1)).toBe(4500);
  });
});
