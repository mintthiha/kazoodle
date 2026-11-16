/** Where seat `i` of `n` sits round the question on the main screen, as
 * percentages of the ring's box (50, 50 is the middle).
 *
 * Seats go down the two sides of the question, never straight above or below
 * it: that is where its kind tag and the line under it are, and a short screen
 * leaves no room there. The right side takes the first half, top to bottom,
 * and the left side the rest, bottom to top, so the order still runs clockwise.
 *
 * On each side the seats are spread evenly by height and follow the curve of
 * an ellipse, so they hug the question. Even spacing by height rather than by
 * angle matters: equal angles crowd seats together beside the question's
 * middle, where an ellipse runs almost straight up and down. Four or more on a
 * side also step in and out alternately, so neighbours sit diagonally from
 * each other and never stack. */
export function orbitPoint(i: number, n: number): { x: number; y: number } {
  const right = Math.ceil(n / 2);
  const onRight = i < right;
  const k = onRight ? right : n - right;
  const j = onRight ? i : k - 1 - (i - right);

  const height = Math.min(MAX_HEIGHT, STEP * (k - 1));
  const y = k > 1 ? 50 - height / 2 + (height * j) / (k - 1) : 50;
  const dy = (y - 50) / RY;
  let reach = RX * Math.sqrt(1 - dy * dy);
  // The last seat stays out: stepping in there would put it under a tall question.
  if (k >= 4 && j % 2 === 1 && j < k - 1) reach -= ZIGZAG;
  return { x: round(onRight ? 50 + reach : 50 - reach), y: round(y) };
}

/** The ellipse's half-width and half-height, in percent of the box. It is
 * taller than the box on purpose: only its flatter middle is used, so the
 * seats at the ends of a side are not pulled in over the question. */
const RX = 43;
const RY = 60;
/** Height between neighbours on a side, until the side is full. */
const STEP = 30;
const MAX_HEIGHT = 76;
/** How far in every other seat steps, on a crowded side. */
const ZIGZAG = 12;

const round = (v: number) => Math.round(v * 100) / 100;
