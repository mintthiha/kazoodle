import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import type { BattlePhase, BattleResult, FinalResult, RoundWinner } from "../gen/shirts_pb";
import type { View } from "../view";
import type { People } from "./people";
import { ShirtView } from "./ShirtView";
import { CreditLine } from "./small";
import { bestGrid, useStageAspect } from "./tvGrid";

// The main screen's own layouts. A phone stacks things in a column and
// scrolls; a TV has a fixed rectangle seen from across the room, so every
// layout here is sized from the screen itself and fills it. The phone keeps
// the shared parts in Stages.tsx.

/** A round's title card, with the steps ahead laid out underneath. */
export function TvIntro({ view }: { view: View }) {
  const { t } = useT();
  const i = view.intro;
  const steps = i.final
    ? ([] as string[])
    : [t("ss.tv.stepDraw"), t("ss.tv.stepWrite"), t("ss.tv.stepDesign"), t("ss.tv.stepBattle")];
  return (
    <section className="ss-tv-intro">
      <p className="ss-tv-kicker num">
        {i.final ? t("ss.intro.finalKicker") : t("ss.intro.kicker", { n: i.round, total: i.rounds })}
      </p>
      <h1 className="ss-tv-title">{i.final ? t("ss.intro.final") : t("ss.intro.round", { n: i.round })}</h1>
      <p className="ss-tv-sub">{i.final ? t("ss.intro.finalHelp") : t("ss.intro.help")}</p>
      {steps.length > 0 && (
        <ol className="ss-tv-steps">
          {steps.map((s, n) => (
            <li key={s} style={{ "--i": n } as CSSProperties}>
              <span className="ss-tv-step-n num">{n + 1}</span>
              {s}
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}

/** Who the room is waiting on: a bulb per player, dark until they are done,
 * then lit in their own colour. Bulbs grow to fill the screen at a small
 * table and shrink to fit a big one. */
export function TvSeats({ view, people, call }: { view: View; people: People; call: string }) {
  const { t } = useT();
  const ids = view.intro.playerIds;
  const target = view.stage === "draw" ? view.drawCount : view.stage === "slogans" ? view.sloganMin : 0;
  const done = ids.filter((id) => view.progress.find((p) => p.playerId === id)?.done).length;
  // A bulb with its name and count under it is taller than it is wide.
  const { cols, rows } = bestGrid(ids.length, useStageAspect(), 0.75);
  return (
    <section className="ss-tv-make">
      <h1 className="ss-tv-call">{call}</h1>
      <p className="ss-tv-sub num">{t("ss.tv.doneCount", { n: done, total: ids.length })}</p>
      <ul className="ss-tv-bulbs" role="list" style={{ "--cols": cols, "--rows": rows } as CSSProperties}>
        {ids.map((id, i) => {
          const p = view.progress.find((row) => row.playerId === id);
          const isDone = p?.done ?? false;
          return (
            <li
              key={id}
              className="ss-tv-bulb"
              data-done={isDone}
              style={{ "--hue": people.hueFor(id), "--i": i } as CSSProperties}
            >
              <span className="ss-tv-bulb-float">
                <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
                <span className="ss-tv-bulb-name">{people.nameFor(id)}</span>
                <span className="ss-tv-bulb-state num">
                  {isDone ? t("ss.seatDone") : target > 0 ? `${p?.count ?? 0}/${target}` : "…"}
                </span>
              </span>
            </li>
          );
        })}
      </ul>
    </section>
  );
}

/** The showdown's shirts, before the first battle, filling the screen. */
export function TvLineup({ view }: { view: View }) {
  const { t } = useT();
  const { cols, rows } = bestGrid(view.lineup.length, useStageAspect());
  return (
    <section className="ss-tv-lineup">
      <h1 className="ss-tv-call">{view.intro.final ? t("ss.lineup.final") : t("ss.lineup.title")}</h1>
      <p className="ss-tv-sub">{t("ss.lineup.help", { n: view.lineup.length })}</p>
      <ul className="ss-tv-shirts" role="list" style={{ "--cols": cols, "--rows": rows } as CSSProperties}>
        {view.lineup.map((id, i) => (
          <li key={id} style={{ "--i": i } as CSSProperties}>
            {view.shirts[id] && <ShirtView shirt={view.shirts[id]} />}
          </li>
        ))}
      </ul>
    </section>
  );
}

/** One light per voter, lit as the votes come in: who has voted is secret,
 * how many have is not. */
function VoteLights({ voted, total }: { voted: number; total: number }) {
  const { t } = useT();
  return (
    <div className="ss-tv-votes">
      <ul className="ss-tv-lights" role="list" aria-label={t("ss.votedCount", { n: voted, total })}>
        {Array.from({ length: total }, (_, i) => (
          <li key={i} className="ss-tv-light" data-on={i < voted} />
        ))}
      </ul>
      <p className="ss-tv-sub">{t("ss.tv.vote")}</p>
    </div>
  );
}

/** Two shirts head to head, as big as the screen allows. */
export function TvBattle({ view, battle }: { view: View; battle: BattlePhase }) {
  const { t } = useT();
  const champion = view.shirts[battle.championId];
  const challenger = view.shirts[battle.challengerId];
  return (
    <section className="ss-tv-arena">
      <header className="ss-tv-arena-head">
        <p className="ss-tv-kicker num">
          {battle.final ? t("ss.battle.final") : t("ss.battle.ofN", { n: battle.battle, total: battle.battles })}
        </p>
        <h1 className="ss-tv-call">{battle.rematch ? t("ss.battle.rematch") : t("ss.battle.title")}</h1>
      </header>
      <div className="ss-tv-duel">
        <figure className="ss-tv-contender" data-role="champion">
          <figcaption className="ss-tv-badge" data-streak={battle.streak > 0}>
            {battle.streak > 0 ? t("ss.battle.onStreak", { n: battle.streak }) : t("ss.battle.onStage")}
          </figcaption>
          {champion && <ShirtView shirt={champion} />}
        </figure>
        <span className="ss-tv-vs" aria-hidden="true">
          VS
        </span>
        <figure className="ss-tv-contender" data-role="challenger">
          <figcaption className="ss-tv-badge">{t("ss.battle.challenger")}</figcaption>
          {challenger && <ShirtView shirt={challenger} />}
        </figure>
      </div>
      <VoteLights voted={view.voted} total={view.voters} />
    </section>
  );
}

/** How a battle went: the winner lit and lifted, the loser dimmed with its
 * makers named. */
export function TvResult({ view, result, people }: { view: View; result: BattleResult; people: People }) {
  const { t } = useT();
  let headline: string;
  if (result.tied) headline = t("ss.result.tied");
  else if (result.keptOnTie) headline = t("ss.result.kept");
  else if (result.winnerId === result.championId) headline = t("ss.result.defends", { n: result.streak });
  else headline = t("ss.result.upset");

  const side = (id: string, votes: number) => {
    const state = result.tied ? "tied" : result.winnerId === id ? "won" : "lost";
    return (
      <figure className="ss-tv-contender" data-result={state}>
        <figcaption className="ss-tv-score num">{t("ss.result.votes", { n: votes })}</figcaption>
        {view.shirts[id] && <ShirtView shirt={view.shirts[id]} />}
        {state === "lost" && <CreditLine credits={result.loser} people={people} />}
      </figure>
    );
  };
  return (
    <section className="ss-tv-arena">
      <header className="ss-tv-arena-head">
        <h1 className="ss-tv-call">{headline}</h1>
      </header>
      <div className="ss-tv-duel">
        {side(result.championId, result.championVotes)}
        <span className="ss-tv-vs" aria-hidden="true">
          VS
        </span>
        {side(result.challengerId, result.challengerVotes)}
      </div>
    </section>
  );
}

/** A round's winner, or the champion, under a turning sunburst. */
export function TvWinner({ view, winner, people }: { view: View; winner: RoundWinner; people: People }) {
  const { t } = useT();
  const shirt = winner.shirtId ? view.shirts[winner.shirtId] : undefined;
  return (
    <section className="ss-tv-crown">
      <div className="ss-tv-crown-text">
        <p className="ss-tv-kicker">
          {winner.final ? t("ss.winner.finalKicker") : t("ss.winner.kicker", { n: winner.round })}
        </p>
        <h1 className="ss-tv-title">{winner.final ? t("ss.winner.champion") : t("ss.winner.title")}</h1>
        {shirt && winner.wins > 0 && <p className="ss-tv-sub num">{t("ss.winner.wins", { n: winner.wins })}</p>}
        {shirt && <CreditLine credits={winner.credits} people={people} />}
        {!shirt && <p className="ss-tv-sub">{t("ss.winner.none")}</p>}
      </div>
      {shirt && (
        <div className="ss-tv-hero">
          <span className="ss-tv-rays" aria-hidden="true" />
          <ShirtView shirt={shirt} />
        </div>
      )}
    </section>
  );
}

/** The end: the champion big on one side, every other shirt on the other. */
export function TvFinal({ view, final, people }: { view: View; final: FinalResult; people: People }) {
  const { t } = useT();
  const champion = final.championId ? view.shirts[final.championId] : undefined;
  const others = final.shirts.filter((s) => s.id !== final.championId);
  const best = final.bestStreak > 1 ? view.shirts[final.bestStreakId] : undefined;
  return (
    <section className="ss-tv-finale">
      <div className="ss-tv-finale-champ">
        <p className="ss-tv-kicker">{t("ss.final.title")}</p>
        {final.endedEarly && <p className="notice-line">{t("ss.final.endedEarly")}</p>}
        {champion ? (
          <>
            <h1 className="ss-tv-title">{t("ss.winner.champion")}</h1>
            <div className="ss-tv-hero">
              <span className="ss-tv-rays" aria-hidden="true" />
              <ShirtView shirt={champion} />
            </div>
            <CreditLine credits={view.credits[champion.id]} people={people} />
          </>
        ) : (
          <p className="ss-tv-sub">{t("ss.final.noChampion")}</p>
        )}
        {best && (
          <p className="ss-tv-sub">{t("ss.final.bestStreak", { n: final.bestStreak, slogan: best.slogan || "—" })}</p>
        )}
      </div>
      {others.length > 0 && (
        <div className="ss-tv-finale-rest">
          <h2>{t("ss.final.allShirts")}</h2>
          <ul className="ss-tv-wall" role="list">
            {others.map((s, i) => (
              <li key={s.id} style={{ "--i": i } as CSSProperties}>
                <ShirtView shirt={s} />
                <CreditLine credits={view.credits[s.id]} people={people} />
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}
