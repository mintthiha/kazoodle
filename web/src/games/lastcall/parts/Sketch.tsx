import type { Drawing } from "../gen/lastcall_pb";
import { CANVAS_SIZE } from "../../../drawing/points";
import { PEN, pointsAttr } from "./ink";

/** The strokes of a drawing. One ink and one pen, so plain SVG does it. */
export function Ink({ strokes }: { strokes: readonly { points: readonly number[] }[] }) {
  return (
    <>
      {strokes.map((s, i) =>
        s.points.length === 2 ? (
          <circle key={i} cx={s.points[0]} cy={s.points[1]} r={PEN / 2} fill="currentColor" />
        ) : (
          <polyline key={i} points={pointsAttr(s.points)} />
        ),
      )}
    </>
  );
}

/** A finished drawing on its sheet of paper. */
export function Sketch({ drawing, label }: { drawing: Drawing | undefined; label: string }) {
  return (
    <svg className="lc-paper lc-sketch" viewBox={`0 0 ${CANVAS_SIZE} ${CANVAS_SIZE}`} strokeWidth={PEN} role="img" aria-label={label}>
      <Ink strokes={drawing?.strokes ?? []} />
    </svg>
  );
}
