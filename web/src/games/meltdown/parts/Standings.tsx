import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import type { Standing } from "../gen/meltdown_pb";
import { useCountUp } from "./countUp";
import type { People } from "./people";

function Score({ s, animate }: { s: Standing; animate: boolean }) {
  const n = useCountUp(animate ? s.score - s.delta : s.score, s.score);
  return <span className="md-score num">{n}</span>;
}

interface Props {
  standings: Standing[];
  people: People;
  /** Count each score up from before the latest round. */
  animate?: boolean;
  /** Show every round's points under the name, for the final screen. */
  breakdown?: boolean;
}

// The leaderboard: rank, player, the latest round's gain, total. Players on the
// same score share a rank, as the server ranks them; nothing breaks a tie.
export function Standings({ standings, people, animate = false, breakdown = false }: Props) {
  const { t } = useT();
  return (
    <ol className="md-standings" role="list">
      {standings.map((s, i) => {
        const name = people.nameFor(s.playerId);
        return (
          <li
            key={s.playerId}
            className="md-standing"
            data-lead={s.rank === 1 && s.score > 0}
            data-self={s.playerId === people.selfId}
            style={{ "--i": i } as CSSProperties}
          >
            <span className="md-rank num">{s.rank}</span>
            <Avatar name={name} hue={people.hueFor(s.playerId)} />
            <span className="md-standing-name">
              {name}
              {breakdown && s.roundPoints.length > 0 && (
                <span className="md-breakdown num">
                  {s.roundPoints.map((p, r) => t("md.final.roundPoints", { n: r + 1, points: p })).join(", ")}
                </span>
              )}
            </span>
            {s.delta > 0 && <span className="md-delta num">+{s.delta}</span>}
            <Score s={s} animate={animate} />
          </li>
        );
      })}
    </ol>
  );
}
