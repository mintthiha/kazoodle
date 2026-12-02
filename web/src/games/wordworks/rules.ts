import type { MessageKey } from "../../i18n";
import { Category } from "./gen/wordworks_pb";
import { decodeStartOptions, type MatchOptions } from "./messages";

/** The lobby's rules card. Lines about word credit and the team bonus only
 * appear when they are on. */
export function wordworksRules(options: string): MessageKey[] {
  const o = decodeStartOptions(options);
  const lines: MessageKey[] = ["ww.rule.warmup", "ww.rule.pool", "ww.rule.build", "ww.rule.vote", "ww.rule.points"];
  if (o.wordCredit) lines.push("ww.rule.words");
  if (o.teamBonus) lines.push("ww.rule.team");
  lines.push("ww.rule.rounds", "ww.rule.late");
  return lines;
}

/** Roughly how long a match takes, in minutes. Each round is its clocks plus
 * the fixed beats; most phases end early once everyone is in, so this counts
 * about three quarters of the full clocks. The fixed parts (intro 5s, pool
 * 5s, reveal 6s + 2s an answer, standings 8s) come from
 * server/internal/games/wordworks/rules.go. */
export function minutesFor(o: MatchOptions, players: number): number {
  const perPrompt = (o.answerSeconds + o.voteSeconds) * 0.75 + 6 + 2 * Math.max(players, 3);
  const round = 5 + o.warmupSeconds * 0.75 + 5 + o.promptsPerRound * perPrompt + 8;
  return Math.max(1, Math.round((3 * round) / 60));
}

/** Which name a round goes by, from what its prompts are about. */
export type RoundName = "interview" | "office" | "pitch";

export function roundName(category: Category): RoundName {
  switch (category) {
    case Category.OFFICE:
      return "office";
    case Category.PITCH:
      return "pitch";
    default:
      return "interview";
  }
}
