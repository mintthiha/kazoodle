import { describe, expect, it } from "vitest";
import { expectPlayable, seeded } from "./playable";
import { SPOTS, type Skit } from "./skits";
import { specialFor } from "./specials";

const CAST = ["duck", "frog", "cactus", "ghost", "toast", "monster", "cat", "penguin"];
// Written out rather than read from the registry, which would pull every
// game's screens into the test.
const GAMES = [
  "imposter",
  "wavelength",
  "fibblash",
  "shirts",
  "meltdown",
  "friendprint",
  "encore",
  "wordworks",
  "lastcall",
];

function special(game: string, seed = 1): Skit {
  const skit = specialFor(game, 1, CAST, seeded(seed));
  if (!skit) throw new Error(`no scene for ${game}`);
  return skit;
}

/** The text in an actor's speech bubbles, in order. */
const lines = (skit: Skit, i: number) =>
  skit.actors[i].says.map((s) => (typeof s.mark === "string" ? s.mark : s.mark.text));

describe("every game's own scene", () => {
  it.each(GAMES)("%s is playable, over many random runs", (game) => {
    for (let seed = 0; seed < 50; seed++) {
      const skit = special(game, seed);
      expect(skit).toMatchObject({ kind: "special", game, key: 1 });
      expectPlayable(skit);
      // Short enough to watch on the way to pressing Play.
      expect(skit.duration).toBeLessThan(14_000);
    }
  });

  it.each(GAMES)("%s never has two standing in the same place", (game) => {
    for (let seed = 0; seed < 20; seed++) {
      const stands = special(game, seed).actors.flatMap((a, i) =>
        a.legs.filter((l) => !l.hop && typeof l.from === "number").map((l) => ({ ...l, i })),
      );
      for (const a of stands) {
        expect(SPOTS).toContain(a.from);
        for (const b of stands) {
          if (a.i !== b.i && a.from === b.from) expect(a.t1 <= b.t0 || b.t1 <= a.t0).toBe(true);
        }
      }
    }
  });

  it("is missing for a game that has none", () => {
    expect(specialFor("chess", 1, CAST, seeded(1))).toBeNull();
  });
});

describe("the jokes", () => {
  it("imposter: the disguise comes off, and drops from the one who wore it", () => {
    const skit = special("imposter");
    const [friend, sus] = skit.actors;
    expect(friend.wears).toEqual([{ t: 0, value: null }]);
    expect(sus.wears.map((w) => w.value)).toEqual(["disguise", null]);
    expect(skit.flights[0]).toMatchObject({ kind: "disguise", t0: sus.wears[1].t });
  });

  it("wavelength: the guesses only match the last time", () => {
    for (let seed = 0; seed < 20; seed++) {
      const skit = special("wavelength", seed);
      const [a, b] = [lines(skit, 0), lines(skit, 1)];
      expect(a.map((n, i) => n === b[i])).toEqual([false, false, true]);
      for (const n of [...a, ...b]) expect(Number(n) >= 1 && Number(n) <= 10).toBe(true);
    }
  });

  it("shirts: three different shirts", () => {
    const worn = special("shirts").actors.map((a) => a.wears[0].value);
    expect(new Set(worn).size).toBe(3);
    for (const w of worn) expect(w).toMatch(/^shirt-/);
  });

  it("encore: the one voted out comes back in a disguise it put on out of sight", () => {
    const goes = special("encore").actors[1];
    const on = goes.wears.find((w) => w.value === "disguise");
    const leg = goes.legs.find((l) => l.t0 <= (on?.t ?? 0) && (on?.t ?? 0) < l.t1);
    expect(leg).toMatchObject({ from: "offR", to: "offR" });
  });

  it("wordworks: the word grows a letter for every tile", () => {
    const skit = special("wordworks");
    expect(lines(skit, 1)).toEqual(["W", "WO", "WOW"]);
    expect(skit.flights.map((f) => f.letter)).toEqual(["W", "O", "W"]);
  });

  it("lastcall: the ghost is always the one doing the haunting", () => {
    for (let seed = 0; seed < 20; seed++) {
      const who = special("lastcall", seed).actors.map((a) => CAST[a.who]);
      expect(who.at(-1)).toBe("ghost");
      expect(who.slice(0, -1)).not.toContain("ghost");
    }
  });
});
