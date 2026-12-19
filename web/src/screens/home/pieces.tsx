import type { ReactNode } from "react";
import type { MessageKey } from "../../i18n";

/** Where a floating piece sits on the design frame (design pixels), which of
 * the game's three props it shows, and its resting tilt. Every game uses the
 * same seven slots, so the slides read as one set: five sharp pieces around
 * the hero, and two big blurred ones in the corners, nearest the viewer. */
export interface Slot {
  prop: 0 | 1 | 2;
  x: number;
  y: number;
  w: number;
  rot: number;
  corner?: boolean;
}

export const SLOTS: readonly Slot[] = [
  { prop: 1, x: 383, y: 178, w: 104, rot: -6 },
  { prop: 2, x: 980, y: 232, w: 118, rot: 4 },
  { prop: 0, x: 275, y: 478, w: 139, rot: -8 },
  { prop: 0, x: 1227, y: 455, w: 133, rot: 15 },
  { prop: 1, x: 988, y: 600, w: 110, rot: 12 },
  { prop: 0, x: -15, y: 590, w: 255, rot: 0, corner: true },
  { prop: 2, x: 1290, y: 170, w: 200, rot: 0, corner: true },
];

/** A piece's bob: its own length and its own starting point, so no two move in
 * step. Derived from the slot's index rather than Math.random so a render is
 * pure and the same every time. */
export function bobFor(i: number): { duration: number; delay: number } {
  const noise = (seed: number) => {
    const x = Math.sin(seed * 12.9898) * 43758.5453;
    return x - Math.floor(x);
  };
  return { duration: 3.2 + noise(i + 1) * 1.8, delay: -noise(i + 101) * 4 };
}

type T = (key: MessageKey) => string;

/** A plain tee, the same outline Shirt Showdown prints on. The fill goes in
 * style so it can be a CSS variable, which an SVG fill attribute cannot read. */
function tee(fill: string) {
  return (
    <svg className="pc-tee" viewBox="0 0 100 100">
      <path
        d="M35 6 C39 11 61 11 65 6 L84 13 L96 33 L83 40 L78 34 L78 95 Q50 98 22 95 L22 34 L17 40 L4 33 L16 13 Z"
        style={{ fill }}
      />
    </svg>
  );
}

/** Each game's three props, drawn from its own cover so the pieces and the
 * hero belong together. Everything is sized in em: a piece's box sets its
 * font size from its width, and a prop is about 6em across. */
export function propsFor(gameId: string, t: T): [ReactNode, ReactNode, ReactNode] {
  switch (gameId) {
    case "imposter":
      return [
        <span className="pc-slip">{t("game.imposter.coverWord")}</span>,
        <span className="pc-slip pc-slip-odd">?</span>,
        <span className="pc-slip pc-slip-blank" />,
      ];
    case "wavelength":
      return [
        <span className="pc-chip">7</span>,
        <span className="pc-chip pc-chip-dark">3</span>,
        <span className="pc-target" />,
      ];
    case "fibblash":
      return [
        <span className="pc-slip">{t("game.fibblash.cover4")}</span>,
        <span className="pc-slip">
          <mark>{t("game.fibblash.cover2")}</mark>
        </span>,
        <span className="pc-bubble">?</span>,
      ];
    case "shirts":
      return [tee("#f5f5f5"), tee("#1a1a1a"), tee("var(--accent)")];
    case "meltdown":
      return [
        <span className="pc-bubble pc-heart">♥</span>,
        <span className="pc-hash">#</span>,
        <span className="pc-mini-post">
          <span />
          <span />
          <span />
        </span>,
      ];
    case "friendprint":
      return [
        <span className="pc-face" />,
        <span className="pc-face pc-face-pick" />,
        <span className="pc-mini-role">?</span>,
      ];
    case "encore":
      return [
        <span className="pc-stamp">{t("game.encore.coverOut")}</span>,
        <span className="pc-back">{t("game.encore.coverBack")}</span>,
        <span className="pc-star">★</span>,
      ];
    case "wordworks":
      return [
        <span className="pc-tile">{t("game.wordworks.cover3")}</span>,
        <span className="pc-tile">{t("game.wordworks.cover1")}</span>,
        <span className="pc-tile pc-tile-hot">{t("game.wordworks.cover4")}</span>,
      ];
    case "lastcall":
      return [
        <span className="pc-glass" />,
        <span className="pc-exit">{t("game.lastcall.coverExit")}</span>,
        <span className="pc-ghost" />,
      ];
    default:
      // A game added later floats plain paper until it earns its own props.
      return [
        <span className="pc-slip pc-slip-blank" />,
        <span className="pc-slip pc-slip-blank" />,
        <span className="pc-face" />,
      ];
  }
}
