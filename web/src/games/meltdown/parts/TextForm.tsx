import { useEffect, useRef, useState } from "react";
import { useT, type MessageKey } from "../../../i18n";

interface Props {
  id: string;
  label: string;
  placeholder?: string;
  maxLength: number;
  submitLabel: string;
  /** Seconds left on the phone's clock, or null without one. */
  secondsLeft: number | null;
  /** True from sending until the server confirms or refuses. */
  sending: boolean;
  serverError: MessageKey | null;
  onSubmit: (text: string) => void;
  /** Called as the player edits: to clear an old refusal, and for a preview. */
  onEdit: (text: string) => void;
}

/** Characters as the server counts them (runes), so an accented letter or an
 * emoji is one, not two. */
function length(text: string): number {
  return [...text.trim()].length;
}

// One line of typing: an answer or a twist. It stays mounted while the text
// is in flight, so a refusal comes back to the words the player typed rather
// than to an empty box.
//
// When the phone's own clock reaches zero, whatever is in the box is sent, so
// a player still finishing their sentence is not left with nothing. The
// server's clock runs a couple of seconds longer for exactly this.
export function TextForm({ id, label, placeholder, maxLength, submitLabel, secondsLeft, sending, serverError, onSubmit, onEdit }: Props) {
  const { t } = useT();
  const [text, setText] = useState("");
  const sent = useRef(false);
  const n = length(text);
  const tooLong = n > maxLength;
  const canSend = n > 0 && !tooLong && !sending;

  function send() {
    if (!canSend) return;
    sent.current = true;
    onSubmit(text.trim());
  }

  // Sending on zero. An effect, because it reacts to the clock rather than to
  // anything the player did. It cuts a too-long text down to fit: better the
  // first 90 characters than nothing at all.
  useEffect(() => {
    if (secondsLeft !== 0 || sent.current || sending) return;
    const cut = [...text.trim()].slice(0, maxLength).join("").trim();
    if (cut) {
      sent.current = true;
      onSubmit(cut);
    }
  }, [secondsLeft, text, maxLength, sending, onSubmit]);

  return (
    <>
      <form
        id={id}
        className="md-form"
        onSubmit={(e) => {
          e.preventDefault();
          send();
        }}
      >
        <label className="field">
          <span>{label}</span>
          <textarea
            value={text}
            placeholder={placeholder}
            rows={3}
            onChange={(e) => {
              setText(e.target.value);
              // A refusal hands the control back; let a later zero send again.
              sent.current = false;
              onEdit(e.target.value);
            }}
            onKeyDown={(e) => {
              // Enter sends, as a chat box does. A post is one line anyway.
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                send();
              }
            }}
            maxLength={maxLength + 20}
            autoComplete="off"
            autoCapitalize="sentences"
            enterKeyHint="send"
            autoFocus
          />
        </label>
        <p className="md-counter num" data-over={tooLong} aria-live="polite">
          {n}/{maxLength}
        </p>
      </form>
      {tooLong && <p className="hint">{t("md.error.tooLongN", { n: maxLength })}</p>}
      {!tooLong && serverError && <p className="hint">{t(serverError)}</p>}
      <div className="dock">
        <button type="submit" form={id} className="primary" disabled={!canSend}>
          {submitLabel}
        </button>
      </div>
    </>
  );
}
