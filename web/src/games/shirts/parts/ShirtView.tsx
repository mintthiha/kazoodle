import { useRef, type CSSProperties, type PointerEvent } from "react";
import { TextPlacement, type Drawing, type Layout } from "../gen/shirts_pb";
import { CANVAS_SIZE, INK_COLORS, SHIRT_COLORS } from "../palette";
import { DrawingImage } from "./DrawingImage";

/** What a shirt needs to be drawn: the same fields as the wire's Shirt, so a
 * design in progress and a finished shirt render through one component. */
export interface ShirtLook {
  drawing?: Drawing;
  slogan: string;
  layout?: Layout;
}

interface Props {
  shirt: ShirtLook;
  /** Set while designing: tapping or dragging on the print area moves the
   * drawing's centre there, in print-area units (0..1000). */
  onMoveArt?: (x: number, y: number) => void;
  className?: string;
  /** Read out instead of the picture, which a screen reader cannot see. */
  label?: string;
}

// The garment outline, on a 100 x 100 box. A plain crew-neck tee: the shape is
// generic on purpose, so the drawing and the slogan are what people look at.
const BODY =
  "M35 6 C39 11 61 11 65 6 L84 13 L96 33 L83 40 L78 34 L78 95 Q50 98 22 95 L22 34 L17 40 L4 33 L16 13 Z";
const COLLAR = "M35 6 C39 13 61 13 65 6";
const SEAMS = "M22 34 L16 13 M78 34 L84 13";

/** The slogan's size, as a share of the shirt's width: shorter slogans print
 * bigger, the way a real print shop would set them. */
function textSize(slogan: string): string {
  const n = [...slogan].length;
  if (n <= 12) return "6.2cqw";
  if (n <= 24) return "4.8cqw";
  if (n <= 36) return "4cqw";
  return "3.4cqw";
}

// One shirt: the outline in the shirt's colour, the drawing placed on the print
// area, and the slogan above, over or under it. Everything is sized in
// percentages and container units, so the same markup is a thumbnail on a
// phone and a hero on the TV.
export function ShirtView({ shirt, onMoveArt, className, label }: Props) {
  const area = useRef<HTMLDivElement>(null);
  const l = shirt.layout;
  const color = l?.shirtColor || SHIRT_COLORS[0];
  const ink = l?.textColor || INK_COLORS[0];
  const size = l?.artSize || 700;
  const x = l?.artX ?? 500;
  const y = l?.artY ?? 420;
  const placement = l?.text || TextPlacement.BOTTOM;

  const art: CSSProperties = {
    width: `${size / 10}%`,
    left: `${(x - size / 2) / 10}%`,
    top: `${(y - size / 2) / 10}%`,
  };

  function move(e: PointerEvent<HTMLDivElement>) {
    if (!onMoveArt || !area.current) return;
    const r = area.current.getBoundingClientRect();
    const clamp = (v: number) => Math.min(CANVAS_SIZE, Math.max(0, Math.round(v)));
    onMoveArt(
      clamp(((e.clientX - r.left) / r.width) * CANVAS_SIZE),
      clamp(((e.clientY - r.top) / r.height) * CANVAS_SIZE),
    );
  }

  return (
    <figure className={`ss-shirt ${className ?? ""}`} role="img" aria-label={label ?? shirt.slogan}>
      <svg className="ss-shirt-body" viewBox="0 0 100 100" aria-hidden="true">
        <path d={BODY} fill={color} />
        <path d={COLLAR} className="ss-shirt-line" />
        <path d={SEAMS} className="ss-shirt-line" />
      </svg>
      <div
        ref={area}
        className="ss-print"
        data-editable={onMoveArt ? "true" : undefined}
        onPointerDown={(e) => {
          if (!onMoveArt) return;
          e.currentTarget.setPointerCapture(e.pointerId);
          move(e);
        }}
        onPointerMove={(e) => {
          if (e.currentTarget.hasPointerCapture(e.pointerId)) move(e);
        }}
      >
        {shirt.drawing && shirt.drawing.strokes.length > 0 && (
          <div className="ss-art" style={art}>
            <DrawingImage drawing={shirt.drawing} />
          </div>
        )}
        {shirt.slogan && (
          <p
            className="ss-slogan"
            data-place={placement === TextPlacement.TOP ? "top" : placement === TextPlacement.MIDDLE ? "middle" : "bottom"}
            style={{ color: ink, fontSize: textSize(shirt.slogan) }}
          >
            {shirt.slogan}
          </p>
        )}
      </div>
    </figure>
  );
}
