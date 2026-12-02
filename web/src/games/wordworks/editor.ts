// The answer editor's rules, as pure functions over plain data, so every tap
// is testable without a screen. The component in parts/Builder.tsx only holds
// a Draft in state and calls these.
//
// Two helpers here mirror the server's rules in
// server/internal/games/wordworks/tiles.go: countWords (what the warm-up's
// minimum is counted in) and joinTiles (how tiles read as a sentence). They
// exist for live feedback while typing and building. The server checks and
// joins for itself, so a drift would only ever mislead a counter, never let
// a bad answer through.

import { TileKind, type Tile } from "./gen/wordworks_pb";

/** The answer being built: tile ids in order, and which one (by place) is
 * picked up for moving, if any. */
export interface Draft {
  ids: string[];
  picked: number | null;
}

export const emptyDraft: Draft = { ids: [], picked: null };

export type EditorAction =
  /** Put a tile in: after the picked one (and pick it), or at the end. */
  | { type: "add"; id: string }
  /** Tap a tile in the answer: pick it up, or put it down again. */
  | { type: "pick"; index: number }
  /** Move the picked tile one place left or right. */
  | { type: "move"; by: -1 | 1 }
  /** Take the picked tile out. */
  | { type: "remove" }
  | { type: "clear" }
  /** Append a few suggested tiles. */
  | { type: "starter"; ids: string[] }
  /** Replace everything: the draft restored after a reload. */
  | { type: "restore"; ids: string[] };

/** Apply one editing action. Adding is refused (the draft comes back
 * unchanged) once max tiles are in, or for a tile already in. */
export function edit(d: Draft, a: EditorAction, max: number): Draft {
  switch (a.type) {
    case "add": {
      if (d.ids.length >= max || d.ids.includes(a.id)) return d;
      if (d.picked === null) return { ids: [...d.ids, a.id], picked: null };
      const at = d.picked + 1;
      return { ids: [...d.ids.slice(0, at), a.id, ...d.ids.slice(at)], picked: at };
    }
    case "pick":
      if (a.index < 0 || a.index >= d.ids.length) return d;
      return { ...d, picked: d.picked === a.index ? null : a.index };
    case "move": {
      if (d.picked === null) return d;
      const to = d.picked + a.by;
      if (to < 0 || to >= d.ids.length) return d;
      const ids = [...d.ids];
      [ids[d.picked], ids[to]] = [ids[to], ids[d.picked]];
      return { ids, picked: to };
    }
    case "remove": {
      if (d.picked === null) return d;
      const ids = d.ids.filter((_, i) => i !== d.picked);
      // Keep a neighbour picked, so tapping Remove again keeps clearing.
      const picked = ids.length === 0 ? null : Math.min(d.picked, ids.length - 1);
      return { ids, picked };
    }
    case "clear":
      return emptyDraft;
    case "starter": {
      const room = max - d.ids.length;
      const add = a.ids.filter((id) => !d.ids.includes(id)).slice(0, Math.max(room, 0));
      return { ids: [...d.ids, ...add], picked: null };
    }
    case "restore":
      return { ids: a.ids.slice(0, max), picked: null };
  }
}

/** A random source in [0, 1), as Math.random is. Passed in so tests can fix it. */
export type Random = () => number;

/** A copy of xs in a random order (Fisher–Yates). */
export function shuffled<T>(xs: readonly T[], random: Random): T[] {
  const out = [...xs];
  for (let i = out.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [out[i], out[j]] = [out[j], out[i]];
  }
  return out;
}

/** The pool sorted alphabetically in the reader's language, ignoring case
 * and accents, so "Été" sits with the e's. Ties keep their order. */
export function sortedTiles(tiles: readonly Tile[], locale: string): Tile[] {
  const collator = new Intl.Collator(locale, { sensitivity: "base" });
  return [...tiles].sort((a, b) => collator.compare(a.text, b.text));
}

/** STARTER_SIZE is how many tiles Starter suggests. */
export const STARTER_SIZE = 3;

/** A few random tiles not already in the draft, as a starting suggestion. */
export function starterIds(available: readonly string[], draft: readonly string[], random: Random): string[] {
  return shuffled(
    available.filter((id) => !draft.includes(id)),
    random,
  ).slice(0, STARTER_SIZE);
}

/** Why a draft cannot be submitted yet, or null when it can. Mirrors the
 * server's final checks, so the button can say what is missing. */
export type DraftProblem = "tooFew" | "tooMany" | "onlyHelpers" | "tooManyHelpers";

export function draftProblem(
  ids: readonly string[],
  kindOf: (id: string) => TileKind | undefined,
  limits: { minTiles: number; maxTiles: number; maxHelpers: number },
): DraftProblem | null {
  const helpers = ids.filter((id) => kindOf(id) === TileKind.HELPER).length;
  if (ids.length > limits.maxTiles) return "tooMany";
  if (helpers > limits.maxHelpers) return "tooManyHelpers";
  if (ids.length < limits.minTiles) return "tooFew";
  if (helpers === ids.length) return "onlyHelpers";
  return null;
}

/** How many tiles this text would give: words between spaces, edge
 * punctuation dropped, and words too long to be words not counted. Mirrors
 * tokenize in tiles.go. */
export function countWords(text: string): number {
  return text
    .split(/\s+/u)
    .map((w) => w.replace(/^\p{P}+|\p{P}+$/gu, ""))
    .filter((w) => w !== "" && [...w].length <= 24).length;
}

/** Tiles read as a sentence: spaces between, punctuation attached, the first
 * letter capitalised, and in French a thin space before "!" and "?". Mirrors
 * joinTiles in tiles.go. */
export function joinTiles(texts: readonly string[], locale: string): string {
  let out = "";
  texts.forEach((t, i) => {
    if (i > 0) {
      const attaches = t === "." || t === "," || t === "!" || t === "?";
      if (!attaches) out += " ";
      else if (locale === "fr" && (t === "!" || t === "?")) out += " ";
    }
    out += t;
  });
  const [first = "", ...rest] = out;
  return first.toLocaleUpperCase(locale) + rest.join("");
}
