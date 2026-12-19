import { useT } from "../../../i18n";
import { Challenge } from "../gen/lastcall_pb";
import { Sketch } from "../parts/Sketch";
import type { ActProps } from "./act";

/** The vote for the worst drawing or answer. Nobody's name is on anything, and
 * your own has no button. */
export function Vote({ step, view, sending, errorKey, onMove }: ActProps) {
  const { t } = useT();
  const sketch = step.challenge === Challenge.SKETCH;
  const voted = view.myMove?.move.case === "vote" ? view.myMove.move.value : null;
  return (
    <>
      <p className="lc-small-head">{step.prompt}</p>
      <h1>{voted ? t("lc.vote.done") : sketch ? t("lc.vote.sketch") : t("lc.vote.quip")}</h1>
      {!voted && <p className="lc-lead">{t("lc.vote.lead")}</p>}
      {errorKey && <p className="hint">{t(errorKey)}</p>}
      <ul className="lc-ballot" role="list" data-kind={sketch ? "sketch" : "quip"}>
        {step.entries.map((e) => (
          <li key={e.id} className="lc-entry" data-picked={e.id === voted}>
            {sketch ? <Sketch drawing={e.drawing} label={t("lc.sketch.of", { id: e.id })} /> : <p className="lc-slip">{e.text}</p>}
            {e.id === view.myEntry ? (
              <p className="status">{t("lc.vote.yours")}</p>
            ) : e.id === voted ? (
              <p className="lc-picked">{t("lc.vote.picked")}</p>
            ) : (
              !voted && (
                <button className="secondary" disabled={sending || view.paused} onClick={() => onMove({ case: "vote", value: e.id })}>
                  {t("lc.vote.for", { id: e.id })}
                </button>
              )
            )}
          </li>
        ))}
      </ul>
    </>
  );
}
