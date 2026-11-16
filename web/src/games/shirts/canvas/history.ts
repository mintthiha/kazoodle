// The drawing pad's undo history, as a pure reducer: no canvas, no React. Each
// finished stroke, and each clear, is one step; undo and redo walk the steps.
//
// A step is the whole list of strokes at that point, not a diff. Strokes are
// never changed once finished, so consecutive lists share them and a step costs
// one array of references.

import { MAX_POINTS, MAX_STROKES } from "../palette";

/** A finished stroke, in the wire's shape but plain data: colour, width,
 * eraser, and flat x,y points on the 1000-wide square. */
export interface PadStroke {
  color: string;
  width: number;
  erase: boolean;
  points: number[];
}

export interface History {
  /** steps[0] is the empty pad. */
  steps: PadStroke[][];
  /** Index of the step on screen. Steps after it are what redo brings back. */
  at: number;
}

export type HistoryAction =
  | { type: "add"; stroke: PadStroke }
  | { type: "undo" }
  | { type: "redo" }
  | { type: "clear" }
  | { type: "reset"; strokes: PadStroke[] };

/** How many steps undo can go back. Old enough steps are dropped; the strokes
 * they hold are still on the pad in later steps. */
export const MAX_UNDO = 100;

export function emptyHistory(): History {
  return { steps: [[]], at: 0 };
}

/** What is on the pad now. */
export function current(h: History): PadStroke[] {
  return h.steps[h.at];
}

export const canUndo = (h: History) => h.at > 0;
export const canRedo = (h: History) => h.at < h.steps.length - 1;

/** Points across every stroke on the pad. */
export function pointCount(strokes: PadStroke[]): number {
  return strokes.reduce((n, s) => n + s.points.length / 2, 0);
}

/** Whether anything visible is on the pad: at least one ink stroke. A pad of
 * eraser strokes alone is as empty as a blank one, and the server says so. */
export function hasInk(strokes: PadStroke[]): boolean {
  return strokes.some((s) => !s.erase);
}

/** Whether the pad has room for a stroke of this many more points. */
export function hasRoom(strokes: PadStroke[], morePoints: number): boolean {
  return strokes.length < MAX_STROKES && pointCount(strokes) + morePoints <= MAX_POINTS;
}

/** Push a new step, dropping anything redo could have brought back: a new
 * stroke after an undo starts a new branch, as every drawing app does. */
function push(h: History, strokes: PadStroke[]): History {
  const kept = h.steps.slice(0, h.at + 1);
  kept.push(strokes);
  const drop = Math.max(0, kept.length - 1 - MAX_UNDO);
  return { steps: kept.slice(drop), at: kept.length - 1 - drop };
}

export function historyReducer(h: History, action: HistoryAction): History {
  switch (action.type) {
    case "add":
      if (action.stroke.points.length < 2) return h;
      return push(h, [...current(h), action.stroke]);
    case "undo":
      return canUndo(h) ? { ...h, at: h.at - 1 } : h;
    case "redo":
      return canRedo(h) ? { ...h, at: h.at + 1 } : h;
    case "clear":
      // Clearing is a step of its own, so it can be undone.
      return current(h).length === 0 ? h : push(h, []);
    case "reset":
      return { steps: [action.strokes], at: 0 };
  }
}
