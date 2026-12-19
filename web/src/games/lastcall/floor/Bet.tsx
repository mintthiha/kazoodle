import { useT } from "../../../i18n";
import { Face } from "../parts/small";
import { lifeOf } from "../view";
import type { ActProps } from "./act";

/** What a right bet pays (rewardBet in rules.go). */
const BET_PAYS = 250;

/** For the safe and the dead, while others fight for their lives: a bet on who
 * will lose theirs. */
export function Bet({ step, view, people, sending, onMove }: ActProps) {
  const { t } = useT();
  if (view.myBet !== null) {
    return <p className="lc-mine">{t("lc.bet.done", { name: view.myBet ? people.nameFor(view.myBet) : t("lc.bet.nobody") })}</p>;
  }
  const blocked = sending || view.paused;
  return (
    <section>
      <h2>{t("lc.bet.title")}</h2>
      <p className="status">{t("lc.bet.lead", { money: people.money(BET_PAYS) })}</p>
      <div className="lc-bets">
        {step.atRiskIds.map((id) => (
          <button key={id} className="lc-bet" disabled={blocked} onClick={() => onMove({ case: "bet", value: id })}>
            <Face id={id} life={lifeOf(view, id)} people={people} />
            {people.nameFor(id)}
          </button>
        ))}
        <button className="lc-bet" disabled={blocked} onClick={() => onMove({ case: "bet", value: "" })}>
          {t("lc.bet.nobody")}
        </button>
      </div>
    </section>
  );
}
