import { describe, expect, it } from "vitest";
import { avalanche, banana, leapfrog, mirror, potato, tower, trampoline, ufo } from "./antics";
import { expectPlayable, seeded } from "./playable";
import { SPOTS, type Skit } from "./skits";

/** Every scene, with random() fixed so that it plays as written or turned round. */
const asWritten = () => 0.9;
const turned = () => 0.1;

const SCENES = { banana, potato, avalanche, tower, leapfrog, trampoline, ufo };
const each = Object.entries(SCENES);

describe("the sillier scenes", () => {
  it.each(each)("%s is playable both ways round, and not too long", (kind, write) => {
    for (const random of [asWritten, turned]) {
      const skit = write(1, [0, 1, 2], random);
      expect(skit.kind).toBe(kind);
      expectPlayable(skit);
      expect(skit.duration).toBeLessThan(14_000);
    }
  });

  it.each(each.filter(([kind]) => kind !== "leapfrog"))("%s only has anyone stand in the clear spots", (_, write) => {
    for (const random of [asWritten, turned]) {
      for (const a of write(1, [0, 1, 2], random).actors) {
        for (const l of a.legs) if (!l.hop && typeof l.from === "number") expect(SPOTS).toContain(l.from);
      }
    }
  });
});

describe("mirror", () => {
  it("swaps the two sides, and turning a scene round twice changes nothing", () => {
    const skit = banana(1, [0, 1], asWritten);
    const { duration, actors, flights } = skit;
    const once = mirror({ duration, actors, flights });
    expect(once.actors[1].legs[0].from).toBe("offR");
    expect(once.actors[1].moves.map((m) => m.dir)).toEqual([-1, 1]);
    expect(mirror(once)).toEqual({ duration, actors, flights });
  });
});

/** How far above the floor an actor is standing at time t, between jumps. */
const levelAt = (a: Skit["actors"][number], t: number) => a.jumps.filter((j) => j.t1 <= t).at(-1)?.to ?? 0;

describe("the gags", () => {
  it("banana: each slip is on the peel, at the moment it is sent flying", () => {
    const skit = banana(1, [0, 1], seeded(1));
    const [, walker] = skit.actors;
    expect(walker.moves).toHaveLength(2);
    for (const m of walker.moves) {
      const kicked = skit.flights.find((f) => f.t0 === m.t0);
      const stands = walker.legs.find((l) => l.t0 === m.t0);
      expect(kicked?.from.at).toBe(stands?.from);
    }
  });

  it("potato: the bomb is always somewhere until it goes off on the one holding it", () => {
    const skit = potato(1, [0, 1], asWritten);
    skit.flights.forEach((f, i) => {
      if (i > 0) expect(f.t0).toBe(skit.flights[i - 1].t1);
    });
    const boom = skit.flights.at(-1);
    const burnt = skit.actors.filter((a) => a.moves.some((m) => m.kind === "charred" && m.t0 === boom?.t0));
    expect(burnt).toHaveLength(1);
    expect(burnt[0].legs.some((l) => l.from === boom?.to.at)).toBe(true);
  });

  it("avalanche: the snowball only ever grows, and flattens the bystander as it gets there", () => {
    const skit = avalanche(1, [0, 1], asWritten);
    const [first, then] = skit.flights;
    expect(first.scale?.[1]).toBe(then.scale?.[0]);
    expect(first.t1).toBe(then.t0);
    const flat = skit.actors[1].moves[0];
    expect(Math.abs(flat.t0 - first.t1)).toBeLessThan(100);
  });

  it("tower: three levels, until well after the bottom one has gone", () => {
    const [top, middle, bottom] = tower(1, [0, 1, 2], asWritten).actors;
    const built = 4100;
    expect([bottom, middle, top].map((a) => levelAt(a, built))).toEqual([0, 115, 230]);
    const left = bottom.legs.find((l) => l.from !== l.to && l.t0 > built);
    expect(middle.jumps.at(-1)?.t0).toBeGreaterThan(left?.t1 ?? Infinity);
  });

  it("leapfrog: whoever is being jumped over is crouching", () => {
    const { actors } = leapfrog(1, [0, 1], asWritten);
    actors.forEach((a, i) => {
      for (const j of a.jumps) {
        const under = actors[1 - i].moves.find((m) => m.kind === "duck" && m.t0 <= j.t0 && j.t1 <= m.t1);
        expect(under).toBeDefined();
      }
    });
  });

  it("ufo: lets go the moment the snowball hits it", () => {
    const skit = ufo(1, [0, 1], asWritten);
    const snow = skit.flights.find((f) => f.kind === "snow");
    const beam = skit.flights.find((f) => f.kind === "beam");
    expect(beam?.t1).toBe(snow?.t1);
    expect(skit.actors[0].jumps.some((j) => j.t0 === snow?.t1 && j.to === 0)).toBe(true);
  });
});
