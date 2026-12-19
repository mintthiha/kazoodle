import type { CSSProperties } from "react";
import type { GameListing } from "../games/registry";
import { whiteReadsOn } from "./home/slideMath";

/** A game's three colours, with the registry's gaps filled in. */
export interface Palette {
  /** The flat colour the screen floods with. */
  stage: string;
  /** Words and the main button on that colour. */
  ink: string;
  /** The one highlight. */
  accent: string;
}

// The app's marker yellow, for a game the user has not given an accent yet.
const MARKER = "#ffd60a";

/** The colours a game's hub slide wears, so the screens behind it (the join
 * screen) can wear the same ones. A game without its own ink gets white or a
 * deep shade of its cover, whichever reads. */
export function paletteFor(game: Pick<GameListing, "cover" | "ink" | "accent">): Palette {
  const ink = game.ink ?? (whiteReadsOn(game.cover) ? "#ffffff" : `color-mix(in oklab, ${game.cover} 22%, #000000)`);
  return { stage: game.cover, ink, accent: game.accent ?? MARKER };
}

/** The palette as CSS variables. They are --game-* rather than --ink and
 * --accent because they sit on the whole app while a game is open, and the
 * lobby and in-game screens still mean the app's own --accent. */
export function paletteVars(p: Palette): CSSProperties {
  return { "--game-stage": p.stage, "--game-ink": p.ink, "--game-accent": p.accent } as CSSProperties;
}
