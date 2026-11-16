import { useEffect, useRef, useState } from "react";
import { useCountdown } from "../../../clock/useCountdown";
import { useT, type MessageKey } from "../../../i18n";
import type { View } from "../view";

interface Props {
  view: View;
  sending: boolean;
  serverError: MessageKey | null;
  onAdd: (index: number, text: string) => void;
  onDone: () => void;
  onEdit: () => void;
}

// The slogan phase on a phone: type one, add it, type the next. Once the
// round's minimum is in, "I'm done" appears; at the maximum the server counts
// the player done by itself. A slogan typed but not added when the clock runs
// out is added anyway.
export function SloganStep({ view, sending, serverError, onAdd, onDone, onEdit }: Props) {
  const { t } = useT();
  const [text, setText] = useState("");
  const count = view.mySlogans.length;
  const length = [...text.trim()].length;
  const tooLong = length > view.maxLength;
  const canAdd = length > 0 && !tooLong && !sending && count < view.sloganMax;
  const left = useCountdown(view.seconds, view.clockKey);
  const latest = useRef("");
  latest.current = text;

  // The server accepting a slogan is what clears the box, so a refusal leaves
  // the words where they were.
  useEffect(() => {
    setText("");
  }, [count]);

  const autoSent = useRef("");
  useEffect(() => {
    if (left !== 0 || sending || view.slogansDone) return;
    if (autoSent.current === view.clockKey) return;
    autoSent.current = view.clockKey;
    const last = latest.current.trim();
    if (last && [...last].length <= view.maxLength && count < view.sloganMax) onAdd(count, last);
    // Fires once, when this phone's clock reaches zero.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [left, sending]);

  if (view.slogansDone) {
    return (
      <>
        <h1>{t("ss.slogans.allIn")}</h1>
        <p className="ss-lead">{t("ss.waitOthers")}</p>
        <SloganList texts={view.mySlogans} />
      </>
    );
  }

  return (
    <>
      <div>
        <h1>{t("ss.slogans.title")}</h1>
        <p className="status">{t("ss.slogans.help")}</p>
      </div>
      <p className="status num" aria-live="polite">
        {count < view.sloganMin
          ? t("ss.slogans.needMore", { n: count, min: view.sloganMin })
          : t("ss.slogans.count", { n: count, max: view.sloganMax })}
      </p>
      <form
        id="ss-slogan"
        onSubmit={(e) => {
          e.preventDefault();
          if (canAdd) onAdd(count, text.trim());
        }}
      >
        <label className="field">
          <span>{t("ss.slogans.label", { n: count + 1 })}</span>
          <input
            value={text}
            onChange={(e) => {
              setText(e.target.value);
              onEdit();
            }}
            maxLength={view.maxLength + 10}
            autoComplete="off"
            autoCapitalize="sentences"
            enterKeyHint="send"
            autoFocus
            disabled={count >= view.sloganMax}
          />
        </label>
        <p className="ss-counter num" data-over={tooLong}>
          {length}/{view.maxLength}
        </p>
      </form>
      {tooLong && <p className="hint">{t("ss.slogans.tooLong", { n: view.maxLength })}</p>}
      {!tooLong && serverError && <p className="hint">{t(serverError)}</p>}
      <SloganList texts={view.mySlogans} />
      <div className="dock">
        <button type="submit" form="ss-slogan" className="primary" disabled={!canAdd}>
          {t("ss.slogans.add")}
        </button>
        {count >= view.sloganMin && (
          <button className="secondary" disabled={sending} onClick={onDone}>
            {t("ss.slogans.done")}
          </button>
        )}
      </div>
    </>
  );
}

function SloganList({ texts }: { texts: string[] }) {
  if (texts.length === 0) return null;
  return (
    <ol className="ss-slogan-list">
      {texts.map((s, i) => (
        <li key={i}>{s}</li>
      ))}
    </ol>
  );
}
