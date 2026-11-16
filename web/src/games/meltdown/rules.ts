import type { MessageKey } from "../../i18n";
import { decodeStartOptions, type MatchOptions } from "./messages";

/** The lobby's rules card. The picture round only gets a line when it is on. */
export function meltdownRules(options: string): MessageKey[] {
  const o = decodeStartOptions(options);
  return [
    "md.rule.answer",
    "md.rule.twist",
    "md.rule.vote",
    "md.rule.points",
    o.pictureRound ? "md.rule.picture" : "md.rule.double",
    "md.rule.screen",
  ];
}

/** Roughly how long a match takes, in minutes. Each round is its clocks plus
 * the shuffle, reveal and leaderboard; most phases end early once everyone is
 * in, so this counts about three quarters of the full clocks. The fixed parts
 * (intro 5s, shuffle 4s, reveal 6s + 3s a post, leaderboard 8s) come from
 * server/internal/games/meltdown/rules.go. */
export function minutesFor(o: MatchOptions, players: number): number {
  const fixed = 5 + 4 + 6 + 3 * Math.max(players, 3) + 8;
  const round = (o.answerSeconds + o.twistSeconds + o.voteSeconds) * 0.75 + fixed;
  return Math.max(1, Math.round((o.rounds * round) / 60));
}
