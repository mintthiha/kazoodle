import type { MessageKey } from "../../i18n";
import type { MatchOptions } from "./messages";

/** The lobby's rules card. */
export function friendprintRules(): MessageKey[] {
  return ["fp.rule.theme", "fp.rule.assign", "fp.rule.reveal", "fp.rule.tie", "fp.rule.title", "fp.rule.screen"];
}

/** How long everyone gets to match the roles, in seconds: the server's
 * 30 seconds plus the pace for every role, and there is a role per player.
 * The numbers come from server/internal/games/friendprint/rules.go. */
export function matchingSeconds(o: MatchOptions, players: number): number {
  return 30 + o.secondsPerRole * players;
}

/** Roughly how long a match takes, in minutes.
 *
 * A round is the theme vote (20s), the role card (6s + 1s a role), the
 * matching, a reveal for every role (8s), the recap (6s + 1s a role) and the
 * scores (8s). Voting and matching end early once everyone is in, so they
 * count for about two thirds of their clocks. Tie-breaks are the unknown: this
 * allows one for every three roles at about 40 seconds each. */
export function minutesFor(o: MatchOptions, players: number): number {
  const n = Math.max(players, 3);
  const waiting = (20 + matchingSeconds(o, n)) * 0.66;
  const showing = 6 + n + 8 * n + 6 + n + 8;
  const tieBreaks = (n / 3) * 40;
  return Math.max(1, Math.round((o.rounds * (waiting + showing + tieBreaks)) / 60));
}
