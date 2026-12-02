import { useEffect, useRef, useState } from "react";
import { useT, type MessageKey } from "../../../i18n";
import { countWords } from "../editor";
import type { WarmupPhase } from "../gen/wordworks_pb";

interface Props {
  phase: WarmupPhase;
  icebreakers: string[];
  /** What the server has taken, by icebreaker; null until it has. */
  responses: (string | null)[];
  secondsLeft: number | null;
  paused: boolean;
  serverError: MessageKey | null;
  onSend: (index: number, text: string) => void;
  /** Called on every keystroke, so a refusal can be cleared by editing. */
  onEdit: () => void;
}

// The warm-up: a text box per icebreaker, each with a live word count and its
// own Send. These answers are not judged, so the form only asks for enough
// words; the count uses the same rule the server does (see editor.ts).
//
// When this phone's clock reaches zero, any answer that is long enough but was
// never sent goes in by itself. The server's clock runs a couple of seconds
// longer than the one shown, so it lands in time.
export function WarmupForm({ phase, icebreakers, responses, secondsLeft, paused, serverError, onSend, onEdit }: Props) {
  const { t } = useT();
  const [texts, setTexts] = useState<string[]>(() => icebreakers.map(() => ""));
  // Which answers have been sent and not yet confirmed. A refusal hands them
  // back: see the effect below.
  const [pending, setPending] = useState<number[]>([]);
  const sentOnZero = useRef(false);

  const ok = (text: string) => {
    const n = countWords(text);
    return n >= phase.minWords && n <= phase.maxWords && [...text].length <= phase.maxLength;
  };

  // A refusal means nothing pending was taken. Clearing here, when the error
  // arrives, rather than on every render keeps the button from flickering.
  useEffect(() => {
    if (serverError) setPending([]);
  }, [serverError]);

  useEffect(() => {
    if (secondsLeft !== 0 || paused || sentOnZero.current) return;
    sentOnZero.current = true;
    texts.forEach((text, i) => {
      if (responses[i] === null && ok(text) && !pending.includes(i)) onSend(i, text);
    });
    // Runs once, when the clock reaches zero; the values it reads are the
    // ones on screen at that moment, which is the point.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [secondsLeft, paused]);

  const send = (i: number) => {
    setPending((p) => [...p, i]);
    onSend(i, texts[i]);
  };

  return (
    <div className="ww-warmup">
      {icebreakers.map((prompt, i) => {
        const sent = responses[i];
        const id = `ww-warmup-${i}`;
        if (sent !== null && sent !== undefined) {
          return (
            <section key={i} className="ww-icebreaker" data-sent="true">
              <h2 className="ww-icebreaker-prompt">{prompt}</h2>
              <p className="ww-mine">{sent}</p>
              <p className="status">{t("ww.warmup.sent")}</p>
            </section>
          );
        }
        const text = texts[i] ?? "";
        const n = countWords(text);
        const busy = pending.includes(i);
        return (
          <section key={i} className="ww-icebreaker">
            <label className="ww-icebreaker-prompt" htmlFor={id}>
              {prompt}
            </label>
            <textarea
              id={id}
              value={text}
              maxLength={phase.maxLength}
              rows={2}
              autoComplete="off"
              enterKeyHint="send"
              onChange={(e) => {
                const next = [...texts];
                next[i] = e.target.value;
                setTexts(next);
                onEdit();
              }}
              onKeyDown={(e) => {
                // Enter sends, the way a chat does; a warm-up is one line.
                if (e.key === "Enter" && !e.shiftKey) {
                  e.preventDefault();
                  if (ok(text) && !busy && !paused) send(i);
                }
              }}
            />
            <div className="ww-icebreaker-foot">
              <p className="ww-counter num" data-ok={n >= phase.minWords} aria-live="polite">
                {t("ww.warmup.count", { n, min: phase.minWords })}
              </p>
              <button className="primary ww-send" disabled={!ok(text) || busy || paused} onClick={() => send(i)}>
                {t("ww.warmup.send")}
              </button>
            </div>
          </section>
        );
      })}
      {serverError && <p className="hint">{t(serverError)}</p>}
      <p className="status">{t("ww.warmup.autoHelp")}</p>
    </div>
  );
}
