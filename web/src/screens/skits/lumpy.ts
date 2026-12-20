/** A closed, slightly lumpy loop round (0, 0): every point's distance from the
 * middle is nudged by its own fixed amount, so the shape never changes. */
export function lumpy(r: number, bumps: readonly number[]): string {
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
