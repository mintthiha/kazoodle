import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import type { FinalResult, Title } from "../gen/friendprint_pb";
import type { People } from "./people";

/** The roles a title was built from, or the line for someone with none. */
function RolesLine({ title }: { title: Title }) {
  const { t } = useT();
  return (
    <span className="fp-title-roles">
      {title.fallback ? t("fp.final.noRoles") : title.roles.map((r) => r.name).join(" · ")}
    </span>
  );
}

// The final screen, shared by phone and main screen: who won, then everyone's
// title in the order they finished, with the roles each was built from. A
// phone gets its own title first and biggest.
export function FinalBoard({ final, people }: { final: FinalResult; people: People }) {
  const { t } = useT();
  const names = final.winnerIds.map(people.nameFor);
  let headline: string;
  if (names.length === 0) headline = t("fp.final.nobody");
  else if (names.length === 1) headline = t("fp.final.winner", { name: names[0] });
  else headline = t("fp.final.tie", { names: people.list(names) });

  const mine = final.titles.find((title) => title.playerId === people.selfId);

  return (
    <div className="fp-final">
      <header className="fp-final-head">
        {final.endedEarly && <p className="status">{t("fp.final.early")}</p>}
        <h1 className="fp-final-title">{headline}</h1>
      </header>

      {mine && (
        <section className="fp-mine" style={{ "--hue": people.hueFor(mine.playerId) } as CSSProperties}>
          <p className="fp-kicker">{t("fp.final.yours")}</p>
          <p className="fp-mine-title">{mine.title}</p>
          <RolesLine title={mine} />
        </section>
      )}

      <section className="fp-final-all">
        <h2>{t("fp.final.titles")}</h2>
        <ol className="fp-titles" role="list">
          {final.titles.map((title, i) => {
            const s = final.standings.find((row) => row.playerId === title.playerId);
            const name = people.nameFor(title.playerId);
            return (
              <li
                key={title.playerId}
                className="fp-title-card"
                data-lead={final.winnerIds.includes(title.playerId)}
                data-self={title.playerId === people.selfId}
                style={{ "--i": i, "--hue": people.hueFor(title.playerId) } as CSSProperties}
              >
                <span className="fp-rank num">{s?.rank}</span>
                <Avatar name={name} hue={people.hueFor(title.playerId)} />
                <span className="fp-title-body">
                  <span className="fp-title-name">{name}</span>
                  <span className="fp-title-text">{title.title}</span>
                  <RolesLine title={title} />
                </span>
                <span className="fp-score num" aria-label={t("fp.points", { n: s?.score ?? 0 })}>
                  {s?.score ?? 0}
                </span>
              </li>
            );
          })}
        </ol>
      </section>
    </div>
  );
}
