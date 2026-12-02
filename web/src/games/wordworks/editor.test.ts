import { create } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import {
  countWords,
  draftProblem,
  edit,
  emptyDraft,
  joinTiles,
  shuffled,
  sortedTiles,
  starterIds,
  type Draft,
  type EditorAction,
} from "./editor";
import { TileKind, TileSchema } from "./gen/wordworks_pb";

const run = (actions: EditorAction[], max = 18, start: Draft = emptyDraft) => actions.reduce((d, a) => edit(d, a, max), start);

/** A random source that walks a fixed list, so shuffles are repeatable. */
const fixed = (...xs: number[]) => {
  let i = 0;
  return () => xs[i++ % xs.length];
};

describe("edit", () => {
  it("appends tiles, and never the same one twice", () => {
    expect(run([{ type: "add", id: "a" }, { type: "add", id: "b" }, { type: "add", id: "a" }]).ids).toEqual(["a", "b"]);
  });

  it("stops at the most tiles allowed", () => {
    expect(run([{ type: "add", id: "a" }, { type: "add", id: "b" }, { type: "add", id: "c" }], 2).ids).toEqual(["a", "b"]);
  });

  it("puts a new tile after the picked one, and picks it", () => {
    const d = run([{ type: "add", id: "a" }, { type: "add", id: "c" }, { type: "pick", index: 0 }, { type: "add", id: "b" }]);
    expect(d).toEqual({ ids: ["a", "b", "c"], picked: 1 });
  });

  it("picks and puts down again", () => {
    const d = run([{ type: "add", id: "a" }, { type: "pick", index: 0 }, { type: "pick", index: 0 }]);
    expect(d.picked).toBeNull();
    expect(run([{ type: "pick", index: 4 }])).toEqual(emptyDraft);
  });

  it("moves the picked tile and keeps it picked", () => {
    const start = { ids: ["a", "b", "c"], picked: 0 };
    expect(run([{ type: "move", by: 1 }, { type: "move", by: 1 }], 18, start)).toEqual({ ids: ["b", "c", "a"], picked: 2 });
    // Off either end, nothing happens.
    expect(run([{ type: "move", by: -1 }], 18, start)).toBe(start);
    expect(run([{ type: "move", by: 1 }], 18, { ids: ["a"], picked: null })).toEqual({ ids: ["a"], picked: null });
  });

  it("removes the picked tile and picks its neighbour", () => {
    expect(run([{ type: "remove" }], 18, { ids: ["a", "b", "c"], picked: 2 })).toEqual({ ids: ["a", "b"], picked: 1 });
    expect(run([{ type: "remove" }], 18, { ids: ["a"], picked: 0 })).toEqual(emptyDraft);
  });

  it("adds a starter without going over the limit or repeating", () => {
    expect(run([{ type: "add", id: "a" }, { type: "starter", ids: ["a", "b", "c"] }], 2).ids).toEqual(["a", "b"]);
  });

  it("restores a saved draft, cut to the limit", () => {
    expect(run([{ type: "restore", ids: ["a", "b", "c"] }], 2)).toEqual({ ids: ["a", "b"], picked: null });
  });

  it("clears", () => {
    expect(run([{ type: "add", id: "a" }, { type: "clear" }])).toEqual(emptyDraft);
  });
});

describe("pool controls", () => {
  it("shuffles without losing or changing tiles", () => {
    const xs = ["a", "b", "c", "d"];
    const out = shuffled(xs, fixed(0.1, 0.9, 0.5));
    expect([...out].sort()).toEqual(xs);
    expect(xs).toEqual(["a", "b", "c", "d"]);
  });

  it("sorts alphabetically, ignoring case and accents", () => {
    const tiles = ["zèbre", "Été", "abeille", "eau"].map((text, i) => create(TileSchema, { id: `w${i}`, text }));
    expect(sortedTiles(tiles, "fr").map((t) => t.text)).toEqual(["abeille", "eau", "Été", "zèbre"]);
  });

  it("suggests a few tiles not already in the answer", () => {
    const got = starterIds(["a", "b", "c", "d", "e"], ["a", "b"], fixed(0.3));
    expect(got).toHaveLength(3);
    expect(got).not.toContain("a");
    expect(new Set(got).size).toBe(3);
  });
});

describe("draftProblem", () => {
  const kinds: Record<string, TileKind> = { w1: TileKind.WORD, w2: TileKind.WORD, c1: TileKind.HELPER, c2: TileKind.HELPER };
  const kindOf = (id: string) => kinds[id];
  const limits = { minTiles: 2, maxTiles: 3, maxHelpers: 1 };

  it.each([
    [["w1"], "tooFew"],
    [["w1", "w2", "c1", "c2"], "tooMany"],
    [["c1", "c2"], "tooManyHelpers"],
    [["w1", "c1", "c2"], "tooManyHelpers"],
    [["w1", "w2"], null],
    [["w1", "c1"], null],
  ])("%j is %s", (ids, want) => {
    expect(draftProblem(ids as string[], kindOf, limits)).toBe(want);
  });

  it("refuses helpers alone", () => {
    expect(draftProblem(["c1", "c2"], kindOf, { ...limits, maxHelpers: 4 })).toBe("onlyHelpers");
  });
});

describe("text rules shared with the server", () => {
  it.each([
    ["eggs and toast", 3],
    ["one, two... three!! ?", 3],
    ["don't be self-made", 3],
    ["  ", 0],
    ["short aaaaaaaaaaaaaaaaaaaaaaaaa end", 2],
  ])("counts %j as %i words", (text, n) => {
    expect(countWords(text)).toBe(n);
  });

  it.each([
    [["my", "cat", "is", "a", "boss"], "en", "My cat is a boss"],
    [["why", "not", "?", "really", "!"], "en", "Why not? really!"],
    [["pourquoi", "pas", "?"], "fr", "Pourquoi pas ?"],
    [[], "en", ""],
  ])("joins %j", (tiles, locale, want) => {
    expect(joinTiles(tiles as string[], locale as string)).toBe(want);
  });
});
