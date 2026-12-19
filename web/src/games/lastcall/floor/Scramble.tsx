import { useState } from "react";
import { useT } from "../../../i18n";
import { useAutoSend } from "../useAutoSend";
import type { ActProps } from "./act";

/** The Word Scramble. The word is built by tapping letters, each usable once,
 * so it can never use a letter that is not there and no keyboard covers the
 * letters. */
export function Scramble({ step, view, left, sending, errorKey, onMove }: ActProps) {
  const { t } = useT();
  // Places in step.letters, not letters: two Es are two different tiles.
  const [used, setUsed] = useState<number[]>([]);
  const word = used.map((i) => step.letters[i]).join("");
  const send = () => onMove({ case: "word", value: word });
  useAutoSend(left, word !== "" && !sending, send);

  return (
    <>
      <h1>{t("lc.word.title")}</h1>
      <p className="lc-lead">{t("lc.word.lead")}</p>
      <p className="lc-word" aria-label={t("lc.word.input")} aria-live="polite" data-empty={word === ""}>
        {word}
      </p>
      <div className="lc-letters">
        {step.letters.map((l, i) => (
          <button key={i} className="lc-letter" disabled={used.includes(i) || view.paused} onClick={() => setUsed([...used, i])}>
            {l}
          </button>
        ))}
      </div>
      <button className="secondary" disabled={used.length === 0} onClick={() => setUsed(used.slice(0, -1))}>
        {t("lc.word.delete")}
      </button>
      {errorKey && <p className="hint">{t(errorKey)}</p>}
      <div className="dock">
        <button className="primary" disabled={sending || view.paused || word === ""} onClick={send}>
          {word ? t("lc.word.send", { word }) : t("lc.word.sendEmpty")}
        </button>
      </div>
    </>
  );
}
