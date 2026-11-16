/** How many columns the TV's grid of n posts gets, so twelve still fit. */
export function columnsFor(n: number): number {
  if (n <= 2) return Math.max(n, 1);
  if (n <= 4) return 2;
  if (n <= 9) return 3;
  return 4;
}
