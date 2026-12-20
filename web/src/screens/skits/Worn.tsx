import type { CSSProperties } from "react";
import { fitFor } from "./fits";
import { DisguiseArt } from "./things";
import type { Print, Wear } from "./skits";

const INK = "#2a1f24";

/** Each shirt's cloth, and the picture on its front, drawn about (0, 0). */
const SHIRTS: Record<Print, { cloth: string; trim: string; art: React.ReactNode }> = {
  egg: {
    cloth: "#ff7ab8",
    trim: "#18a999",
    art: (
      <>
        <path
          d="M-19 2C-21 -9 -10 -17 0 -14C9 -19 21 -10 19 1C21 12 8 17 0 14C-10 18 -19 12 -19 2Z"
          fill="#fffaf0"
          stroke={INK}
          strokeWidth={3}
        />
        <circle cx={2} cy={0} r={7} fill="#ffc21a" stroke={INK} strokeWidth={3} />
      </>
    ),
  },
  fish: {
    cloth: "#b6e02c",
    trim: "#7a3ff0",
    art: (
      <>
        <path
          d="M-20 -10L-10 0C-3 -14 13 -14 21 0C13 13 -3 13 -10 2L-20 11Z"
          fill="#ff8a2b"
          stroke={INK}
          strokeWidth={3}
          strokeLinejoin="round"
        />
        <circle cx={11} cy={-2} r={2.6} fill={INK} />
      </>
    ),
  },
  bolt: {
    cloth: "#2bc0f5",
    trim: "#e8433f",
    art: <path d="M4 -18L-12 3H-2L-5 18L13 -5H2Z" fill="#ffd92e" stroke={INK} strokeWidth={3} strokeLinejoin="round" />,
  },
  eye: {
    cloth: "#ff9a3c",
    trim: "#2f55e0",
    art: (
      <>
        <path d="M-21 0C-10 -16 11 -15 21 1C10 15 -11 15 -21 0Z" fill="#fffaf0" stroke={INK} strokeWidth={3} />
        <circle cx={2} cy={0} r={6.5} fill={INK} />
      </>
    ),
  },
};

/** A tee laid out flat: a deep neckline for a mouth to show over, and short
 * sleeves that cap the tops of the arms. */
const TEE = "M30 4Q50 36 70 4L84 8L100 44L84 56L81 46L83 95Q50 106 17 95L19 46L16 56L0 44L16 8Z";

const box = (x: number, y: number, w: number, h?: number): CSSProperties => ({
  left: `${x - w / 2}%`,
  top: `${y}%`,
  width: `${w}%`,
  height: h === undefined ? undefined : `${h}%`,
});

/** A costume, laid over the picture of the character with this id. */
export function Worn({ wear, id }: { wear: Wear; id: string }) {
  const fit = fitFor(id);
  if (wear === "disguise") {
    const { x, y, w } = fit.eyes;
    // The lenses' middle is 30% of the way down the drawing, which is 0.7 as
    // tall as it is wide.
    return (
      <div className="sk-worn" style={box(x, y - w * 0.7 * 0.3, w)}>
        <DisguiseArt />
      </div>
    );
  }
  const { x, top, w, h } = fit.chest;
  const { cloth, trim, art } = SHIRTS[wear.slice("shirt-".length) as Print];
  return (
    <div className="sk-worn" style={box(x, top, w, h)}>
      {/* The cloth stretches to the body; the picture on it never does. */}
      <svg className="sk-cloth" viewBox="0 0 100 100" preserveAspectRatio="none">
        <path d={TEE} fill={cloth} />
        <path d="M18 84Q50 95 82 84L83 95Q50 106 17 95Z" fill={trim} />
        <path d="M33 5Q50 42 67 5" fill="none" stroke={trim} strokeWidth={9} />
        <path d={TEE} fill="none" stroke={INK} strokeWidth={3.5} strokeLinejoin="round" />
      </svg>
      <svg className="sk-print" viewBox="-22 -22 44 44">
        {art}
      </svg>
    </div>
  );
}
