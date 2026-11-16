import { create } from "@bufbuild/protobuf";
import { useEffect, useRef, useState } from "react";
import { useCountdown } from "../../../clock/useCountdown";
import { useT, type MessageKey } from "../../../i18n";
import { LayoutSchema, TextPlacement, type Layout, type YourHand } from "../gen/shirts_pb";
import { INK_NAMES, PLACEMENT_LABELS, SHIRT_NAMES } from "../labels";
import { INK_COLORS, MAX_ART_SIZE, MIN_ART_SIZE, SHIRT_COLORS, contrastInk } from "../palette";
import { DrawingImage } from "./DrawingImage";
import { ShirtView } from "./ShirtView";

/** Ready-made arrangements: one tap gets a good-looking shirt, and the controls
 * below fine-tune from there. */
const PRESETS: { key: MessageKey; art: { x: number; y: number; size: number }; text: TextPlacement }[] = [
  { key: "ss.design.presetClassic", art: { x: 500, y: 400, size: 720 }, text: TextPlacement.BOTTOM },
  { key: "ss.design.presetHeadline", art: { x: 500, y: 600, size: 720 }, text: TextPlacement.TOP },
  { key: "ss.design.presetOverlay", art: { x: 500, y: 500, size: 950 }, text: TextPlacement.MIDDLE },
  { key: "ss.design.presetPocket", art: { x: 280, y: 240, size: 380 }, text: TextPlacement.BOTTOM },
];

function presetLayout(i: number, shirtColor: string, textColor: string): Layout {
  const p = PRESETS[i];
  return create(LayoutSchema, {
    shirtColor,
    textColor,
    artX: p.art.x,
    artY: p.art.y,
    artSize: p.art.size,
    text: p.text,
  });
}

interface Props {
  hand: YourHand;
  seconds: number;
  clockKey: string;
  sending: boolean;
  serverError: MessageKey | null;
  onSubmit: (drawingId: string, sloganId: string, layout: Layout) => void;
}

// Putting a shirt together: pick a drawing and a slogan from the hand, then
// colour, layout, size and position, with a live preview. When this phone's
// clock runs out, the shirt is sent as it stands.
export function Designer({ hand, seconds, clockKey, sending, serverError, onSubmit }: Props) {
  const { t } = useT();
  const [drawingId, setDrawingId] = useState(hand.drawings[0]?.id ?? "");
  const [sloganId, setSloganId] = useState(hand.slogans[0]?.id ?? "");
  const [layout, setLayout] = useState<Layout>(() => presetLayout(0, SHIRT_COLORS[0], contrastInk(SHIRT_COLORS[0])));
  const drawing = hand.drawings.find((d) => d.id === drawingId)?.drawing;
  const slogan = hand.slogans.find((s) => s.id === sloganId)?.text ?? "";

  const patch = (p: Partial<Layout>) => setLayout((l) => create(LayoutSchema, { ...l, ...p }));

  // The clock's last-second send reads the newest choices through a ref, not
  // the values captured when the effect was made.
  const latest = useRef({ drawingId, sloganId, layout });
  latest.current = { drawingId, sloganId, layout };
  const left = useCountdown(seconds, clockKey);
  const autoSent = useRef(false);
  useEffect(() => {
    if (left !== 0 || sending || autoSent.current) return;
    autoSent.current = true;
    const c = latest.current;
    onSubmit(c.drawingId, c.sloganId, c.layout);
    // Fires once, when this phone's clock reaches zero.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [left, sending]);

  return (
    <>
      <div className="ss-design-preview">
        <ShirtView
          shirt={{ drawing, slogan, layout }}
          className="ss-shirt-hero"
          onMoveArt={(artX, artY) => patch({ artX, artY })}
          label={t("ss.design.preview")}
        />
        <p className="status ss-centre">{t("ss.design.dragHint")}</p>
      </div>

      {hand.drawings.length > 1 && (
        <fieldset className="ss-pick">
          <legend>{t("ss.design.pickDrawing")}</legend>
          <div className="ss-pick-row">
            {hand.drawings.map((d, i) => (
              <label key={d.id} className="ss-pick-card">
                <input
                  type="radio"
                  className="visually-hidden"
                  name="ss-drawing"
                  checked={drawingId === d.id}
                  onChange={() => setDrawingId(d.id)}
                />
                <span className="ss-pick-art">
                  {d.drawing && <DrawingImage drawing={d.drawing} />}
                  <span className="visually-hidden">{t("ss.design.drawingN", { n: i + 1 })}</span>
                </span>
              </label>
            ))}
          </div>
        </fieldset>
      )}

      {hand.slogans.length > 1 && (
        <fieldset className="ss-pick">
          <legend>{t("ss.design.pickSlogan")}</legend>
          <div className="ss-slogan-picks">
            {hand.slogans.map((s) => (
              <label key={s.id} className="choice-option ss-slogan-pick">
                <input
                  type="radio"
                  className="visually-hidden"
                  name="ss-slogan"
                  checked={sloganId === s.id}
                  onChange={() => setSloganId(s.id)}
                />
                <span>{s.text}</span>
              </label>
            ))}
          </div>
        </fieldset>
      )}

      <fieldset className="ss-pick">
        <legend>{t("ss.design.layout")}</legend>
        <div className="ss-chips">
          {PRESETS.map((p, i) => (
            <button
              key={p.key}
              type="button"
              className="ss-chip"
              onClick={() => setLayout(presetLayout(i, layout.shirtColor, layout.textColor))}
            >
              {t(p.key)}
            </button>
          ))}
        </div>
      </fieldset>

      <fieldset className="ss-pick">
        <legend>{t("ss.design.shirtColour")}</legend>
        <div className="ss-swatches" role="radiogroup">
          {SHIRT_COLORS.map((c, i) => (
            <button
              key={c}
              type="button"
              role="radio"
              aria-checked={layout.shirtColor === c}
              aria-label={t(SHIRT_NAMES[i])}
              className="ss-swatch"
              style={{ background: c }}
              // A new shirt colour brings a readable text colour with it;
              // the text swatches below can still override it.
              onClick={() => patch({ shirtColor: c, textColor: contrastInk(c) })}
            />
          ))}
        </div>
      </fieldset>

      <fieldset className="ss-pick">
        <legend>{t("ss.design.textColour")}</legend>
        <div className="ss-swatches" role="radiogroup">
          {INK_COLORS.map((c, i) => (
            <button
              key={c}
              type="button"
              role="radio"
              aria-checked={layout.textColor === c}
              aria-label={t(INK_NAMES[i])}
              className="ss-swatch"
              style={{ background: c }}
              onClick={() => patch({ textColor: c })}
            />
          ))}
        </div>
      </fieldset>

      <fieldset className="ss-pick">
        <legend>{t("ss.design.textPlace")}</legend>
        <div className="choice-track">
          {PLACEMENT_LABELS.map((p) => (
            <label key={p.value} className="choice-option">
              <input
                type="radio"
                className="visually-hidden"
                name="ss-place"
                checked={layout.text === p.value}
                onChange={() => patch({ text: p.value })}
              />
              <span>{t(p.key)}</span>
            </label>
          ))}
        </div>
      </fieldset>

      <label className="field ss-range">
        <span>{t("ss.design.size")}</span>
        <input
          type="range"
          min={MIN_ART_SIZE}
          max={MAX_ART_SIZE}
          step={10}
          value={layout.artSize}
          onChange={(e) => patch({ artSize: Number(e.target.value) })}
        />
      </label>

      {serverError && <p className="hint">{t(serverError)}</p>}
      <div className="dock">
        <button className="primary" disabled={sending} onClick={() => onSubmit(drawingId, sloganId, layout)}>
          {t("ss.design.print")}
        </button>
      </div>
    </>
  );
}
