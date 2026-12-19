import { describe, expect, it } from "vitest";
import { GAMES } from "../games/registry";
import { paletteFor, paletteVars } from "./gamePalette";

describe("paletteFor", () => {
  const tests = [
    {
      name: "a full palette is used as given",
      game: { cover: "#4a0f14", ink: "#f6b27a", accent: "#19d3ff" },
      want: { stage: "#4a0f14", ink: "#f6b27a", accent: "#19d3ff" },
    },
    {
      name: "no ink on a dark cover gives white",
      game: { cover: "#0c34b7" },
      want: { stage: "#0c34b7", ink: "#ffffff", accent: "#ffd60a" },
    },
    {
      name: "no ink on a light cover gives a deep shade of it",
      game: { cover: "#fdd77a" },
      want: { stage: "#fdd77a", ink: "color-mix(in oklab, #fdd77a 22%, #000000)", accent: "#ffd60a" },
    },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(paletteFor(tt.game)).toEqual(tt.want);
    });
  }

  it("matches the registry's own colours for every game", () => {
    for (const g of GAMES) {
      const p = paletteFor(g);
      expect(p.stage).toBe(g.cover);
      if (g.ink) expect(p.ink).toBe(g.ink);
      if (g.accent) expect(p.accent).toBe(g.accent);
    }
  });
});

describe("paletteVars", () => {
  it("names the variables --game-*, never the app's own --accent", () => {
    const vars = paletteVars({ stage: "#111111", ink: "#eeeeee", accent: "#ff0000" });
    expect(vars).toEqual({ "--game-stage": "#111111", "--game-ink": "#eeeeee", "--game-accent": "#ff0000" });
  });
});
