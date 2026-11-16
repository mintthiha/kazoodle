// Stroke maths and drawing, shared by the pad you draw on and every place a
// finished drawing is shown. Points live on a 1000 x 1000 square, so a drawing
// looks the same on a phone, a shirt and the TV.

import { create } from "@bufbuild/protobuf";
import { DrawingSchema, type Drawing } from "../gen/shirts_pb";
import { CANVAS_SIZE } from "../palette";
import type { PadStroke } from "./history";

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

/** The pad's strokes as the wire's Drawing. */
export function toDrawing(strokes: PadStroke[]): Drawing {
  return create(DrawingSchema, {
    strokes: strokes.map((s) => ({
      color: s.erase ? "" : s.color,
      width: s.width,
      erase: s.erase,
      points: s.points,
    })),
  });
}

/** A Drawing back as pad strokes, for a draft restored from storage. */
export function fromDrawing(d: Drawing): PadStroke[] {
  return d.strokes.map((s) => ({ color: s.color, width: s.width, erase: s.erase, points: [...s.points] }));
}

/** The minimal shape both PadStroke and the wire's Stroke satisfy. */
interface Drawable {
  color: string;
  width: number;
  erase: boolean;
  points: readonly number[];
}

/** Draw one stroke onto a 2D context whose canvas is `px` pixels square.
 *
 * The eraser draws with "destination-out", which clears pixels instead of
 * painting them. The canvas is transparent, so erased parts show whatever is
 * behind it: the white of the pad while drawing, the shirt once printed. */
export function drawStroke(ctx: CanvasRenderingContext2D, s: Drawable, px: number): void {
  const k = px / CANVAS_SIZE;
  ctx.globalCompositeOperation = s.erase ? "destination-out" : "source-over";
  ctx.strokeStyle = s.erase ? "#000" : s.color;
  ctx.fillStyle = ctx.strokeStyle;
  ctx.lineWidth = s.width * k;
  ctx.lineCap = "round";
  ctx.lineJoin = "round";

  const p = s.points;
  if (p.length === 2) {
    // A tap. A zero-length line with a round cap draws nothing in some
    // browsers, so a dot is a filled circle.
    ctx.beginPath();
    ctx.arc(p[0] * k, p[1] * k, (s.width * k) / 2, 0, Math.PI * 2);
    ctx.fill();
    return;
  }
  ctx.beginPath();
  ctx.moveTo(p[0] * k, p[1] * k);
  for (let i = 2; i < p.length; i += 2) ctx.lineTo(p[i] * k, p[i + 1] * k);
  ctx.stroke();
}

/** Clear the canvas and draw every stroke, in order. */
export function drawAll(ctx: CanvasRenderingContext2D, strokes: readonly Drawable[], px: number): void {
  ctx.globalCompositeOperation = "source-over";
  ctx.clearRect(0, 0, px, px);
  for (const s of strokes) drawStroke(ctx, s, px);
  ctx.globalCompositeOperation = "source-over";
}
