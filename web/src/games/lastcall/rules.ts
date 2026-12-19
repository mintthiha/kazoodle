import type { MessageKey } from "../../i18n";
import { Challenge } from "./gen/lastcall_pb";
import type { MatchOptions } from "./messages";

/** The lobby's rules card. */
export function lastcallRules(): MessageKey[] {
  return ["lc.rule.question", "lc.rule.floor", "lc.rule.ghost", "lc.rule.safe", "lc.rule.escape", "lc.rule.win", "lc.rule.late"];
}

/** Which strings a challenge goes by: "lc.ch.<name>", "lc.how.<name>". */
export type ChallengeName = "poison" | "memory" | "scramble" | "sums" | "sketch" | "greed" | "betray" | "quip";

const NAMES: Record<number, ChallengeName> = {
  [Challenge.POISON]: "poison",
  [Challenge.MEMORY]: "memory",
  [Challenge.SCRAMBLE]: "scramble",
  [Challenge.SUMS]: "sums",
  [Challenge.SKETCH]: "sketch",
  [Challenge.GREED]: "greed",
  [Challenge.BETRAY]: "betray",
  [Challenge.QUIP]: "quip",
};

export function challengeName(c: Challenge): ChallengeName {
  return NAMES[c] ?? "poison";
}

/** Roughly how long a match takes, in minutes. A round is the question (most
 * of its clock), its reveal (8s), a trip to the Killing Floor (about 45s) and
 * the leaderboard (6s); matches tend to stop a little short of the most
 * rounds. The Escape is about eight turns of 20 seconds. The fixed parts come
 * from server/internal/games/lastcall/rules.go. */
export function minutesFor(o: MatchOptions): number {
  const round = o.questionSeconds * 0.75 + 8 + 45 + 6;
  return Math.round((0.85 * o.maxRounds * round + 8 * 20 + 20) / 60);
}

/** How many of a turn's options a runner judges: the one with a body fewer, to
 * pay for the head start. */
export const BODY_OPTIONS = 2;
