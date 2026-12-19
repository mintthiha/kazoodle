import { useT } from "../../../i18n";
import type { ActProps } from "./act";

/** Trust or Betray. The two choices are drawn exactly alike: neither is the
 * button the screen wants pressed. */
export function Betray({ step, view, people, sending, onMove }: ActProps) {
  const { t } = useT();
  const blocked = sending || view.paused;
  return (
    <>
      <h1>{t("lc.betray.title", { money: people.money(step.pot) })}</h1>
      <p className="lc-lead">{t("lc.how.betray")}</p>
      <div className="lc-two">
        <button className="lc-big" disabled={blocked} onClick={() => onMove({ case: "betray", value: true })}>
          {t("lc.betray.take")}
        </button>
        <button className="lc-big" disabled={blocked} onClick={() => onMove({ case: "betray", value: false })}>
          {t("lc.betray.refuse")}
        </button>
      </div>
    </>
  );
}
