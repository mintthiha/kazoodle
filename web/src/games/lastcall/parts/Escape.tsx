import { useState } from "react";
import { useT } from "../../../i18n";
import type { EscapeQuestion, EscapeResults } from "../gen/lastcall_pb";
import { BODY_OPTIONS } from "../rules";
import { useAutoSend } from "../useAutoSend";
import type { People } from "./people";

interface PickerProps {
  question: EscapeQuestion;
  /** The one with a body judges fewer options. */
  alive: boolean;
  left: number | null;
  blocked: boolean;
  onSend: (selected: number[]) => void;
}

/** A turn of the Escape: tap what belongs, leave what does not, lock it in.
 * Tapping nothing is an answer too, so the button says what it will send. */
export function Picker({ question, alive, left, blocked, onSend }: PickerProps) {
  const { t } = useT();
  const [picked, setPicked] = useState<number[]>([]);
  const [touched, setTouched] = useState(false);
  const options = question.options.slice(0, alive ? BODY_OPTIONS : undefined);
  const send = () => onSend([...picked].sort());
  useAutoSend(left, touched && !blocked, send);

  const toggle = (i: number) => {
    setTouched(true);
    setPicked((cur) => (cur.includes(i) ? cur.filter((x) => x !== i) : [...cur, i]));
  };
  return (
    <>
      <div className="lc-options" role="group" aria-label={question.category}>
        {options.map((o, i) => (
          <button key={i} className="lc-option" aria-pressed={picked.includes(i)} onClick={() => toggle(i)}>
            {o}
          </button>
        ))}
      </div>
      <p className="status">{t("lc.escape.pick")}</p>
      <div className="dock">
        <button className="primary" disabled={blocked} onClick={send}>
          {picked.length > 0 ? t("lc.escape.send") : t("lc.escape.sendNone")}
        </button>
      </div>
    </>
  );
}

/** The turn's options with the answer on each. count limits it to the ones a
 * player actually judged. */
export function OptionKey({ results, count }: { results: EscapeResults; count?: number }) {
  const { t } = useT();
  return (
    <ul className="lc-options" role="list">
      {results.options.slice(0, count).map((o, i) => (
        <li key={i} className="lc-option" data-belongs={o.belongs}>
          <span>{o.text}</span>
          <small>{o.belongs ? t("lc.escape.belongs") : t("lc.escape.notBelongs")}</small>
        </li>
      ))}
    </ul>
  );
}

/** What happened on the track this turn, from the reader's side of it. */
export function TurnNews({ results, people }: { results: EscapeResults; people: People }) {
  const { t } = useT();
  const { thiefId, victimId, caughtIds } = results;
  const me = people.selfId;
  const thief = people.nameFor(thiefId);
  const victim = people.nameFor(victimId);
  const others = caughtIds.filter((id) => id !== me).map(people.nameFor);
  return (
    <div className="lc-news">
      {thiefId && (
        <p data-kind="steal">
          {thiefId === me
            ? t("lc.escape.youStole", { victim })
            : victimId === me
              ? t("lc.escape.youLost", { thief })
              : t("lc.escape.stole", { thief, victim })}
        </p>
      )}
      {caughtIds.includes(me) && <p data-kind="dark">{t("lc.escape.darkTookYou")}</p>}
      {others.length > 0 && <p data-kind="dark">{t("lc.escape.darkTook", { names: people.list(others) })}</p>}
    </div>
  );
}

/** Whether the dark is coming, and how fast. */
export function DarkNote({ step }: { step: number }) {
  const { t } = useT();
  return <p className="status">{step > 0 ? t("lc.escape.darkMoves", { n: step }) : t("lc.escape.darkAsleep")}</p>;
}
