// The fixed colours and brush sizes. These mirror the server's lists in
// server/internal/games/shirts/art.go, which is the side that decides: a colour
// missing here is merely not offered, one missing there is refused.

/** Points on a drawing are in 0..CANVAS_SIZE on both axes. */
export const CANVAS_SIZE = 1000;

/** The server's caps on one drawing (shirts.maxStrokes, shirts.maxPoints). */
export const MAX_STROKES = 400;
export const MAX_POINTS = 8000;

export const INK_COLORS = [
  "#111111",
  "#ffffff",
  "#e53935",
  "#fb8c00",
  "#fdd835",
  "#43a047",
  "#1e88e5",
  "#8e24aa",
  "#ec407a",
  "#6d4c41",
] as const;

export const SHIRT_COLORS = [
  "#f5f5f5",
  "#1a1a1a",
  "#9e9e9e",
  "#c62828",
  "#1a237e",
  "#2e7d32",
  "#f9a825",
  "#f48fb1",
  "#4fc3f7",
  "#ef6c00",
] as const;

/** Line widths on the 1000-wide square: fine, medium, thick, huge. */
export const BRUSH_WIDTHS = [6, 14, 28, 56] as const;

/** How much a drawing may be scaled on a shirt (shirts.minArtSize..maxArtSize). */
export const MIN_ART_SIZE = 250;
export const MAX_ART_SIZE = 1000;

/** Whether ink of this colour reads on that shirt: a rough luminance check,
 * enough to pick a default text colour that will not vanish. */
export function isDark(hex: string): boolean {
  const n = parseInt(hex.slice(1), 16);
  const r = (n >> 16) & 255;
  const g = (n >> 8) & 255;
  const b = n & 255;
  return 0.299 * r + 0.587 * g + 0.114 * b < 140;
}

/** The ink a slogan defaults to on a shirt of this colour. */
export function contrastInk(shirt: string): string {
  return isDark(shirt) ? INK_COLORS[1] : INK_COLORS[0];
}
