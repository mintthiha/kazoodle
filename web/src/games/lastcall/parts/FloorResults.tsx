import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import { Challenge, type FloorReveal, type FloorReveal_Result } from "../gen/lastcall_pb";
import { Glass } from "./Glass";
import { Face } from "./small";
import { Sketch } from "./Sketch";
import { Vault } from "./Vault";
import type { People } from "./people";

type T = ReturnType<typeof useT>["t"];

/** What one player did, in a few words. */
function did(r: FloorReveal_Result, reveal: FloorReveal, people: People, t: T): string {
  switch (reveal.challenge) {
    case Challenge.POISON:
      return r.missed ? t("lc.fr.handed", { n: r.glass + 1 }) : t("lc.fr.drank", { n: r.glass + 1 });
    case Challenge.MEMORY:
      return r.missed ? t("lc.fr.missed") : t("lc.fr.tiles", { n: r.score, total: reveal.lit.length });
    case Challenge.SCRAMBLE:
      if (!r.word) return t("lc.fr.noWord");
      return r.wordValid ? t("lc.fr.word", { word: r.word, n: r.score }) : t("lc.fr.notAWord", { word: r.word });
    case Challenge.SUMS:
      return t("lc.fr.sums", { n: r.score });
    case Challenge.GREED:
      return t("lc.fr.took", { money: people.money(r.score) });
    case Challenge.BETRAY:
      return r.took ? t("lc.fr.tookPot") : t("lc.fr.refused");
    default:
      return r.missed ? t("lc.fr.noEntry") : t("lc.fr.votes", { n: r.score });
  }
}

/** Everyone who was at risk: what they did, and whether they are still with
 * us. The same cards on a phone and the main screen, which turns them over one
 * at a time. */
export function FloorResults({ reveal, people }: { reveal: FloorReveal; people: People }) {
  const { t } = useT();
  const sketch = reveal.challenge === Challenge.SKETCH;
  return (
    <ul className="lc-results" role="list" data-kind={sketch ? "sketch" : "row"}>
      {reveal.results.map((r, i) => (
        <li
          key={r.playerId}
          className="lc-result"
          data-died={r.died}
          data-self={r.playerId === people.selfId}
          style={{ "--i": i } as CSSProperties}
        >
          {sketch && r.entry?.drawing && <Sketch drawing={r.entry.drawing} label={t("lc.sketch.of", { id: r.entry.id })} />}
          {r.entry?.text && <p className="lc-slip">{r.entry.text}</p>}
          <div className="lc-result-row">
            <Face id={r.playerId} life={r.died ? "ghost" : "alive"} people={people} />
            <span className="lc-result-name">
              {people.nameFor(r.playerId)}
              <small>{did(r, reveal, people, t)}</small>
            </span>
            {r.money > 0 && <span className="lc-money num">+{people.money(r.money)}</span>}
            <span className="lc-verdict">{r.died ? t("lc.fr.died") : t("lc.fr.lived")}</span>
          </div>
        </li>
      ))}
    </ul>
  );
}

/** What else there is to know once it is over: who poisoned what, the pattern,
 * the longest word, whose bets came in. */
export function FloorAside({ reveal, people }: { reveal: FloorReveal; people: People }) {
  const { t } = useT();
  const won = reveal.bets.filter((b) => b.won);
  return (
    <>
      {reveal.challenge === Challenge.POISON && (
        <ul className="lc-poisonings" role="list">
          {reveal.poisonings.map((p, i) => (
            <li key={i}>
              <Glass poisoned />
              <span>
                {p.playerId
                  ? t("lc.fr.poisoned", { name: people.nameFor(p.playerId), n: p.glass + 1 })
                  : t("lc.fr.housePoison", { n: p.glass + 1 })}
              </span>
              {p.money > 0 && <span className="lc-money num">+{people.money(p.money)}</span>}
            </li>
          ))}
        </ul>
      )}
      {reveal.challenge === Challenge.MEMORY && (
        <figure className="lc-pattern">
          <Vault grid={reveal.grid} lit={reveal.lit} />
          <figcaption>{t("lc.fr.pattern")}</figcaption>
        </figure>
      )}
      {reveal.bestWord && <p className="status">{t("lc.fr.best", { word: reveal.bestWord })}</p>}
      {reveal.houseChose && <p className="status">{t("lc.fr.house")}</p>}
      {won.length > 0 && (
        <p className="status">
          {t("lc.fr.bets")}: {people.list(won.map((b) => people.nameFor(b.playerId)))}
        </p>
      )}
    </>
  );
}
