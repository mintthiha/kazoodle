import { useEffect, useRef, useState, type CSSProperties } from "react";
import { useT, type MessageKey } from "../../../i18n";
import type { CastingPhase, YourProfile } from "../gen/encore_pb";

/** Characters as the server counts them (runes), so an accented letter or an
 * emoji is one, not two. */
function length(text: string): number {
  return [...text.trim()].length;
}

interface TextProps {
  id: string;
  label: string;
  maxLength: number;
  submitLabel: string;
  /** What to start from: the answer the server already holds, when editing. */
  initial?: string;
  /** False while something else on the screen must be chosen first (an
   * accusation's target): nothing is sent, not even when the clock runs out. */
  ready?: boolean;
  /** False to put the send button under the box instead of in the screen's
   * bottom dock, for a form that shares its screen with other controls. */
  docked?: boolean;
  /** False for a form nobody is waiting on, so a phone's keyboard does not
   * jump up over the screen the moment it appears. */
  autoFocus?: boolean;
  /** Seconds left on the phone's clock, or null without one. */
  secondsLeft: number | null;
  /** True from sending until the server confirms or refuses. */
  sending: boolean;
  serverError: MessageKey | null;
  onSubmit: (text: string) => void;
  /** Called as the player types, to clear an old refusal. */
  onEdit: () => void;
}

// A short piece of writing: an answer or a goodbye. When the phone's own
// clock reaches zero, whatever is in the box is sent, cut to fit, so a player
// finishing their sentence is not left with nothing. The server's clock runs
// a couple of seconds longer for exactly this.
export function TextForm({
  id,
  label,
  maxLength,
  submitLabel,
  initial = "",
  ready = true,
  docked = true,
  autoFocus = true,
  secondsLeft,
  sending,
  serverError,
  onSubmit,
  onEdit,
}: TextProps) {
  const { t } = useT();
  const [text, setText] = useState(initial);
  // A ref, not state: it must be readable inside the effect below without
  // being one of the things that re-runs it.
  const sent = useRef(false);
  const n = length(text);
  const tooLong = n > maxLength;
  const canSend = n > 0 && !tooLong && !sending && ready;

  function send() {
    if (!canSend) return;
    sent.current = true;
    onSubmit(text.trim());
  }

  useEffect(() => {
    if (secondsLeft !== 0 || sent.current || sending || !ready) return;
    const cut = [...text.trim()].slice(0, maxLength).join("").trim();
    // Nothing new to send if the box still holds what the server has.
    if (cut && cut !== initial) {
      sent.current = true;
      onSubmit(cut);
    }
  }, [secondsLeft, text, maxLength, sending, ready, onSubmit, initial]);

  return (
    <>
      <form
        id={id}
        className="eh-form"
        onSubmit={(e) => {
          e.preventDefault();
          send();
        }}
      >
        <label className="field">
          <span>{label}</span>
          <textarea
            value={text}
            rows={3}
            onChange={(e) => {
              setText(e.target.value);
              // A refusal hands the control back; let a later zero send again.
              sent.current = false;
              onEdit();
            }}
            onKeyDown={(e) => {
              // Enter sends, as a chat box does. Answers are one line anyway.
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                send();
              }
            }}
            maxLength={maxLength + 20}
            autoComplete="off"
            autoCapitalize="sentences"
            enterKeyHint="send"
            autoFocus={autoFocus}
          />
        </label>
        <p className="eh-counter num" data-over={tooLong} aria-live="polite">
          {n}/{maxLength}
        </p>
      </form>
      {tooLong && <p className="hint">{t("eh.error.tooLong")}</p>}
      {!tooLong && serverError && <p className="hint">{t(serverError)}</p>}
      <div className={docked ? "dock" : "eh-inline-send"}>
        <button type="submit" form={id} className="primary" disabled={!canSend}>
          {submitLabel}
        </button>
      </div>
    </>
  );
}

interface ProfileProps {
  casting: CastingPhase;
  saved: YourProfile | null;
  hue: number;
  sending: boolean;
  serverError: MessageKey | null;
  onSave: (tag: string, lookId: string) => void;
  onEdit: () => void;
}

// Casting: a look from a grid of emoji, and a defining detail from the
// offered list or written by hand. It can be sent again until casting
// closes, so it stays on screen with the saved choice marked.
export function ProfileForm({ casting, saved, hue, sending, serverError, onSave, onEdit }: ProfileProps) {
  const { t } = useT();
  const [lookId, setLookId] = useState(saved?.lookId ?? "");
  const offered = saved && casting.tags.includes(saved.tag) ? saved.tag : "";
  const [picked, setPicked] = useState(offered);
  const [custom, setCustom] = useState(saved && !offered ? saved.tag : "");

  const tag = custom.trim() !== "" ? custom.trim() : picked;
  const tooLong = length(tag) > casting.maxTagLength;
  const ready = lookId !== "" && tag !== "" && !tooLong && !sending;
  const unchanged = saved !== null && saved.lookId === lookId && saved.tag === tag;

  return (
    <>
      <fieldset className="eh-looks">
        <legend>{t("eh.casting.look")}</legend>
        <div className="eh-look-grid">
          {casting.looks.map((l) => (
            <button
              key={l.id}
              type="button"
              className="eh-look-pick"
              aria-pressed={lookId === l.id}
              style={{ "--hue": hue } as CSSProperties}
              onClick={() => {
                setLookId(l.id);
                onEdit();
              }}
            >
              {l.emoji}
            </button>
          ))}
        </div>
      </fieldset>

      <fieldset className="eh-tags">
        <legend>{t("eh.casting.tag")}</legend>
        <div className="eh-tag-list">
          {casting.tags.map((tg) => (
            <button
              key={tg}
              type="button"
              className="eh-tag-pick"
              aria-pressed={custom.trim() === "" && picked === tg}
              onClick={() => {
                setPicked(tg);
                setCustom("");
                onEdit();
              }}
            >
              {tg}
            </button>
          ))}
        </div>
        <label className="field">
          <span>{t("eh.casting.custom")}</span>
          <input
            value={custom}
            onChange={(e) => {
              setCustom(e.target.value);
              onEdit();
            }}
            maxLength={casting.maxTagLength + 10}
            autoComplete="off"
            autoCapitalize="words"
          />
        </label>
      </fieldset>

      {tooLong && <p className="hint">{t("eh.error.tooLong")}</p>}
      {!tooLong && serverError && <p className="hint">{t(serverError)}</p>}
      {saved && <p className="eh-picked">{t("eh.casting.saved")}</p>}
      <div className="dock">
        <button className="primary" disabled={!ready || unchanged} onClick={() => onSave(tag, lookId)}>
          {saved ? t("eh.casting.update") : t("eh.casting.save")}
        </button>
      </div>
    </>
  );
}
