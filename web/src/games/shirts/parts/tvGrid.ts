import { useEffect, useState } from "react";

// How the main screen lays out a set of equal items (player bulbs, shirts) so
// they come out as big as the screen allows. A fixed rule like "four to a row"
// fills a wide TV but leaves half of a tall window empty, and the main screen
// is not always a TV: a laptop split with other windows is tall and narrow.

export interface Grid {
  cols: number;
  rows: number;
}

/** The columns and rows that make n items biggest in a box `aspect` times as
 * wide as it is tall, each item `cellAspect` times as wide as it is tall. Every
 * column count is tried, since n is at most twelve; a tie goes to fewer rows,
 * which reads more naturally. */
export function bestGrid(n: number, aspect: number, cellAspect = 1): Grid {
  if (n <= 1) return { cols: 1, rows: 1 };
  let best: Grid = { cols: n, rows: 1 };
  let bestSize = 0;
  for (let cols = n; cols >= 1; cols--) {
    const rows = Math.ceil(n / cols);
    // An item's height, as a share of the box's height: limited by the rows
    // stacked up, or by the columns side by side.
    const size = Math.min(1 / rows, aspect / (cols * cellAspect));
    if (size > bestSize + 1e-9) {
      best = { cols, rows };
      bestSize = size;
    }
  }
  return best;
}

/** Roughly how much height the bar, the clock, the title and the footer take
 * on the main screen, in CSS pixels. */
const CHROME = 300;

function stageAspect(): number {
  if (typeof window === "undefined") return 16 / 9;
  return window.innerWidth / Math.max(200, window.innerHeight - CHROME);
}

/** The shape of the space the main screen's stage has, kept current as the
 * window is resized. */
export function useStageAspect(): number {
  const [aspect, setAspect] = useState(stageAspect);
  useEffect(() => {
    const onResize = () => setAspect(stageAspect());
    window.addEventListener("resize", onResize);
    return () => window.removeEventListener("resize", onResize);
  }, []);
  return aspect;
}
