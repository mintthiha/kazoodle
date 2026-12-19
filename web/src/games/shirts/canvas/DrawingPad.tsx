import { useEffect, useLayoutEffect, useReducer, useRef, useState, type PointerEvent } from "react";
import { farEnough, toCanvasPoint } from "../../../drawing/points";
import { useT } from "../../../i18n";
import { INK_NAMES } from "../labels";
import { BRUSH_WIDTHS, INK_COLORS } from "../palette";
import {
  canRedo,
  canUndo,
  current,
  emptyHistory,
  hasRoom,
  historyReducer,
  pointCount,
  type PadStroke,
} from "./history";
import { drawAll, drawStroke } from "./strokes";

interface Props {
  /** A draft to start from, restored after a reload. */
  initial?: PadStroke[] | null;
  /** Called with what is on the pad whenever it changes. */
  onChange: (strokes: PadStroke[]) => void;
  disabled?: boolean;
}

interface Tool {
  color: string;
  width: number;
  erase: boolean;
}

// The pad a player draws on. It keeps its own undo history (a pure reducer, see
// history.ts) and reports every change upwards, so the parent can send the
// drawing and save a draft without reaching in.
//
// Speed is the point here. While a finger moves, only the newest segment is
// drawn, straight onto the canvas; the whole drawing is repainted only when a
// stroke ends or the history moves. React state is never touched mid-stroke,
// because a re-render for every finger event is what makes canvas apps lag.
export function DrawingPad({ initial, onChange, disabled = false }: Props) {
  const { t } = useT();
  const [history, dispatch] = useReducer(historyReducer, initial, (start) =>
    start && start.length > 0 ? historyReducer(emptyHistory(), { type: "reset", strokes: start }) : emptyHistory(),
  );
  const [tool, setTool] = useState<Tool>({ color: INK_COLORS[0], width: BRUSH_WIDTHS[1], erase: false });
  const [full, setFull] = useState(false);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  // The stroke being drawn. A ref, not state: see above.
  const live = useRef<PadStroke | null>(null);
  // The canvas's size in device pixels, which follows its size on screen.
  const [px, setPx] = useState(0);

  const strokes = current(history);

  // Match the canvas's pixel size to its size on screen times the screen's
  // density, so lines are sharp on a phone. ResizeObserver also catches the
  // phone turning sideways.
  useLayoutEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const measure = () => {
      const size = Math.round(canvas.getBoundingClientRect().width * (window.devicePixelRatio || 1));
      setPx(size);
    };
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(canvas);
    return () => ro.disconnect();
  }, []);

  // Repaint everything whenever the history or the size changes.
  useLayoutEffect(() => {
    const canvas = canvasRef.current;
    const ctx = canvas?.getContext("2d");
    if (!canvas || !ctx || px === 0) return;
    if (canvas.width !== px) {
      canvas.width = px;
      canvas.height = px;
    }
    drawAll(ctx, strokes, px);
  }, [strokes, px]);

  useEffect(() => {
    onChange(strokes);
  }, [strokes, onChange]);

  function point(e: PointerEvent<HTMLCanvasElement>): [number, number] {
    const rect = e.currentTarget.getBoundingClientRect();
    return toCanvasPoint(e.clientX - rect.left, e.clientY - rect.top, rect.width);
  }

  function onDown(e: PointerEvent<HTMLCanvasElement>) {
    if (disabled || !e.isPrimary) return;
    if (!hasRoom(strokes, 1)) {
      setFull(true);
      return;
    }
    // Keep receiving this finger's moves even if it slides off the pad;
    // toCanvasPoint clamps them to the edge.
    e.currentTarget.setPointerCapture(e.pointerId);
    const [x, y] = point(e);
    live.current = { ...tool, points: [x, y] };
    const ctx = e.currentTarget.getContext("2d");
    if (ctx) drawStroke(ctx, live.current, px);
  }

  function onMove(e: PointerEvent<HTMLCanvasElement>) {
    const s = live.current;
    if (!s) return;
    const ctx = e.currentTarget.getContext("2d");
    // A fast finger reports several positions per frame; the browser bundles
    // them as "coalesced" events, and using them all keeps curves round.
    const events = e.nativeEvent.getCoalescedEvents?.() ?? [e.nativeEvent];
    const rect = e.currentTarget.getBoundingClientRect();
    for (const ev of events) {
      const [x, y] = toCanvasPoint(ev.clientX - rect.left, ev.clientY - rect.top, rect.width);
      if (!farEnough(s.points, x, y)) continue;
      if (!hasRoom(strokes, s.points.length / 2 + 1)) {
        setFull(true);
        break;
      }
      const prev = s.points.slice(-2);
      s.points.push(x, y);
      if (ctx) drawStroke(ctx, { ...s, points: [...prev, x, y] }, px);
    }
  }

  function onUp() {
    const s = live.current;
    live.current = null;
    if (s) dispatch({ type: "add", stroke: s });
  }

  const used = pointCount(strokes);
  return (
    <div className="ss-pad" data-disabled={disabled}>
      <canvas
        ref={canvasRef}
        className="ss-pad-canvas"
        aria-label={t("ss.pad.label")}
        role="img"
        onPointerDown={onDown}
        onPointerMove={onMove}
        onPointerUp={onUp}
        onPointerCancel={onUp}
        onLostPointerCapture={onUp}
      />
      {full && <p className="hint">{t("ss.pad.full")}</p>}

      <div className="ss-tools" role="toolbar" aria-label={t("ss.pad.tools")}>
        <div className="ss-swatches" role="radiogroup" aria-label={t("ss.pad.colour")}>
          {INK_COLORS.map((c, i) => (
            <button
              key={c}
              type="button"
              role="radio"
              aria-checked={!tool.erase && tool.color === c}
              aria-label={t(INK_NAMES[i])}
              className="ss-swatch"
              style={{ background: c }}
              onClick={() => setTool({ ...tool, color: c, erase: false })}
            />
          ))}
        </div>
        <div className="ss-tool-row">
          <div className="ss-sizes" role="radiogroup" aria-label={t("ss.pad.size")}>
            {BRUSH_WIDTHS.map((w, i) => (
              <button
                key={w}
                type="button"
                role="radio"
                aria-checked={tool.width === w}
                aria-label={t("ss.pad.sizeN", { n: i + 1 })}
                className="ss-size"
                onClick={() => setTool({ ...tool, width: w })}
              >
                <span style={{ width: 6 + i * 6, height: 6 + i * 6 }} />
              </button>
            ))}
          </div>
          <button
            type="button"
            className="ss-tool"
            aria-pressed={tool.erase}
            onClick={() => setTool({ ...tool, erase: !tool.erase })}
          >
            {t("ss.pad.eraser")}
          </button>
        </div>
        <div className="ss-tool-row">
          <button type="button" className="ss-tool" disabled={!canUndo(history)} onClick={() => dispatch({ type: "undo" })}>
            {t("ss.pad.undo")}
          </button>
          <button type="button" className="ss-tool" disabled={!canRedo(history)} onClick={() => dispatch({ type: "redo" })}>
            {t("ss.pad.redo")}
          </button>
          <button
            type="button"
            className="ss-tool"
            disabled={strokes.length === 0}
            onClick={() => {
              setFull(false);
              dispatch({ type: "clear" });
            }}
          >
            {t("ss.pad.clear")}
          </button>
        </div>
      </div>
      <span className="visually-hidden" data-testid="pad-points">
        {used}
      </span>
    </div>
  );
}
