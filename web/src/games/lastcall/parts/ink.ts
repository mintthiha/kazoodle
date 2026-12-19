// How a stroke is written as SVG, for the pad and for finished drawings.

/** The pen's width, on the 1000-wide page. */
export const PEN = 14;

/** A stroke as SVG wants it: "x,y x,y". */
export function pointsAttr(points: readonly number[]): string {
  const out: string[] = [];
  for (let i = 0; i + 1 < points.length; i += 2) out.push(`${points[i]},${points[i + 1]}`);
  return out.join(" ");
}
