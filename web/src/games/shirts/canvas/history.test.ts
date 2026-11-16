import { describe, expect, it } from "vitest";
import { MAX_POINTS, MAX_STROKES } from "../palette";
import {
  MAX_UNDO,
  canRedo,
  canUndo,
  current,
  emptyHistory,
  hasInk,
  hasRoom,
  historyReducer,
  type History,
  type HistoryAction,
  type PadStroke,
} from "./history";
import { farEnough, fromDrawing, toCanvasPoint, toDrawing } from "./strokes";

const ink = (n: number): PadStroke => ({ color: "#111111", width: 14, erase: false, points: [n, n, n + 10, n + 10] });
const eraser: PadStroke = { color: "", width: 28, erase: true, points: [5, 5] };

const run = (...actions: HistoryAction[]): History => actions.reduce(historyReducer, emptyHistory());

describe("history", () => {
  it("adds, undoes and redoes strokes", () => {
    let h = run({ type: "add", stroke: ink(1) }, { type: "add", stroke: ink(2) });
    expect(current(h)).toEqual([ink(1), ink(2)]);
    h = historyReducer(h, { type: "undo" });
    expect(current(h)).toEqual([ink(1)]);
    expect(canRedo(h)).toBe(true);
    h = historyReducer(h, { type: "redo" });
    expect(current(h)).toEqual([ink(1), ink(2)]);
    expect(canRedo(h)).toBe(false);
  });

  it("drops the redo branch when a new stroke comes after an undo", () => {
    const h = run({ type: "add", stroke: ink(1) }, { type: "add", stroke: ink(2) }, { type: "undo" }, { type: "add", stroke: ink(3) });
    expect(current(h)).toEqual([ink(1), ink(3)]);
    expect(canRedo(h)).toBe(false);
  });

  it("treats undo and redo past the ends as no-ops", () => {
    const empty = emptyHistory();
    expect(historyReducer(empty, { type: "undo" })).toBe(empty);
    expect(historyReducer(empty, { type: "redo" })).toBe(empty);
    expect(canUndo(empty)).toBe(false);
  });

  it("makes clear a step that undo brings back", () => {
    let h = run({ type: "add", stroke: ink(1) }, { type: "clear" });
    expect(current(h)).toEqual([]);
    h = historyReducer(h, { type: "undo" });
    expect(current(h)).toEqual([ink(1)]);
  });

  it("does not add a step for clearing an empty pad, or for a stroke with no points", () => {
    const empty = emptyHistory();
    expect(historyReducer(empty, { type: "clear" })).toBe(empty);
    expect(historyReducer(empty, { type: "add", stroke: { ...ink(1), points: [] } })).toBe(empty);
  });

  it("forgets the oldest steps past the undo limit but keeps the drawing", () => {
    const actions: HistoryAction[] = [];
    for (let i = 0; i < MAX_UNDO + 20; i++) actions.push({ type: "add", stroke: ink(i) });
    let h = run(...actions);
    expect(h.steps.length).toBe(MAX_UNDO + 1);
    expect(current(h).length).toBe(MAX_UNDO + 20);
    for (let i = 0; i < MAX_UNDO + 5; i++) h = historyReducer(h, { type: "undo" });
    expect(current(h).length).toBe(20);
  });

  it("restores a saved draft as a fresh start", () => {
    const h = run({ type: "add", stroke: ink(9) }, { type: "reset", strokes: [ink(1), ink(2)] });
    expect(current(h)).toEqual([ink(1), ink(2)]);
    expect(canUndo(h)).toBe(false);
  });
});

describe("pad limits", () => {
  it("counts only ink as a drawing", () => {
    expect(hasInk([])).toBe(false);
    expect(hasInk([eraser])).toBe(false);
    expect(hasInk([eraser, ink(1)])).toBe(true);
  });

  it("stops at the server's caps", () => {
    expect(hasRoom([], MAX_POINTS)).toBe(true);
    expect(hasRoom([], MAX_POINTS + 1)).toBe(false);
    const full = Array.from({ length: MAX_STROKES }, (_, i) => ink(i % 900));
    expect(hasRoom(full, 1)).toBe(false);
  });
});

describe("strokes", () => {
  it("maps screen positions onto the square and clamps the edges", () => {
    expect(toCanvasPoint(150, 75, 300)).toEqual([500, 250]);
    expect(toCanvasPoint(-20, 400, 300)).toEqual([0, 1000]);
  });

  it("drops points too close to the last", () => {
    expect(farEnough([], 0, 0)).toBe(true);
    expect(farEnough([10, 10], 12, 11)).toBe(false);
    expect(farEnough([10, 10], 14, 10)).toBe(true);
  });

  it("round-trips through the wire's shape, without a colour on the eraser", () => {
    const d = toDrawing([ink(1), { ...eraser, color: "#e53935" }]);
    expect(d.strokes[1].color).toBe("");
    expect(fromDrawing(d)).toEqual([ink(1), eraser]);
  });
});
