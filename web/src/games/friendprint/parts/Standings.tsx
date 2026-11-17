import type { CSSProperties } from "react";
import { Avatar } from "../../../players/Avatar";
import type { Standing } from "../gen/friendprint_pb";
import type { People } from "./people";

interface Props {
  standings: Standing[];
  people: People;
}

// The leaderboard: rank, player, the round's gain, total. Players on the same
// score share a rank, as the server ranks them; nothing breaks a tie.
export function Standings({ standings, people }: Props) {
  return (
    <ol className="fp-standings" role="list">
      {standings.map((s, i) => {
        const name = people.nameFor(s.playerId);
        return (
          <li
            key={s.playerId}
            className="fp-standing"
            data-lead={s.rank === 1 && s.score > 0}
            data-self={s.playerId === people.selfId}
            style={{ "--i": i } as CSSProperties}
          >
            <span className="fp-rank num">{s.rank}</span>
            <Avatar name={name} hue={people.hueFor(s.playerId)} />
            <span className="fp-standing-name">{name}</span>
            {s.delta > 0 && <span className="fp-delta num">+{s.delta}</span>}
            <span className="fp-score num">{s.score}</span>
          </li>
        );
      })}
    </ol>
  );
}
