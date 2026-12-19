import { useT } from "../../../i18n";
import { Step } from "../gen/lastcall_pb";
import { Glass } from "../parts/Glass";
import type { ActProps } from "./act";

/** What poisoning a glass pays, per victim (rewardPoisoner in rules.go). */
const PER_VICTIM = 500;

/** The Poisoned Glass, from either side of it: choosing which to poison, or
 * choosing which to drink. One tap, no second thoughts. */
export function Drinks({ step, view, people, sending, onMove }: ActProps) {
  const { t } = useT();
  const poisoning = step.step === Step.POISON;
  return (
    <>
      <h1>{poisoning ? t("lc.poison.title") : t("lc.drink.title")}</h1>
      <p className="lc-lead">{poisoning ? t("lc.poison.lead", { money: people.money(PER_VICTIM) }) : t("lc.drink.lead")}</p>
      <div className="lc-glasses">
        {Array.from({ length: step.glasses }, (_, i) => (
          <button
            key={i}
            className="lc-glass"
            disabled={sending || view.paused}
            aria-label={t("lc.glass", { n: i + 1 })}
            onClick={() => onMove(poisoning ? { case: "poison", value: i } : { case: "drink", value: i })}
          >
            <Glass />
            <span className="num" aria-hidden="true">
              {i + 1}
            </span>
          </button>
        ))}
      </div>
    </>
  );
}
