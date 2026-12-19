// Where the cast on the login page look. Kept apart from the hook that runs it, so
// it can be tested without a browser.

export interface Point {
  x: number;
  y: number;
}

/**
 * Which way a character looks to see the cursor, as x and y from -1 to 1. Far
 * away it looks right at it, as far round as its eyes go. Within `near` of its
 * face it looks less and less to the side, so with the cursor on its nose it
 * looks straight out of the screen, at you.
 */
export function gazeAt(face: Point, cursor: Point, near: number): Point {
  const dx = cursor.x - face.x;
  const dy = cursor.y - face.y;
  const len = Math.hypot(dx, dy);
  if (len === 0 || near <= 0) return { x: 0, y: 0 };
  const k = Math.min(1, len / near);
  return { x: (dx / len) * k, y: (dy / len) * k };
}

/** How long the eyes take to close half the gap to where they want to look. */
export const GAZE_HALF_LIFE_MS = 70;

/** Moves `from` part of the way toward `to`, by how much time has passed, so the
 * eyes keep the same pace on a 60Hz screen and a 144Hz one. */
export function easeToward(from: number, to: number, dtMs: number, halfLifeMs = GAZE_HALF_LIFE_MS): number {
  return to + (from - to) * Math.pow(0.5, Math.max(0, dtMs) / halfLifeMs);
}
