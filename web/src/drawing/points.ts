// Where a finger is on a drawing, for every pad in the app. Points live on a
// 1000 x 1000 square, so a drawing looks the same on any screen. No canvas and
// no React here: just the numbers.

/** Points on a drawing are in 0..CANVAS_SIZE on both axes. */
export const CANVAS_SIZE = 1000;

/** A new point closer than this to the last one is dropped. A finger reports
 * many points per pixel; keeping them all would blow the server's point cap
 * in seconds without making a line any smoother. */
export const MIN_STEP = 4;

/** A position on an element of this on-screen size, as a clamped point on the
 * square. */
export function toCanvasPoint(x: number, y: number, size: number): [number, number] {
  const scale = CANVAS_SIZE / size;
  const clamp = (v: number) => Math.min(CANVAS_SIZE, Math.max(0, Math.round(v * scale)));
  return [clamp(x), clamp(y)];
}

/** Whether a point is far enough from the stroke's last to keep. */
export function farEnough(points: number[], x: number, y: number): boolean {
  if (points.length < 2) return true;
  const dx = x - points[points.length - 2];
  const dy = y - points[points.length - 1];
  return dx * dx + dy * dy >= MIN_STEP * MIN_STEP;
}
