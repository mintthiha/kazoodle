import type { CSSProperties } from "react";
import { Countdown } from "../../../clock/Countdown";
import { useCountdown } from "../../../clock/useCountdown";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { roundName } from "../rules";
import { isDone, type View } from "../view";
import type { People } from "./people";
import { AnswerReveal, Standings } from "./Reveal";
import { AnswerTiles } from "./Tiles";

// The main screen's stages. Each takes the folded view and draws one phase
// for a room to read from across the sofa: big type, nothing secret.

/** The clock as a bar across the top of the stage. */
export function TvClock({ view }: { view: View }) {
  const { t } = useT();
  const left = useCountdown(view.seconds, view.clockKey);
  if (view.paused) {
    return (
      <p className="ww-tv-paused" role="status">
        {t("ww.paused")}
      </p>
    );
  }
  if (left === null || view.stage === "final") return <div className="ww-tv-clock-gap" />;
  return <Countdown seconds={left} total={view.seconds} label={t("ww.secondsLeft", { n: left })} />;
}

export function TvIntro({ view }: { view: View }) {
  const { t } = useT();
  const name = roundName(view.intro.category);
  return (
    <div className="ww-tv-intro">
      <p className="ww-tv-kicker num">{t("ww.bar.round", { n: view.intro.round, total: view.intro.rounds })}</p>
      <h1 className="ww-tv-title">{t(`ww.round.${name}`)}</h1>
      <p className="ww-tv-sub">{t(`ww.intro.${name}`)}</p>
      {view.intro.restarts > 0 && <p className="ww-badge">{t("ww.intro.restarted")}</p>}
    </div>
  );
}

/** Everyone as an ID badge on a lanyard, lit once they are done. */
export function TvBadges({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <ul className="ww-tv-badges" role="list">
      {view.intro.playerIds.map((id, i) => {
        const done = isDone(view, id);
        const name = people.nameFor(id);
        return (
          <li
            key={id}
            className="ww-tv-badge"
            data-done={done}
            style={{ "--hue": people.hueFor(id), "--i": i } as CSSProperties}
          >
            <Avatar name={name} hue={people.hueFor(id)} />
            <span className="ww-tv-badge-name">{name}</span>
            <span className="ww-tv-badge-state">{done ? t("ww.seat.done") : t("ww.seat.working")}</span>
          </li>
        );
      })}
    </ul>
  );
}

export function TvWarmup({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <div className="ww-tv-column">
      <h1 className="ww-tv-heading">{t("ww.warmup.title")}</h1>
      <p className="ww-tv-sub">{t("ww.tv.warmup")}</p>
      <TvBadges view={view} people={people} />
    </div>
  );
}

/** A stable scatter for word i: the same word lands in the same place on
 * every render, without keeping positions in state. */
function scatter(i: number): CSSProperties {
  const h = (n: number) => {
    const x = Math.sin(i * 12.9898 + n * 78.233) * 43758.5453;
    return x - Math.floor(x);
  };
  return {
    "--x": `${Math.round(4 + h(1) * 84)}%`,
    "--y": `${Math.round(6 + h(2) * 80)}%`,
    "--r": `${Math.round((h(3) - 0.5) * 24)}deg`,
    "--i": i,
  } as CSSProperties;
}

/** The pool beat: the round's words thrown across the stage. */
export function TvPool({ view }: { view: View }) {
  const { t } = useT();
  return (
    <div className="ww-tv-pool">
      <div className="ww-tv-cloud" aria-hidden="true">
        {view.words.map((w, i) => (
          <span key={i} className="ww-tile" data-kind="word" style={scatter(i)}>
            {w}
          </span>
        ))}
      </div>
      <div className="ww-tv-pool-card">
        <h1 className="ww-tv-heading">{t("ww.pool.title")}</h1>
        <p className="ww-tv-sub">{t("ww.pool.lead")}</p>
      </div>
    </div>
  );
}

export function TvAnswer({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const phase = view.answer!;
  return (
    <div className="ww-tv-column">
      <p className="ww-tv-kicker num">{t("ww.answer.kicker", { n: phase.promptIndex, total: phase.prompts })}</p>
      <h1 className="ww-tv-prompt">{phase.prompt}</h1>
      <p className="ww-tv-sub">{t("ww.tv.answer")}</p>
      <TvBadges view={view} people={people} />
    </div>
  );
}

/** Every answer on the board, lettered, no names unless the host said so. */
export function TvVote({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const vote = view.vote!;
  return (
    <div className="ww-tv-column">
      <p className="ww-tv-kicker">{vote.prompt}</p>
      <ul className="ww-tv-grid" role="list" data-count={vote.answers.length}>
        {vote.answers.map((a, i) => (
          <li key={a.id} className="ww-tv-card" style={{ "--i": i } as CSSProperties}>
            <span className="ww-letter">{a.id}</span>
            <AnswerTiles tiles={a.tiles} text={a.text} />
            {a.authorId && <span className="ww-tv-card-by">{people.nameFor(a.authorId)}</span>}
          </li>
        ))}
      </ul>
      <p className="ww-tv-sub num">
        {t("ww.tv.vote")} · {t("ww.votedCount", { n: view.voted, total: view.voters })}
      </p>
    </div>
  );
}

/** The reveal, fewest votes first so the room builds up to the winner. */
export function TvResults({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const results = view.results!;
  return (
    <div className="ww-tv-column">
      <p className="ww-tv-kicker">{results.prompt}</p>
      {results.results.length === 0 && <h1 className="ww-tv-heading">{t("ww.results.empty")}</h1>}
      {results.voteSkipped && results.results.length > 0 && <p className="ww-tv-sub">{t("ww.results.skipped")}</p>}
      <div className="ww-tv-reveals" data-count={results.results.length}>
        {results.results.map((r, i) => (
          <AnswerReveal key={r.answer?.id ?? i} result={r} people={people} index={i} />
        ))}
      </div>
    </div>
  );
}

export function TvStandings({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <div className="ww-tv-column ww-tv-narrow">
      <h1 className="ww-tv-heading">{t("ww.standings.title")}</h1>
      <Standings standings={view.leaderboard?.standings ?? []} people={people} />
    </div>
  );
}
