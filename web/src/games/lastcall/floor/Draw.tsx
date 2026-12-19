import { useRef, useState, type PointerEvent } from "react";
import { CANVAS_SIZE, farEnough, toCanvasPoint } from "../../../drawing/points";
import { useT } from "../../../i18n";
import { PEN, pointsAttr } from "../parts/ink";
import { Ink } from "../parts/Sketch";
import { useAutoSend } from "../useAutoSend";
import type { ActProps } from "./act";

/** The server's caps on one drawing (maxStrokes, maxPoints in ballot.go). */
const MAX_STROKES = 150;
const MAX_POINTS = 2500;

/** The Worst Sketch: a sheet of paper, one pen, undo. Far simpler than Shirt
 * Showdown's pad, on purpose: there are fifty seconds and the aim is only not
 * to be the worst.
 *
 * While a finger moves, the line grows by writing straight to one SVG element.
 * React state changes only when a stroke ends; re-rendering for every finger
 * event is what makes drawing lag. */
export function Draw({ step, view, left, sending, errorKey, onMove }: ActProps) {
  const { t } = useT();
  const [strokes, setStrokes] = useState<number[][]>([]);
  const live = useRef<number[] | null>(null);
  const line = useRef<SVGPolylineElement>(null);
  const used = strokes.reduce((n, s) => n + s.length / 2, 0);
  const full = strokes.length >= MAX_STROKES || used >= MAX_POINTS;

  const send = () => onMove({ case: "drawing", value: { strokes: strokes.map((points) => ({ points })) } });
  useAutoSend(left, strokes.length > 0 && !sending, send);

  function onDown(e: PointerEvent<SVGSVGElement>) {
    if (!e.isPrimary || full || view.paused) return;
    // Keep receiving this finger's moves even if it slides off the paper;
    // toCanvasPoint clamps them to the edge.
    e.currentTarget.setPointerCapture(e.pointerId);
    live.current = at(e.currentTarget, e.nativeEvent);
    show();
  }
  function onMoved(e: PointerEvent<SVGSVGElement>) {
    const s = live.current;
    if (!s) return;
    // A fast finger reports several positions per frame, bundled as
    // "coalesced" events; using them all keeps curves round.
    for (const ev of e.nativeEvent.getCoalescedEvents?.() ?? [e.nativeEvent]) {
      const [x, y] = at(e.currentTarget, ev);
      if (farEnough(s, x, y) && used + s.length / 2 < MAX_POINTS) s.push(x, y);
    }
    show();
  }
  function onUp() {
    const s = live.current;
    live.current = null;
    show();
    if (s) setStrokes((cur) => [...cur, s]);
  }
  function show() {
    line.current?.setAttribute("points", pointsAttr(live.current ?? []));
  }

  return (
    <>
      <p className="lc-small-head">{t("lc.sketch.title")}</p>
      <h1>{step.prompt}</h1>
      <svg
        className="lc-paper lc-pad"
        viewBox={`0 0 ${CANVAS_SIZE} ${CANVAS_SIZE}`}
        strokeWidth={PEN}
        role="img"
        aria-label={t("lc.sketch.pad")}
        onPointerDown={onDown}
        onPointerMove={onMoved}
        onPointerUp={onUp}
        onPointerCancel={onUp}
      >
        <Ink strokes={strokes.map((points) => ({ points }))} />
        <polyline ref={line} />
      </svg>
      {(errorKey || full) && <p className="hint">{errorKey ? t(errorKey) : t("lc.sketch.full")}</p>}
      <div className="lc-pad-tools">
        <button className="secondary" disabled={strokes.length === 0} onClick={() => setStrokes(strokes.slice(0, -1))}>
          {t("lc.sketch.undo")}
        </button>
        <button className="secondary" disabled={strokes.length === 0} onClick={() => setStrokes([])}>
          {t("lc.sketch.clear")}
        </button>
      </div>
      <div className="dock">
        <button className="primary" disabled={sending || view.paused || strokes.length === 0} onClick={send}>
          {t("lc.sketch.send")}
        </button>
      </div>
    </>
  );
}

/** Where a pointer is on the paper. */
function at(svg: SVGSVGElement, e: { clientX: number; clientY: number }): [number, number] {
  const r = svg.getBoundingClientRect();
  return toCanvasPoint(e.clientX - r.left, e.clientY - r.top, r.width);
}
