import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { isDone, isWaitedOn, roleOf, type View } from "../view";
import type { People } from "./people";
import { RecapList } from "./Reveal";
import { RoleCard } from "./small";
import { Standings } from "./Standings";
import { Defences } from "./TieBreak";

// The main screen's stages. The TV is a lit stage, like the other games' main
// screens: see the "Main screen" section of friendprint.css. It only ever
// shows what the whole room may see.

/** Everyone in the round along the bottom of the screen, as bulbs. A bulb
 * lights when its player is done with what the phase is waiting for; players
 * the phase is not waiting on stay dim. Who, never what. */
export function TvSeats({ view, people }: { view: View; people: People }) {
  return (
    <ul className="fp-tv-seats" role="list">
      {view.round.playerIds.map((id) => (
        <li
          key={id}
          className="fp-tv-seat"
          data-waited={isWaitedOn(view, id)}
          data-done={isDone(view, id)}
          style={{ "--hue": people.hueFor(id) } as CSSProperties}
        >
          <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
          <span className="fp-tv-seat-name">{people.nameFor(id)}</span>
        </li>
      ))}
    </ul>
  );
}

export function TvTheme({ view }: { view: View }) {
  const { t } = useT();
  return (
    <div className="fp-tv-theme">
      <h1 className="fp-tv-heading">{t("fp.tv.theme")}</h1>
      <ul className="fp-tv-themes" role="list">
        {view.round.themes.map((theme, i) => (
          <li key={theme.id} className="fp-tv-theme-card" style={{ "--i": i } as CSSProperties}>
            <h2>{theme.name}</h2>
            <p>{theme.description}</p>
          </li>
        ))}
      </ul>
    </div>
  );
}

/** The chosen theme and its roles. The same board stays up while everyone
 * matches on their phones, under a different heading. */
export function TvRoles({ view, matching }: { view: View; matching: boolean }) {
  const { t } = useT();
  const rp = view.roles;
  if (!rp) return null;
  return (
    <div className="fp-tv-roles">
      <header className="fp-tv-roles-head">
        <p className="fp-kicker">{matching ? rp.theme?.name : t("fp.roles.kicker")}</p>
        <h1 className="fp-tv-heading">{matching ? t("fp.tv.assign") : rp.theme?.name}</h1>
        <p className="fp-tv-sub">{matching ? t("fp.tv.assignSub") : rp.theme?.description}</p>
        {!matching && rp.drawn && <p className="fp-tv-note">{t("fp.roles.drawn")}</p>}
      </header>
      <div className="fp-tv-role-grid" data-many={rp.roles.length > 8}>
        {rp.roles.map((role, i) => (
          <RoleCard key={role.id} role={role} index={i} />
        ))}
      </div>
    </div>
  );
}

/** A tie-break's first half: the tied players, each lit once their word is in. */
export function TvDefence({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const d = view.defence;
  if (!d) return null;
  const role = roleOf(view, d.roleId);
  return (
    <div className="fp-tv-tie">
      <p className="fp-tv-alarm">{d.suddenDeath ? t("fp.tie.sudden") : t("fp.tie.title")}</p>
      <h1 className="fp-tv-heading">
        {t("fp.tie.for", { names: people.list(d.candidateIds.map(people.nameFor)), role: role?.name ?? "" })}
      </h1>
      <p className="fp-tv-sub">{t("fp.tie.writing")}</p>
      <ul className="fp-tv-duel" role="list">
        {d.candidateIds.map((id) => (
          <li key={id} className="fp-tv-duellist" data-done={isDone(view, id)} style={{ "--hue": people.hueFor(id) } as CSSProperties}>
            <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
            <span className="fp-tv-duel-name">{people.nameFor(id)}</span>
            <span className="fp-tv-duel-state">{isDone(view, id) ? t("fp.tie.ready") : t("fp.tie.writingState")}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

/** A tie-break's second half: every word on the table, and the vote. */
export function TvTieVote({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const tv = view.tieVote;
  if (!tv) return null;
  const role = roleOf(view, tv.roleId);
  const voted = view.progress.filter((p) => p.done).length;
  return (
    <div className="fp-tv-tie">
      <p className="fp-tv-alarm">{tv.suddenDeath ? t("fp.tie.sudden") : t("fp.tie.title")}</p>
      <h1 className="fp-tv-heading">{t("fp.tie.voteTitle", { role: role?.name ?? "" })}</h1>
      <Defences defences={tv.defences} people={people} />
      <p className="fp-tv-sub num">{t("fp.tv.votedCount", { n: voted, total: view.progress.length })}</p>
    </div>
  );
}

export function TvRecap({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <div className="fp-tv-recap">
      <p className="fp-kicker">{view.roles?.theme?.name}</p>
      <h1 className="fp-tv-heading">{t("fp.recap.title")}</h1>
      <RecapList view={view} people={people} />
    </div>
  );
}

export function TvStandings({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <div className="fp-tv-scores">
      <h1 className="fp-tv-heading">{t("fp.standings.title")}</h1>
      <Standings standings={view.leaderboard?.standings ?? []} people={people} />
    </div>
  );
}
