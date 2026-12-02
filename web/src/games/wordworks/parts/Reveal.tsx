import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { ScoreReason, type AnswerResult, type FinalResult, type ScoreEvent, type Standing } from "../gen/wordworks_pb";
import type { People } from "./people";
import { AnswerTiles } from "./Tiles";

// The results: one answer's reveal, the ledger of what every vote paid, the
// standings and the final board. All plain data-in, markup-out, shared by the
// phone and the main screen.

interface RevealProps {
  result: AnswerResult;
  people: People;
  /** Its place in the reveal, for the stagger. */
  index: number;
  /** Show the prompt it answered, for the final gallery. */
  withPrompt?: boolean;
}

/** One answer with everything about it revealed: who built it, who voted for
 * it, whose words it used and what each of them earned. Its tiles wear their
 * writers' hues, so the contributor list and the tiles read together. */
export function AnswerReveal({ result, people, index, withPrompt = false }: RevealProps) {
  const { t } = useT();
  const author = people.nameFor(result.authorId);
  const mine = result.authorId === people.selfId;
  const answer = result.answer!;
  return (
    <article
      className="ww-reveal"
      data-winner={result.winner}
      data-mine={mine}
      style={{ "--i": index, "--hue": people.hueFor(result.authorId) } as CSSProperties}
    >
      {withPrompt && <p className="ww-reveal-prompt">{t("ww.final.answered", { n: result.round, prompt: result.prompt })}</p>}
      <div className="ww-reveal-head">
        <span className="ww-letter" aria-hidden="true">
          {answer.id}
        </span>
        <span className="ww-badges">
          {result.winner && <span className="ww-badge" data-kind="winner">{t("ww.results.winner")}</span>}
          {result.teamBonus && <span className="ww-badge">{t("ww.results.team")}</span>}
          {result.autoSubmitted && <span className="ww-badge" data-kind="quiet">{t("ww.results.auto")}</span>}
          {mine && <span className="ww-badge" data-kind="mine">{t("ww.results.yours")}</span>}
        </span>
      </div>
      <AnswerTiles tiles={answer.tiles} text={answer.text} people={people} />
      <div className="ww-reveal-author">
        <Avatar name={author} hue={people.hueFor(result.authorId)} />
        <span className="ww-reveal-name">{author}</span>
        <span className="ww-reveal-votes num">{t("ww.results.votes", { n: result.votes })}</span>
        <span className="ww-points num">{t("ww.points", { n: result.authorPoints })}</span>
      </div>
      {result.voterIds.length > 0 && (
        <p className="ww-reveal-line">
          {t("ww.results.votedBy", { names: people.list(result.voterIds.map(people.nameFor)) })}
        </p>
      )}
      {result.contributions.length > 0 ? (
        <dl className="ww-contribs">
          <dt>{t("ww.results.wordsBy")}</dt>
          {result.contributions.map((c) => (
            <dd key={c.playerId} style={{ "--hue": people.hueFor(c.playerId) } as CSSProperties}>
              <span className="ww-contrib-dot" aria-hidden="true" />
              {people.nameFor(c.playerId)}
              {c.points > 0 && <span className="ww-points num">{t("ww.points", { n: c.points })}</span>}
            </dd>
          ))}
        </dl>
      ) : (
        withPrompt || <p className="ww-reveal-line">{t("ww.results.noWords")}</p>
      )}
    </article>
  );
}

/** Every line the prompt paid, in the order the server paid it, folded away
 * under a summary: the receipt for every score on screen. */
export function Ledger({ lines, people }: { lines: ScoreEvent[]; people: People }) {
  const { t } = useT();
  return (
    <details className="ww-ledger">
      <summary>{t("ww.results.ledger")}</summary>
      {lines.length === 0 ? (
        <p className="status">{t("ww.ledger.empty")}</p>
      ) : (
        <ol className="ww-ledger-lines" role="list">
          {lines.map((l, i) => (
            <li key={i} className="num" data-self={l.playerId === people.selfId}>
              {ledgerLine(l, people, t)}
            </li>
          ))}
        </ol>
      )}
    </details>
  );
}

function ledgerLine(l: ScoreEvent, people: People, t: ReturnType<typeof useT>["t"]): string {
  const vars = { name: people.nameFor(l.playerId), n: l.amount, letter: l.answerId, voter: people.nameFor(l.voterId) };
  switch (l.reason) {
    case ScoreReason.WORDS:
      return t("ww.ledger.words", vars);
    case ScoreReason.WIN:
      return t("ww.ledger.win", vars);
    case ScoreReason.TEAM:
      return t("ww.ledger.team", vars);
    default:
      return t("ww.ledger.vote", vars);
  }
}

interface StandingsProps {
  standings: Standing[];
  people: People;
  /** Show where every score came from, for the final screen. */
  breakdown?: boolean;
}

/** The leaderboard: rank, player, the latest round's gain, total. Players on
 * the same score share a rank, as the server ranks them; anyone who left is
 * listed last with their points kept. */
export function Standings({ standings, people, breakdown = false }: StandingsProps) {
  const { t } = useT();
  return (
    <ol className="ww-standings" role="list">
      {standings.map((s, i) => {
        const name = people.nameFor(s.playerId);
        return (
          <li
            key={s.playerId}
            className="ww-standing"
            data-lead={s.rank === 1 && s.score > 0}
            data-self={s.playerId === people.selfId}
            data-left={s.left}
            style={{ "--i": i } as CSSProperties}
          >
            <span className="ww-rank num">{s.left ? "–" : s.rank}</span>
            <Avatar name={name} hue={people.hueFor(s.playerId)} />
            <span className="ww-standing-name">
              {name}
              {s.left && <span className="pill pill-offline">{t("ww.standings.left")}</span>}
              {breakdown && (
                <span className="ww-breakdown num">
                  {t("ww.standings.breakdown", {
                    votes: s.votePoints,
                    wins: s.winPoints,
                    words: s.wordPoints,
                    team: s.teamPoints,
                  })}
                </span>
              )}
            </span>
            {s.delta > 0 && <span className="ww-delta num">+{s.delta}</span>}
            <span className="ww-score num">{s.score}</span>
          </li>
        );
      })}
    </ol>
  );
}

/** The final screen: who got the job, the standings with every score broken
 * down, and the answers the room liked best. */
export function FinalBoard({ final, people }: { final: FinalResult; people: People }) {
  const { t } = useT();
  const names = final.winnerIds.map(people.nameFor);
  const title =
    names.length === 0
      ? t("ww.final.none")
      : names.length === 1
        ? t("ww.final.one", { name: names[0] })
        : t("ww.final.tie", { names: people.list(names) });
  return (
    <div className="ww-final">
      <h1 className="ww-final-title">{title}</h1>
      {final.endedEarly && <p className="status">{t("ww.final.early")}</p>}
      <Standings standings={final.standings} people={people} breakdown />
      {final.gallery.length > 0 && (
        <section className="ww-gallery">
          <h2>{t("ww.final.gallery")}</h2>
          {final.gallery.map((r, i) => (
            <AnswerReveal key={`${r.round}-${r.answer?.id}-${i}`} result={r} people={people} index={i} withPrompt />
          ))}
        </section>
      )}
    </div>
  );
}
