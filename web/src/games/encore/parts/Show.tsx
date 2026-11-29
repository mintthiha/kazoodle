import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import { Advantage, RoundKind, type AdvantagePlay, type Tally } from "../gen/encore_pb";
import { advantageKeys, roundKeys } from "../rules";
import { authorOf, promptFor, type View } from "../view";
import type { People } from "./people";
import { ContestantCard, Look, Person } from "./small";

// The show itself: what the phones and the main screen both put up at each
// beat. The phone wraps these with its controls; the main screen shows them
// bigger. Nothing here sends anything.

/** The cast, as cards. */
export function CastGrid({ view, people, ids }: { view: View; people: People; ids?: string[] }) {
  const { t } = useT();
  const list = ids ?? view.casting.playerIds;
  return (
    <div className="eh-cast">
      {list
        .filter((id) => view.cast[id])
        .map((id, i) => (
          <ContestantCard
            key={id}
            c={view.cast[id]}
            people={people}
            index={i}
            note={id === people.selfId ? t("eh.cast.you") : undefined}
          />
        ))}
    </div>
  );
}

/** The round's title, its rule and its prompt, as this reader should see it. */
export function PromptCard({ view, people, withRule = true }: { view: View; people: People; withRule?: boolean }) {
  const { t } = useT();
  const round = view.round;
  if (!round) return null;
  const keys = roundKeys(round.kind);
  const partner = round.pairs.find((p) => p.playerId === people.selfId)?.partnerId;
  return (
    <section className="eh-prompt" data-kind={RoundKind[round.kind]}>
      <p className="eh-kicker">{t(keys.title)}</p>
      <h1 className="eh-prompt-text">{promptFor(view, people.selfId, people.stageFor, t("eh.round.partner"))}</h1>
      {withRule && <p className="eh-rule">{t(keys.rule)}</p>}
      {partner && <p className="eh-lead">{t("eh.round.writingAbout", { name: people.stageFor(partner) })}</p>}
    </section>
  );
}

interface AnswerListProps {
  view: View;
  people: People;
  /** "show" while the answers are read, "vote" with buttons, "result" with
   * the counts and the authors. */
  mode: "show" | "vote" | "result";
  onVote?: (answerId: string) => void;
  disabled?: boolean;
}

/** The round's answers. Outside the anonymous round each names its writer
 * (and in the connections round, who it is about; in the accusation round,
 * who it accuses). In the anonymous round they are numbered until the result
 * says who wrote what. */
export function AnswerList({ view, people, mode, onVote, disabled }: AnswerListProps) {
  const { t } = useT();
  const pairs = view.round?.pairs ?? [];
  const votes = (id: string) => view.result?.results.find((r) => r.answerId === id)?.votes ?? 0;
  const winners = view.result?.winnerIds ?? [];

  return (
    <ul className="eh-answers" role="list" data-mode={mode}>
      {view.answers.map((a, i) => {
        const author = authorOf(view, a.id);
        const about = pairs.find((p) => p.playerId === author)?.partnerId;
        const mine = a.id === view.myEntry;
        const won = mode === "result" && winners.includes(author) && votes(a.id) > 0;
        const votable = mode === "vote" && onVote && a.text !== "" && !mine;
        const body = (
          <>
            <span className="eh-answer-text">{a.text || t("eh.answers.none")}</span>
            <span className="eh-answer-by">
              {author ? (
                <Person id={author} view={view} people={people} />
              ) : (
                <span className="eh-answer-anon">{t("eh.answers.anon", { n: i + 1 })}</span>
              )}
              {author && about && <span className="eh-answer-about">{t("eh.answers.about", { name: people.stageFor(about) })}</span>}
              {a.targetId && <span className="eh-answer-about eh-accuses">{t("eh.answers.accuses", { name: people.stageFor(a.targetId) })}</span>}
              {mine && <span className="eh-tag-yours">{t("eh.answers.yours")}</span>}
            </span>
            {mode === "result" && <span className="eh-answer-votes num">{t("eh.result.votes", { n: votes(a.id) })}</span>}
          </>
        );
        return (
          <li
            key={a.id}
            className="eh-answer"
            data-empty={a.text === ""}
            data-won={won}
            data-picked={view.myVote === a.id}
            style={{ "--i": i, "--hue": author ? people.hueFor(author) : 50 } as CSSProperties}
          >
            {votable ? (
              <button
                className="eh-answer-body"
                disabled={disabled}
                aria-label={t("eh.vote.for", { text: a.text })}
                onClick={() => onVote(a.id)}
              >
                {body}
              </button>
            ) : (
              <div className="eh-answer-body">{body}</div>
            )}
            {view.myVote === a.id && <p className="eh-picked">{t("eh.vote.picked")}</p>}
          </li>
        );
      })}
    </ul>
  );
}

/** Who won the challenge and what they won. */
export function ResultBanner({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const r = view.result;
  if (!r) return null;
  const adv = advantageKeys(r.advantage);
  return (
    <section className="eh-banner">
      {r.voteSkipped && <p className="status">{t("eh.result.skipped")}</p>}
      {r.drawn && <p className="status">{t("eh.result.drawn")}</p>}
      <h1>
        {r.winnerIds.length > 0
          ? t("eh.result.winner", { names: people.list(r.winnerIds.map(people.stageFor)) })
          : t("eh.result.none")}
      </h1>
      {r.bonusIds.length > 0 && (
        <p className="eh-bonus">
          {t("eh.result.bonus", { names: people.list(r.bonusIds.map(people.stageFor)), n: r.bonusIds.length })}
        </p>
      )}
      {r.advantage !== Advantage.UNSPECIFIED && (
        <div className="eh-advantage">
          <p className="eh-advantage-name">{t("eh.result.prize", { advantage: t(adv.name) })}</p>
          <p className="eh-advantage-help">{t(adv.help)}</p>
        </div>
      )}
    </section>
  );
}

/** The advantages played this round, one line each. */
export function PlaysList({ plays, people }: { plays: AdvantagePlay[]; people: People }) {
  const { t } = useT();
  if (plays.length === 0) return null;
  return (
    <section className="eh-plays">
      <p className="eh-kicker">{t("eh.elim.plays")}</p>
      <ul role="list">
        {plays.map((p) => (
          <li key={`${p.playerId}:${p.targetId}`}>
            {t(advantageKeys(p.advantage).played, { name: people.stageFor(p.playerId), target: people.stageFor(p.targetId) })}
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Elimination votes, most first, as bars. Never who voted for whom. */
export function Tallies({
  title,
  tallies,
  view,
  people,
  out,
  safe,
}: {
  title: string;
  tallies: Tally[];
  view: View;
  people: People;
  out: string;
  safe: string[];
}) {
  const { t } = useT();
  if (tallies.length === 0) return null;
  const most = Math.max(...tallies.map((x) => x.votes));
  return (
    <section className="eh-tallies">
      <p className="eh-kicker">{title}</p>
      <ul role="list">
        {tallies.map((x, i) => (
          <li
            key={x.playerId}
            className="eh-tally"
            data-out={x.playerId === out}
            style={{ "--i": i, "--share": x.votes / most, "--hue": people.hueFor(x.playerId) } as CSSProperties}
          >
            <Person id={x.playerId} view={view} people={people} />
            <span className="eh-tally-bar" aria-hidden="true" />
            <span className="eh-tally-n num">{t("eh.result.votes", { n: x.votes })}</span>
            {safe.includes(x.playerId) && <span className="eh-tally-safe">{t("eh.elimResult.safe")}</span>}
          </li>
        ))}
      </ul>
    </section>
  );
}

/** The eliminated contestant walking out, and the vote that did it. */
export function ElimResultCard({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const er = view.elimResult;
  if (!er) return null;
  return (
    <section className="eh-out">
      <div className="eh-out-who">
        <Look c={view.cast[er.eliminatedId]} id={er.eliminatedId} people={people} />
      </div>
      <h1>{t("eh.elimResult.out", { name: people.stageFor(er.eliminatedId) })}</h1>
      {er.drawn && <p className="status">{t("eh.elimResult.drawn")}</p>}
      <Tallies title={t("eh.elimResult.first")} tallies={er.tallies} view={view} people={people} out={er.eliminatedId} safe={er.protectedIds} />
      <Tallies title={t("eh.elimResult.runoff")} tallies={er.runoffTallies} view={view} people={people} out={er.eliminatedId} safe={[]} />
    </section>
  );
}

/** The doorbell: the old contestant, their parting words, and who walks back
 * in. */
export function ReentryCard({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const re = view.reentry;
  if (!re?.before || !re.after) return null;
  const mine = re.playerId === people.selfId;
  return (
    <section className="eh-reentry">
      <p className="eh-bell">{t("eh.reentry.bell")}</p>
      <figure className="eh-goodbye-quote">
        <blockquote>{re.goodbye || t("eh.goodbye.default")}</blockquote>
        <figcaption>
          {t("eh.reentry.said")} · {t("eh.reentry.was")} {re.before.name}
        </figcaption>
      </figure>
      <h1 className="eh-back">{mine ? t("eh.reentry.you") : t("eh.reentry.back", { name: people.stageFor(re.playerId) })}</h1>
      <div className="eh-door">
        <ContestantCard c={re.after} people={people} />
      </div>
    </section>
  );
}

/** The whole house before the finale vote: everyone as they are now, with
 * the names they went by before. */
export function FinaleCast({ view, people }: { view: View; people: People }) {
  const fv = view.finaleVote;
  if (!fv) return null;
  return (
    <div className="eh-cast">
      {fv.contestants.map((c, i) => (
        <ContestantCard key={c.playerId} c={c} people={people} index={i} />
      ))}
    </div>
  );
}

/** The final leaderboard: the only place anyone sees anyone else's score.
 *
 * It is revealed the way a finale is: from last place up, one row at a time,
 * and only then the winner's name. The rows are in rank order on screen, so
 * each one's turn (--reveal) counts from the bottom; the title waits for all
 * of them (--count). With reduced motion it is all there at once. */
export function FinalBoard({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const fr = view.final;
  if (!fr) return null;
  const winners = fr.winnerIds.map(people.stageFor);
  const mine = fr.standings.find((s) => s.playerId === people.selfId);
  const count = fr.standings.length;
  const finaleVotes = (id: string) => fr.finaleVotes.find((x) => x.playerId === id)?.votes ?? 0;
  return (
    <section className="eh-final" style={{ "--count": count } as CSSProperties}>
      <p className="eh-kicker">{t("eh.final.title")}</p>
      <h1 className="eh-final-title">
        {winners.length === 1 ? t("eh.final.winner", { name: winners[0] }) : t("eh.final.tie", { names: people.list(winners) })}
      </h1>
      {fr.endedEarly && <p className="status">{t("eh.final.early")}</p>}
      {mine && <p className="eh-final-mine">{t("eh.final.yours", { score: mine.score, rank: mine.rank })}</p>}
      <Speeches view={view} people={people} />
      <ol className="eh-standings" role="list">
        {fr.standings.map((s, i) => (
          <li
            key={s.playerId}
            className="eh-standing"
            data-first={s.rank === 1}
            style={{ "--reveal": count - 1 - i, "--hue": people.hueFor(s.playerId) } as CSSProperties}
          >
            <span className="eh-rank num">{s.rank}</span>
            <Look c={view.cast[s.playerId]} id={s.playerId} people={people} />
            <span className="eh-standing-who">
              <span className="eh-standing-name">
                {people.stageFor(s.playerId)}
                {s.playerId === people.selfId && <span className="you"> {t("eh.you")}</span>}
              </span>
              {s.recasts > 0 && <span className="eh-standing-recasts">{t("eh.final.recasts", { n: s.recasts })}</span>}
              {finaleVotes(s.playerId) > 0 && (
                <span className="eh-standing-recasts">{t("eh.final.votes", { n: finaleVotes(s.playerId) })}</span>
              )}
            </span>
            <span className="eh-score num">{s.score}</span>
          </li>
        ))}
      </ol>
    </section>
  );
}

/** The victory speeches given so far, as quotes. */
export function Speeches({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const given = Object.entries(view.speeches);
  if (given.length === 0) return null;
  return (
    <>
      {given.map(([id, text]) => (
        <figure key={id} className="eh-goodbye-quote eh-speech">
          <blockquote>{text}</blockquote>
          <figcaption>{t("eh.speech.by", { name: people.stageFor(id) })}</figcaption>
        </figure>
      ))}
    </>
  );
}
