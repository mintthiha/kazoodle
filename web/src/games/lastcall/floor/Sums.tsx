import { useEffect, useState } from "react";
import { useT } from "../../../i18n";
import type { YourSum } from "../gen/lastcall_pb";
import type { ActProps } from "./act";

/** Quick Sums: one at a time, four answers each. The server holds the sums
 * back and hands over the next one only when the last is answered. */
export function Sums({ view, sending, onMove }: ActProps) {
  const { t } = useT();
  const sum = view.mySum;
  if (!sum) return <p className="status">{t("lc.loading")}</p>;
  return (
    <>
      <p className="lc-lead num">{t("lc.sums.correct", { n: sum.correct })}</p>
      {sum.finished ? (
        <h1>{t("lc.sums.finished")}</h1>
      ) : (
        // Keyed by its number, so each sum starts its own lock-out.
        <SumCard
          key={sum.index}
          sum={sum}
          blocked={sending || view.paused}
          onAnswer={(answer) => onMove({ case: "sum", value: { index: sum.index, answer } })}
        />
      )}
    </>
  );
}

function SumCard({ sum, blocked, onAnswer }: { sum: YourSum; blocked: boolean; onAnswer: (n: number) => void }) {
  const { t } = useT();
  // The last answer was wrong. The server refuses anything until the lock is
  // up; this only shows it.
  const [locked, setLocked] = useState(sum.lockedMs > 0);
  useEffect(() => {
    if (sum.lockedMs <= 0) return;
    const id = setTimeout(() => setLocked(false), sum.lockedMs);
    return () => clearTimeout(id);
  }, [sum.lockedMs]);

  return (
    <div className="lc-sum" data-locked={locked}>
      <h1 className="lc-sum-text num">{sum.text}</h1>
      <div className="lc-sum-choices">
        {sum.choices.map((n) => (
          <button key={n} className="lc-choice num" disabled={blocked || locked} onClick={() => onAnswer(n)}>
            {n}
          </button>
        ))}
      </div>
      <p className="hint" role="status">
        {locked && t("lc.sums.locked")}
      </p>
    </div>
  );
}
