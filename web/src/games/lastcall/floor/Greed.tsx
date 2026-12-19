import { useState } from "react";
import { useT } from "../../../i18n";
import { useAutoSend } from "../useAutoSend";
import type { ActProps } from "./act";

/** The Greed Test: one slider, in even steps, with a button either side for a
 * thumb that overshoots. */
export function Greed({ step, view, people, left, sending, onMove }: ActProps) {
  const { t } = useT();
  const { least, most, increment } = step;
  const [amount, setAmount] = useState(least + Math.round((most - least) / increment / 2) * increment);
  const [touched, setTouched] = useState(false);
  const set = (n: number) => {
    setTouched(true);
    setAmount(Math.min(most, Math.max(least, n)));
  };
  const send = () => onMove({ case: "take", value: amount });
  useAutoSend(left, touched && !sending, send);

  return (
    <>
      <h1>{t("lc.greed.title")}</h1>
      <p className="lc-lead">{t("lc.greed.lead")}</p>
      <p className="lc-amount num" aria-hidden="true">
        {people.money(amount)}
      </p>
      <input
        type="range"
        className="lc-slider"
        min={least}
        max={most}
        step={increment}
        value={amount}
        aria-label={t("lc.greed.slider")}
        aria-valuetext={people.money(amount)}
        onChange={(e) => set(Number(e.target.value))}
      />
      <div className="lc-pad-tools">
        <button className="secondary" disabled={amount <= least} onClick={() => set(amount - increment)}>
          {t("lc.greed.less")}
        </button>
        <button className="secondary" disabled={amount >= most} onClick={() => set(amount + increment)}>
          {t("lc.greed.more")}
        </button>
      </div>
      <div className="dock">
        <button className="primary" disabled={sending || view.paused} onClick={send}>
          {t("lc.greed.send", { money: people.money(amount) })}
        </button>
      </div>
    </>
  );
}
