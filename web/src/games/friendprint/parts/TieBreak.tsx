import { useEffect, useRef, useState, type CSSProperties } from "react";
import { useT, type MessageKey } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import type { Defence } from "../gen/friendprint_pb";
import type { People } from "./people";

interface FormProps {
  maxLength: number;
  /** Seconds left on the phone's clock, or null without one. */
  secondsLeft: number | null;
  /** True from sending until the server confirms or refuses. */
  sending: boolean;
  serverError: MessageKey | null;
  onSubmit: (word: string) => void;
  /** Called as the player types, to clear an old refusal. */
  onEdit: () => void;
}

/** Characters as the server counts them (runes), so an accented letter is
 * one, not two. */
const length = (text: string) => [...text].length;

// A tied player's one word. It keeps to the server's rules before sending
// (one word, not too long), and when the phone's own clock reaches zero it
// sends whatever valid word is in the box, so a player a keystroke from done
// is not left with nothing. The server's clock runs a couple of seconds
// longer for exactly this.
export function DefenceForm({ maxLength, secondsLeft, sending, serverError, onSubmit, onEdit }: FormProps) {
  const { t } = useT();
  const [text, setText] = useState("");
  // A ref, not state: it must be readable inside the effect below without
  // being one of the things that re-runs it.
  const sent = useRef(false);

  const word = text.trim();
  const oneWord = !/\s/.test(word);
  const tooLong = length(word) > maxLength;
  const valid = word !== "" && oneWord && !tooLong;

  function send() {
    if (!valid || sending) return;
    sent.current = true;
    onSubmit(word);
  }

  useEffect(() => {
    if (secondsLeft !== 0 || sent.current || sending || !valid) return;
    sent.current = true;
    onSubmit(word);
  }, [secondsLeft, sending, valid, word, onSubmit]);

  let problem: MessageKey | null = null;
  if (!oneWord) problem = "fp.error.oneWord";
  else if (tooLong) problem = "fp.error.wordTooLong";
  else if (serverError) problem = serverError;

  return (
    <>
      <form
        id="fp-defence"
        className="fp-form"
        onSubmit={(e) => {
          e.preventDefault();
          send();
        }}
      >
        <label className="field">
          <span>{t("fp.tie.label")}</span>
          <input
            value={text}
            onChange={(e) => {
              setText(e.target.value);
              // A refusal hands the control back; let a later zero send again.
              sent.current = false;
              onEdit();
            }}
            maxLength={maxLength + 10}
            autoComplete="off"
            autoCapitalize="none"
            enterKeyHint="send"
            autoFocus
          />
        </label>
      </form>
      {problem && <p className="hint">{t(problem)}</p>}
      <div className="dock">
        <button type="submit" form="fp-defence" className="primary" disabled={!valid || sending}>
          {t("fp.tie.send")}
        </button>
      </div>
    </>
  );
}

interface DefencesProps {
  defences: Defence[];
  people: People;
  /** The candidate this phone voted for, if it has. */
  picked?: string | null;
  /** Set when this phone can still vote: each defence becomes a button. */
  onVote?: (playerId: string) => void;
  disabled?: boolean;
}

/** The tied players and the word each put up. With onVote, the ballot for
 * the tie-break: a button per candidate, except yourself. */
export function Defences({ defences, people, picked, onVote, disabled }: DefencesProps) {
  const { t } = useT();
  return (
    <ul className="fp-defences" role="list">
      {defences.map((d, i) => {
        const name = people.nameFor(d.playerId);
        const body = (
          <>
            <Avatar name={name} hue={people.hueFor(d.playerId)} />
            <span className="fp-defence-name">{name}</span>
            {d.word ? (
              <q className="fp-defence-word">{d.word}</q>
            ) : (
              <span className="fp-defence-none">{t("fp.tie.noWord")}</span>
            )}
          </>
        );
        const votable = onVote && d.playerId !== people.selfId;
        return (
          <li
            key={d.playerId}
            className="fp-defence"
            data-picked={picked === d.playerId}
            style={{ "--i": i, "--hue": people.hueFor(d.playerId) } as CSSProperties}
          >
            {votable ? (
              <button
                className="fp-defence-body"
                disabled={disabled}
                aria-label={t("fp.tie.voteFor", { name })}
                onClick={() => onVote(d.playerId)}
              >
                {body}
              </button>
            ) : (
              <div className="fp-defence-body">{body}</div>
            )}
            {picked === d.playerId && <p className="fp-picked">{t("fp.tie.picked")}</p>}
          </li>
        );
      })}
    </ul>
  );
}
