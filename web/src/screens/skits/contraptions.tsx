// The bigger props, for the scenes in antics.ts. Drawn the same way as the
// ones in things.tsx: one ink, one heavy line, flat colour.

import { lumpy } from "./lumpy";

const INK = "#2a1f24";
const PAPER = "#fffaf0";

/** A banana peel lying on its stalk side, centred on its box. */
export function Banana() {
  return (
    <svg className="sk-thing" viewBox="-36 -30 72 56" width={72} height={56}>
      <g fill="#ffd21f" stroke={INK} strokeWidth={4.5} strokeLinejoin="round" strokeLinecap="round">
        <path d="M-3 -14C-17 -12 -29 -1 -32 16C-22 18 -11 12 -4 1Z" />
        <path d="M4 -14C18 -12 29 0 32 15C22 19 11 12 4 1Z" />
        <path d="M-7 -15C-12 -2 -9 14 1 21C10 13 12 -2 7 -15Z" />
        <path d="M-6 -13L-4 -25L5 -26L7 -13Z" fill="#8a5a2b" />
      </g>
    </svg>
  );
}

/** A round black bomb with its fuse alight, centred on its box. */
export function Bomb() {
  return (
    <svg className="sk-thing" viewBox="-36 -48 72 78" width={72} height={78}>
      <path
        d={lumpy(25, [0.03, -0.02, 0.03, 0, -0.03, 0.02, -0.02, 0.02])}
        fill="#4a3d45"
        stroke={INK}
        strokeWidth={5}
      />
      <path d="M-15 -7C-13 -13 -8 -16 -3 -17" fill="none" stroke={PAPER} strokeWidth={4.5} strokeLinecap="round" />
      <path d="M4 -24L15 -19L19 -27L8 -32Z" fill="#8d8088" stroke={INK} strokeWidth={4} strokeLinejoin="round" />
      <path d="M14 -29C14 -38 20 -41 25 -37" fill="none" stroke={INK} strokeWidth={4.5} strokeLinecap="round" />
      <path
        className="sk-spark"
        d="M25 -47L28 -40L35 -39L29 -34L31 -27L25 -31L18 -28L21 -35L16 -40L23 -40Z"
        fill="#ffb01f"
        stroke={INK}
        strokeWidth={3}
        strokeLinejoin="round"
      />
    </svg>
  );
}

/** The jagged edge of an explosion: long and short points by turns. */
function jagged(points: number, long: number, short: number): string {
  const at = (i: number) => {
    const a = (i / (points * 2)) * Math.PI * 2;
    // The odd point is longer, or it looks like a star off a flag.
    const r = i % 2 ? short : long * (i % 3 ? 0.86 : 1);
    return `${(Math.cos(a) * r).toFixed(1)} ${(Math.sin(a) * r).toFixed(1)}`;
  };
  return `M${Array.from({ length: points * 2 }, (_, i) => at(i)).join("L")}Z`;
}

/** An explosion, centred on its box. */
export function Boom() {
  return (
    <svg className="sk-thing" viewBox="-120 -120 240 240" width={240} height={240}>
      <g stroke={INK} strokeWidth={6} strokeLinejoin="round">
        <path d={jagged(11, 112, 74)} fill="#ff7a1f" />
        <path d={jagged(9, 76, 48)} fill="#ffd21f" strokeWidth={5} />
        <path d={jagged(7, 40, 25)} fill={PAPER} strokeWidth={4} />
      </g>
    </svg>
  );
}

/** A giant snowball that has picked a few things up on its way, 132 design
 * pixels across and centred on its box. Rolls to the right, or `back`. */
export function Boulder({ back }: { back: boolean }) {
  return (
    <svg className={`sk-thing sk-spin${back ? " sk-back" : ""}`} viewBox="-84 -84 168 168" width={168} height={168}>
      <g stroke={INK} strokeLinecap="round" strokeLinejoin="round">
        {/* A carrot and a twig, both stuck in with their ends showing. */}
        <path d="M44 -40L76 -62L58 -27Z" fill="#ff8a2b" strokeWidth={5} />
        <path d="M-46 38L-74 58M-62 50L-64 66M-60 48L-77 43" fill="none" strokeWidth={6} />
        <path
          d={lumpy(63, [0.05, -0.02, 0.04, -0.04, 0.03, 0.05, -0.03, 0.02, -0.04, 0.04])}
          fill={PAPER}
          strokeWidth={6}
        />
        <path
          d="M-42 -8C-38 -28 -22 -40 -4 -42M40 10C36 28 20 40 4 42M-20 4C-18 -6 -10 -14 0 -16M18 -6C20 2 16 10 8 14M-30 26L-27 29M24 -30L27 -27"
          fill="none"
          strokeWidth={5}
        />
      </g>
    </svg>
  );
}

/** A trampoline seen from the side, 60 design pixels tall and centred on its box. */
export function Trampoline() {
  return (
    <svg className="sk-thing" viewBox="-105 -32 210 64" width={210} height={64}>
      <g stroke={INK} strokeLinecap="round" strokeLinejoin="round">
        <path d="M-76 -8L-84 27M76 -8L84 27M-34 -4L-38 28M34 -4L38 28" fill="none" strokeWidth={9} />
        <path d="M-98 -15C-96 -27 96 -28 98 -16C97 -3 -96 -2 -98 -15Z" fill="#e8433f" strokeWidth={5} />
        <path d="M-78 -16C-70 -22 70 -22 78 -16C70 -11 -70 -11 -78 -16Z" fill="#4a3d45" strokeWidth={4} />
      </g>
    </svg>
  );
}

/** A flying saucer, centred on its box. Nobody seems to be driving. */
export function Ufo() {
  return (
    <div className="sk-thing sk-ufo">
      <svg className="sk-hover" viewBox="-110 -66 220 120" width={220} height={120} display="block">
        <g stroke={INK} strokeLinecap="round" strokeLinejoin="round">
          <path d="M-46 -4C-48 -42 -26 -60 1 -60C28 -60 48 -41 46 -4Z" fill="#a9e8f5" strokeWidth={6} />
          <path d="M-26 -22C-25 -35 -18 -43 -8 -46" fill="none" stroke={PAPER} strokeWidth={6} />
          <path d="M-34 26L-24 44H25L35 26Z" fill="#8d8088" strokeWidth={6} />
          <path
            d="M-103 9C-92 -14 -46 -17 1 -17C50 -17 93 -13 103 10C88 30 46 34 0 34C-47 34 -90 30 -103 9Z"
            fill="#b9a7ff"
            strokeWidth={6}
          />
          <circle cx={-64} cy={9} r={8} fill="#ffd21f" strokeWidth={4.5} />
          <circle cx={-22} cy={13} r={8} fill="#ff7ab8" strokeWidth={4.5} />
          <circle cx={22} cy={13} r={8} fill="#ffd21f" strokeWidth={4.5} />
          <circle cx={64} cy={9} r={8} fill="#ff7ab8" strokeWidth={4.5} />
        </g>
      </svg>
    </div>
  );
}

/** The light under a flying saucer, reaching down to the floor. */
export function Beam() {
  return (
    <svg className="sk-thing" viewBox="0 0 220 380" width={220} height={380}>
      <path d="M82 0H138L216 366C160 384 60 384 4 366Z" fill="#fff09a" opacity={0.88} />
    </svg>
  );
}
