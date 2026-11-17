import type { CSSProperties } from "react";
import { useT, type MessageKey } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { TieOutcome, type RoleResult, type Tally } from "../gen/friendprint_pb";
import { roleOf, type View } from "../view";
import type { People } from "./people";
import { Person } from "./small";

// The reveals, shared by phone and main screen: one role's count, a
// tie-break's verdict, and the round's recap. The stylesheet decides how big
// things are and when they arrive: the bars come in one by one and the result
// lands after the last, on every screen at the same moment, so a phone never
// gives the answer away before the TV does.

interface BarsProps {
  tallies: Tally[];
  /** Who to mark as in the lead. */
  leaders: string[];
  people: People;
  /** What is being counted, for a screen reader: ballots or votes. */
  unit: MessageKey;
}

/** A count as bars: one row per person, longest first. */
export function TallyBars({ tallies, leaders, people, unit }: BarsProps) {
  const { t } = useT();
  const top = tallies[0]?.votes ?? 0;
  return (
    <ul className="fp-bars" role="list">
      {tallies.map((row, i) => (
        <li
          key={row.playerId}
          className="fp-bar-row"
          data-lead={leaders.includes(row.playerId)}
          style={{ "--i": i, "--share": top > 0 ? row.votes / top : 0, "--hue": people.hueFor(row.playerId) } as CSSProperties}
        >
          <Avatar name={people.nameFor(row.playerId)} hue={people.hueFor(row.playerId)} />
          <span className="fp-bar-name">{people.nameFor(row.playerId)}</span>
          <span className="fp-bar-track" aria-hidden="true">
            <span className="fp-bar-fill" />
          </span>
          <span className="fp-bar-n num" aria-label={t(unit, { n: row.votes })}>
            {row.votes}
          </span>
        </li>
      ))}
    </ul>
  );
}

/** One role's count: the role, who got how many ballots, and what came of it. */
export function RoleRevealCard({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const reveal = view.reveal;
  if (!reveal) return null;
  const role = roleOf(view, reveal.roleId);
  const tied = reveal.tiedIds;

  let outcome: "winner" | "tie" | "nobody";
  let line: string;
  if (reveal.winnerId) {
    outcome = "winner";
    line = t("fp.reveal.winner", { name: people.nameFor(reveal.winnerId) });
  } else if (tied.length > 0) {
    outcome = "tie";
    line = t("fp.reveal.tie", { names: people.list(tied.map(people.nameFor)) });
  } else {
    outcome = "nobody";
    line = t("fp.reveal.nobody");
  }

  return (
    <section className="fp-reveal" data-outcome={outcome} style={{ "--n": reveal.tallies.length } as CSSProperties}>
      <p className="fp-kicker num">{t("fp.reveal.count", { n: reveal.index, total: reveal.total })}</p>
      <h1 className="fp-reveal-role">{role?.name}</h1>
      <p className="fp-role-desc">{role?.description}</p>
      <TallyBars
        tallies={reveal.tallies}
        leaders={reveal.winnerId ? [reveal.winnerId] : tied}
        people={people}
        unit="fp.reveal.ballots"
      />
      <p className="fp-outcome">{line}</p>
      {reveal.scorerIds.length > 0 && (
        <p className="fp-scorers">{t("fp.reveal.scorers", { names: people.list(reveal.scorerIds.map(people.nameFor)) })}</p>
      )}
    </section>
  );
}

/** How a tie-break ended: who took the role, how, and who scored. */
export function VerdictCard({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const verdict = view.verdict;
  if (!verdict) return null;
  const role = roleOf(view, verdict.roleId);

  let how: string;
  if (verdict.outcome === TieOutcome.VOTE) how = t("fp.verdict.vote", { n: verdict.bonus });
  else if (verdict.outcome === TieOutcome.CHANCE) how = t("fp.verdict.chance");
  else how = t("fp.verdict.default");

  return (
    <section className="fp-reveal fp-verdict" data-outcome="winner" style={{ "--n": verdict.tallies.length } as CSSProperties}>
      <p className="fp-kicker">{t("fp.tie.title")}</p>
      <h1 className="fp-reveal-role">{role?.name}</h1>
      <TallyBars tallies={verdict.tallies} leaders={[verdict.winnerId]} people={people} unit="fp.verdict.votes" />
      <p className="fp-outcome">{t("fp.verdict.takes", { name: people.nameFor(verdict.winnerId), role: role?.name ?? "" })}</p>
      <p className="fp-how">{how}</p>
      {verdict.scorerIds.length > 0 && (
        <p className="fp-scorers">{t("fp.reveal.scorers", { names: people.list(verdict.scorerIds.map(people.nameFor)) })}</p>
      )}
    </section>
  );
}

/** The round's roles and who ended up with each. */
export function RecapList({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const results: RoleResult[] = view.recap?.results ?? [];
  return (
    <ul className="fp-recap" role="list">
      {results.map((r, i) => (
        <li key={r.roleId} className="fp-recap-row" data-self={r.winnerId === people.selfId} style={{ "--i": i } as CSSProperties}>
          <span className="fp-recap-role">
            {roleOf(view, r.roleId)?.name}
            {r.tieBreak && <span className="pill">{t("fp.recap.tieBreak")}</span>}
          </span>
          {r.winnerId ? (
            <Person id={r.winnerId} people={people} />
          ) : (
            <span className="fp-recap-nobody">{t("fp.recap.nobody")}</span>
          )}
        </li>
      ))}
    </ul>
  );
}
