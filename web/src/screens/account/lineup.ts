// Who peeks over the login form. Kept apart from the component so the picking can
// be tested without a browser.

/** How many of the cast stand behind the form. More than this and they stop
 * reading as faces on a phone. */
export const CROWD_SIZE = 5;

/**
 * Picks `size` different members of `cast` in a random order, so the line-up is
 * a little different each visit. `random` is Math.random in the app and a fixed
 * sequence in tests.
 */
export function pickCrowd<T>(
  cast: readonly T[],
  size: number,
  random: () => number = Math.random,
): T[] {
  const pool = [...cast];
  // Fisher–Yates, stopped once the front `size` places are settled.
  const n = Math.min(size, pool.length);
  for (let i = 0; i < n; i++) {
    const j = i + Math.floor(random() * (pool.length - i));
    [pool[i], pool[j]] = [pool[j], pool[i]];
  }
  return pool.slice(0, n);
}
