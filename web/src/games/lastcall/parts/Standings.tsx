import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import type { Standing } from "../gen/lastcall_pb";
import { Face } from "./small";
import type { People } from "./people";

interface Props {
  standings: Standing[];
  people: People;
  /** Show how many questions each got right, on the final board. */
  correct?: boolean;
}

/** The leaderboard: everyone, richest first, each marked alive or ghost. */
export function Standings({ standings, people, correct = false }: Props) {
  const { t } = useT();
  return (
    <ol className="lc-standings" role="list">
      {standings.map((s, i) => (
        <li
          key={s.playerId}
          className="lc-standing"
          data-self={s.playerId === people.selfId}
          data-alive={s.alive}
          data-left={s.left}
          style={{ "--i": i } as CSSProperties}
        >
          <span className="lc-rank num">{s.rank}</span>
          <Face id={s.playerId} life={s.alive ? "alive" : "ghost"} people={people} />
          <span className="lc-standing-name">
            {people.nameFor(s.playerId)}
            <small>
              {s.left ? t("lc.left") : s.alive ? t("lc.alive") : t("lc.ghost")}
              {correct && ` · ${t("lc.over.correct", { n: s.correct, total: s.asked })}`}
            </small>
          </span>
          <span className="lc-money num">{people.money(s.money)}</span>
        </li>
      ))}
    </ol>
  );
}
