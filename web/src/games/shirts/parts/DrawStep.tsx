import { useCallback, useEffect, useRef, useState } from "react";
import { useCountdown } from "../../../clock/useCountdown";
import { useT, type MessageKey } from "../../../i18n";
import { clearDraft, draftKey, loadDraft, saveDraft } from "../canvas/draft";
import { DrawingPad } from "../canvas/DrawingPad";
import { hasInk, type PadStroke } from "../canvas/history";
import { toDrawing } from "../canvas/strokes";
import type { Drawing } from "../gen/shirts_pb";
import { IDEA_KEYS } from "../labels";
import type { View } from "../view";
import { DrawingImage } from "./DrawingImage";

interface Props {
  view: View;
  roomCode: string;
  sending: boolean;
  serverError: MessageKey | null;
  onSubmit: (index: number, drawing: Drawing) => void;
}

// The draw phase on a phone: one pad per drawing, in turn. The pad is keyed by
// which drawing is due, so the server accepting one is what clears the pad for
// the next, and a refusal leaves the picture where it was.
//
// When the phase's clock reaches zero on this phone, whatever is on the pad is
// sent as it is: half a drawing beats none. The server's clock runs a couple
// of seconds longer than the one shown, for exactly this message.
export function DrawStep({ view, roomCode, sending, serverError, onSubmit }: Props) {
  const { t } = useT();
  const index = view.drawDone;
  const key = draftKey(roomCode, view.intro.round, index);
  const [strokes, setStrokes] = useState<PadStroke[]>([]);
  // What was on the pad as the last frame ended, for the clock's last-second
  // send, which runs in an effect and must not see a stale value.
  const latest = useRef<PadStroke[]>([]);
  const left = useCountdown(view.seconds, view.clockKey);
  const autoSent = useRef("");

  const onChange = useCallback(
    (s: PadStroke[]) => {
      latest.current = s;
      setStrokes(s);
      saveDraft(key, s);
    },
    [key],
  );

  function submit() {
    if (!hasInk(latest.current)) return;
    onSubmit(index, toDrawing(latest.current));
  }

  // The accepted drawing's draft is no longer needed.
  useEffect(() => {
    if (index > 0) clearDraft(draftKey(roomCode, view.intro.round, index - 1));
  }, [index, roomCode, view.intro.round]);

  useEffect(() => {
    if (left !== 0 || sending) return;
    const tag = `${view.clockKey}:${index}`;
    if (autoSent.current === tag) return;
    autoSent.current = tag;
    if (hasInk(latest.current)) onSubmit(index, toDrawing(latest.current));
    // onSubmit changes every render; the clock reaching zero is the trigger.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [left, sending, index, view.clockKey]);

  if (index >= view.drawCount) {
    return (
      <>
        <h1>{t("ss.draw.allIn")}</h1>
        <p className="ss-lead">{t("ss.waitOthers")}</p>
        <div className="ss-thumbs">
          {view.myDrawings.map((d, i) => (
            <DrawingImage key={i} drawing={d} className="ss-thumb" />
          ))}
        </div>
      </>
    );
  }

  const idea = view.ideas[index];
  return (
    <>
      <div>
        <p className="status num">{t("ss.draw.ofN", { n: index + 1, total: view.drawCount })}</p>
        <h1>{t("ss.draw.title")}</h1>
        {idea && IDEA_KEYS[idea] && (
          <p className="ss-idea">{t("ss.draw.idea", { idea: t(IDEA_KEYS[idea]) })}</p>
        )}
      </div>
      <DrawingPad key={key} initial={loadDraft(key)} onChange={onChange} disabled={sending} />
      {serverError && <p className="hint">{t(serverError)}</p>}
      <div className="dock">
        <button className="primary" disabled={!hasInk(strokes) || sending} onClick={submit}>
          {index + 1 < view.drawCount ? t("ss.draw.submitNext") : t("ss.draw.submitLast")}
        </button>
      </div>
    </>
  );
}
