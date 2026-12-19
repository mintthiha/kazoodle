import { useState, type FormEvent } from "react";
import { useT } from "../../../i18n";
import { useAutoSend } from "../useAutoSend";
import type { ActProps } from "./act";

/** The Worst Answer: one line, handed in without a name. */
export function Quip({ step, view, left, sending, errorKey, onMove }: ActProps) {
  const { t } = useT();
  const [text, setText] = useState("");
  const ready = text.trim() !== "" && !sending;
  const send = () => onMove({ case: "text", value: text.trim() });
  useAutoSend(left, ready, send);

  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (ready && !view.paused) send();
  };
  return (
    <form className="lc-form" onSubmit={onSubmit}>
      <p className="lc-small-head">{t("lc.quip.title")}</p>
      <h1>{step.prompt}</h1>
      <label className="field">
        <span>{t("lc.quip.input")}</span>
        <input value={text} maxLength={step.maxLength} autoComplete="off" enterKeyHint="send" onChange={(e) => setText(e.target.value)} />
      </label>
      {errorKey && <p className="hint">{t(errorKey)}</p>}
      <button className="primary" disabled={!ready || view.paused}>
        {t("lc.quip.send")}
      </button>
    </form>
  );
}
