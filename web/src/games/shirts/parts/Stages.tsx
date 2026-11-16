import { useT } from "../../../i18n";
import type { BattlePhase, BattleResult, FinalResult, RoundWinner, Shirt } from "../gen/shirts_pb";
import type { View } from "../view";
import type { People } from "./people";
import { ShirtView } from "./ShirtView";
import { CreditLine } from "./small";

// The showdown's screens, shared by the phone and the TV. A phone passes
// onVote while it may vote; the TV never does. Layout differences (side by
// side on a TV, stacked on a phone) are the stylesheet's business.

interface BattleProps {
  view: View;
  battle: BattlePhase;
  /** Set while this phone may vote. */
  onVote?: (shirtId: string) => void;
  sending?: boolean;
}

/** Two shirts head to head. */
export function BattleStage({ view, battle, onVote, sending }: BattleProps) {
  const { t } = useT();
  const sides = [
    { id: battle.championId, role: "champion" as const },
    { id: battle.challengerId, role: "challenger" as const },
  ];
  return (
    <>
      <div className="ss-battle-head">
        <p className="status num">
          {battle.final ? t("ss.battle.final") : t("ss.battle.ofN", { n: battle.battle, total: battle.battles })}
        </p>
        <h1>{battle.rematch ? t("ss.battle.rematch") : t("ss.battle.title")}</h1>
      </div>
      <div className="ss-versus">
        {sides.map(({ id, role }) => {
          const shirt = view.shirts[id];
          const picked = view.myVote === id;
          return (
            <section key={id} className="ss-side" data-role={role} data-picked={picked}>
              <p className="ss-side-tag">
                {role === "champion"
                  ? battle.streak > 0
                    ? t("ss.battle.onStreak", { n: battle.streak })
                    : t("ss.battle.onStage")
                  : t("ss.battle.challenger")}
              </p>
              {shirt && <ShirtView shirt={shirt} />}
              {onVote && (
                <button className="primary ss-vote" disabled={sending} onClick={() => onVote(id)}>
                  {t("ss.battle.vote")}
                </button>
              )}
              {picked && <p className="ss-picked">{t("ss.battle.yourVote")}</p>}
            </section>
          );
        })}
      </div>
      <p className="status num ss-centre" aria-live="polite">
        {t("ss.votedCount", { n: view.voted, total: view.voters })}
      </p>
    </>
  );
}

/** How a battle went: votes on each side, who stays on stage, and who made the
 * shirt that is out. */
export function ResultStage({ view, result, people }: { view: View; result: BattleResult; people: People }) {
  const { t } = useT();
  const sides = [
    { id: result.championId, votes: result.championVotes },
    { id: result.challengerId, votes: result.challengerVotes },
  ];
  let headline: string;
  if (result.tied) headline = t("ss.result.tied");
  else if (result.keptOnTie) headline = t("ss.result.kept");
  else if (result.winnerId === result.championId) headline = t("ss.result.defends", { n: result.streak });
  else headline = t("ss.result.upset");

  return (
    <>
      <h1 className="ss-centre">{headline}</h1>
      <div className="ss-versus">
        {sides.map(({ id, votes }) => {
          const shirt = view.shirts[id];
          const state = result.tied ? "tied" : result.winnerId === id ? "won" : "lost";
          return (
            <section key={id} className="ss-side" data-result={state}>
              {shirt && <ShirtView shirt={shirt} />}
              <p className="ss-votes num">{t("ss.result.votes", { n: votes })}</p>
              {state === "lost" && <CreditLine credits={result.loser} people={people} />}
            </section>
          );
        })}
      </div>
    </>
  );
}

/** A showdown's last shirt standing, with who made it. */
export function WinnerStage({ view, winner, people }: { view: View; winner: RoundWinner; people: People }) {
  const { t } = useT();
  const shirt = winner.shirtId ? view.shirts[winner.shirtId] : undefined;
  return (
    <section className="ss-winner">
      <p className="status">{winner.final ? t("ss.winner.finalKicker") : t("ss.winner.kicker", { n: winner.round })}</p>
      <h1>{winner.final ? t("ss.winner.champion") : t("ss.winner.title")}</h1>
      {shirt ? (
        <>
          <ShirtView shirt={shirt} className="ss-shirt-hero" />
          {winner.wins > 0 && <p className="ss-lead num">{t("ss.winner.wins", { n: winner.wins })}</p>}
          <CreditLine credits={winner.credits} people={people} />
        </>
      ) : (
        <p className="ss-lead">{t("ss.winner.none")}</p>
      )}
    </section>
  );
}

/** The end: the champion, the best streak, and every shirt with its makers. */
export function FinalStage({ view, final, people }: { view: View; final: FinalResult; people: People }) {
  const { t } = useT();
  const champion = final.championId ? view.shirts[final.championId] : undefined;
  const others: Shirt[] = final.shirts.filter((s) => s.id !== final.championId);
  return (
    <section className="ss-final">
      <h1>{t("ss.final.title")}</h1>
      {final.endedEarly && <p className="notice-line">{t("ss.final.endedEarly")}</p>}
      {champion ? (
        <div className="ss-champion">
          <ShirtView shirt={champion} className="ss-shirt-hero" />
          <CreditLine credits={view.credits[champion.id]} people={people} />
        </div>
      ) : (
        <p className="ss-lead">{t("ss.final.noChampion")}</p>
      )}
      {final.bestStreak > 1 && view.shirts[final.bestStreakId] && (
        <p className="ss-lead">
          {t("ss.final.bestStreak", {
            n: final.bestStreak,
            slogan: view.shirts[final.bestStreakId].slogan || "—",
          })}
        </p>
      )}
      {others.length > 0 && (
        <>
          <h2>{t("ss.final.allShirts")}</h2>
          <ul className="ss-grid" role="list">
            {others.map((s) => (
              <li key={s.id}>
                <ShirtView shirt={s} />
                <CreditLine credits={view.credits[s.id]} people={people} />
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  );
}

/** The showdown's shirts, before the first battle. */
export function LineupStage({ view }: { view: View }) {
  const { t } = useT();
  return (
    <>
      <h1>{view.intro.final ? t("ss.lineup.final") : t("ss.lineup.title")}</h1>
      <p className="status">{t("ss.lineup.help", { n: view.lineup.length })}</p>
      <ul className="ss-grid" role="list">
        {view.lineup.map((id) => (
          <li key={id}>{view.shirts[id] && <ShirtView shirt={view.shirts[id]} />}</li>
        ))}
      </ul>
    </>
  );
}

/** A round's opening card. */
export function IntroStage({ view }: { view: View }) {
  const { t } = useT();
  const i = view.intro;
  return (
    <section className="ss-intro">
      <p className="status num">{i.final ? t("ss.intro.finalKicker") : t("ss.intro.kicker", { n: i.round, total: i.rounds })}</p>
      <h1>{i.final ? t("ss.intro.final") : t("ss.intro.round", { n: i.round })}</h1>
      <p className="ss-lead">{i.final ? t("ss.intro.finalHelp") : t("ss.intro.help")}</p>
    </section>
  );
}
