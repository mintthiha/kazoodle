import { useEffect, useState } from "react";

/** Counts from `from` up to `to` over about a second, for a score that has
 * just gone up. Reduced motion, or nothing to count, shows the total at once. */
export function useCountUp(from: number, to: number): number {
  const [n, setN] = useState(to === from ? to : from);
  useEffect(() => {
    const still = typeof matchMedia === "function" && matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (still || from === to) {
      setN(to);
      return;
    }
    const start = performance.now();
    const ms = 1100;
    let frame = 0;
    const tick = (now: number) => {
      const k = Math.min(1, (now - start) / ms);
      // Ease out: fast at first, settling on the total.
      setN(Math.round(from + (to - from) * (1 - (1 - k) ** 3)));
      if (k < 1) frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [from, to]);
  return n;
}
