import { useLayoutEffect, useRef } from "react";
import type { Drawing } from "../gen/shirts_pb";
import { drawAll } from "../canvas/strokes";

/** Pixels the drawing is rendered at. Big enough to stay sharp on a TV shirt,
 * small enough that a gallery of twelve is cheap. CSS scales it to fit. */
const RES = 640;

// A finished drawing, drawn once onto its own transparent canvas. Transparent
// so the eraser's holes show the shirt underneath.
export function DrawingImage({ drawing, className }: { drawing: Drawing; className?: string }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useLayoutEffect(() => {
    const ctx = ref.current?.getContext("2d");
    if (ctx) drawAll(ctx, drawing.strokes, RES);
  }, [drawing]);
  return <canvas ref={ref} width={RES} height={RES} className={className} aria-hidden="true" />;
}
