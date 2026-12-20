// What the cast throws and plays with, drawn to match them (web/art/avatars):
// one ink, one heavy line, flat colour, nothing perfectly round.

const INK = "#2a1f24";
const PAPER = "#fffaf0";

/** A closed, slightly lumpy loop round (0, 0): every point's distance from the
 * middle is nudged by its own fixed amount, so the shape never changes. */
function lumpy(r: number, bumps: readonly number[]): string {
  const n = bumps.length;
  const pts = bumps.map((b, i) => {
    const a = (i / n) * Math.PI * 2;
    return [Math.cos(a) * r * (1 + b), Math.sin(a) * r * (1 + b)];
  });
  // A smooth curve through the points: each segment's control point is the
  // point itself, and it runs between the midpoints either side of it.
  const mid = (i: number) => {
    const [ax, ay] = pts[i % n];
    const [bx, by] = pts[(i + 1) % n];
    return [(ax + bx) / 2, (ay + by) / 2];
  };
  let d = `M${mid(0).join(" ")}`;
  for (let i = 1; i <= n; i++) d += `Q${pts[i % n].join(" ")} ${mid(i).join(" ")}`;
  return `${d}Z`;
}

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
