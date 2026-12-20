/** Where things go on a character, in per cent of its picture (which is
 * square). Measured off the drawings in src/avatars/art. */
interface Fit {
  /** The top of its head, for a speech bubble to sit on. */
  top: number;
  /** The middle of its eyes, and how wide a pair of glasses covers them. */
  eyes: { x: number; y: number; w: number };
  /** Where a shirt goes: from just under the mouth, sleeves and all. */
  chest: { x: number; top: number; w: number; h: number };
}

export const FITS: Record<string, Fit> = {
  duck: { top: 22, eyes: { x: 50, y: 43, w: 34 }, chest: { x: 50, top: 56, w: 64, h: 29 } },
  frog: { top: 30, eyes: { x: 51, y: 46, w: 47 }, chest: { x: 50, top: 67, w: 78, h: 22 } },
  cactus: { top: 15, eyes: { x: 50, y: 43, w: 32 }, chest: { x: 50, top: 54, w: 50, h: 21 } },
  ghost: { top: 8, eyes: { x: 51, y: 43, w: 36 }, chest: { x: 50, top: 57, w: 62, h: 28 } },
  toast: { top: 15, eyes: { x: 49, y: 43, w: 34 }, chest: { x: 50, top: 60, w: 60, h: 27 } },
  monster: { top: 20, eyes: { x: 50, y: 48, w: 36 }, chest: { x: 50, top: 67, w: 72, h: 22 } },
  cat: { top: 26, eyes: { x: 50, y: 45, w: 34 }, chest: { x: 50, top: 59, w: 68, h: 30 } },
  penguin: { top: 14, eyes: { x: 51, y: 44, w: 32 }, chest: { x: 50, top: 60, w: 64, h: 28 } },
};

/** For a character added to the cast but not measured yet. */
const ROUGHLY: Fit = { top: 20, eyes: { x: 50, y: 44, w: 34 }, chest: { x: 50, top: 60, w: 64, h: 26 } };

export function fitFor(id: string): Fit {
  return FITS[id] ?? ROUGHLY;
}
