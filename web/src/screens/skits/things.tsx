// What the cast throws and plays with, drawn to match them (web/art/avatars):
// one ink, one heavy line, flat colour, nothing perfectly round.

import { lumpy } from "./lumpy";

const INK = "#2a1f24";
const PAPER = "#fffaf0";

const SNOW = lumpy(16, [0.06, -0.04, 0.08, 0, -0.07, 0.05, -0.02, 0.07]);
const BALL = lumpy(23, [0.02, -0.03, 0.04, 0, -0.03, 0.03, -0.02, 0.03]);

/** A snowball, 36 design pixels across, centred on its box. */
export function Snowball() {
  return (
    <svg className="sk-thing" viewBox="-20 -20 40 40" width={40} height={40}>
      <path d={SNOW} fill={PAPER} stroke={INK} strokeWidth={4} />
    </svg>
  );
}

/** A volleyball, 50 design pixels across, centred on its box. Its seams curl
 * round so its spin shows. */
export function Volleyball() {
  return (
    <svg className="sk-thing sk-spin" viewBox="-27 -27 54 54" width={54} height={54}>
      <path d={BALL} fill={PAPER} stroke={INK} strokeWidth={4.5} />
      <path
        d="M-6 -22 C2 -10 2 6 -4 22 M-21 -6 C-8 -2 10 -6 21 -11 M-15 15 C-6 6 8 6 18 14"
        fill="none"
        stroke={INK}
        strokeWidth={3.5}
        strokeLinecap="round"
      />
    </svg>
  );
}

/** Net height, design pixels: about to the cast's shoulders. */
export const NET_H = 150;
export const NET_W = 44;

/** A volleyball net seen from the side: a post, and the net's band at the top. */
export function NetArt() {
  return (
    <svg viewBox={`0 0 ${NET_W} ${NET_H}`} width={NET_W} height={NET_H}>
      <path d={`M22 6V${NET_H - 2}`} stroke={INK} strokeWidth={8} strokeLinecap="round" />
      <path d="M8 12H36V62H8Z" fill={PAPER} stroke={INK} strokeWidth={4} strokeLinejoin="round" />
      <path d="M15 12V62M22 12V62M29 12V62M8 24H36M8 37H36M8 50H36" stroke={INK} strokeWidth={2} />
      <path d={`M10 ${NET_H - 4}H34`} stroke={INK} strokeWidth={8} strokeLinecap="round" />
    </svg>
  );
}

const TOMATO = lumpy(18, [0.08, -0.03, 0.05, -0.05, 0.07, 0, 0.04, -0.04]);

/** A tomato, 40 design pixels across, centred on its box. */
export function Tomato() {
  return (
    <svg className="sk-thing sk-spin" viewBox="-24 -26 48 48" width={48} height={48}>
      <path d={TOMATO} fill="#e8433f" stroke={INK} strokeWidth={4} />
      <path
        d="M0 -12L-9 -17M0 -12L9 -16M0 -12V-21M0 -12L-5 -6M0 -12L6 -6"
        stroke="#2f8f4e"
        strokeWidth={4}
        strokeLinecap="round"
      />
    </svg>
  );
}

/** A heart to throw, 46 design pixels across, centred on its box. */
export function Heart() {
  return (
    <svg className="sk-thing" viewBox="-26 -26 52 52" width={52} height={52}>
      <path
        d="M0 21C-28 3 -25 -18 -11 -20C-5 -20 -2 -15 0 -10C3 -16 8 -20 14 -19C26 -15 25 5 0 21Z"
        fill="#e8433f"
        stroke={INK}
        strokeWidth={4.5}
        strokeLinejoin="round"
      />
    </svg>
  );
}

/** A letter on a wooden tile, 48 design pixels across, centred on its box. */
export function Tile({ letter }: { letter: string }) {
  return (
    <div className="sk-thing sk-tile">
      <span>{letter}</span>
    </div>
  );
}

/** A fake nose, glasses and moustache. It fills the width of its box, and is
 * 0.7 as tall as it is wide. */
export function DisguiseArt() {
  return (
    <svg className="sk-disguise" viewBox="0 0 100 70">
      <g stroke={INK} strokeLinecap="round" strokeLinejoin="round">
        <path d="M45 18Q50 13 56 18" fill="none" strokeWidth={6} />
        <path
          d="M6 21C6 8 16 3 26 4C39 5 46 12 45 23C44 35 35 40 24 39C12 38 6 32 6 21Z"
          fill="#ffffff88"
          strokeWidth={7}
        />
        <path
          d="M56 20C57 7 66 3 77 4C89 5 95 12 94 23C93 35 84 40 73 38C61 37 55 31 56 20Z"
          fill="#ffffff88"
          strokeWidth={7}
        />
        <path d="M46 23C44 34 38 40 40 46C44 52 58 52 61 46C63 40 57 34 55 23Z" fill="#f2a27e" strokeWidth={4.5} />
        <path
          d="M50 50C41 45 28 49 19 60C31 60 34 67 43 64C47 63 49 60 50 57C52 60 54 63 59 64C67 66 71 60 82 59C73 48 59 45 50 50Z"
          fill={INK}
          strokeWidth={3}
        />
      </g>
    </svg>
  );
}

/** The disguise on its own, once it has fallen off. Centred on its box. */
export function Disguise() {
  return (
    <div className="sk-thing sk-dropped">
      <DisguiseArt />
    </div>
  );
}
