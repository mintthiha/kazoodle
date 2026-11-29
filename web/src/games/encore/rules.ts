import type { MessageKey } from "../../i18n";
import { Advantage, RoundKind } from "./gen/encore_pb";
import type { SeasonOptions } from "./messages";

/** The lobby's rules card. */
export function encoreRules(): MessageKey[] {
  return ["eh.rule.cast", "eh.rule.write", "eh.rule.advantage", "eh.rule.elim", "eh.rule.secret", "eh.rule.finale", "eh.rule.screen"];
}

/** How long each round's writing runs at the standard pace, in seconds, in
 * season order. The numbers come from server/internal/games/encore/rules.go. */
const WRITE_SECONDS = [60, 60, 40, 75, 60];

/** Roughly how long a season takes, in minutes.
 *
 * Casting (45s) and the cast reveal (4s + 1s each), then five rounds of: the
 * intro (7s), writing, the answers (3s + 2.5s each), the vote (25s), the
 * result (12s), an advantage to aim (20s, about half the time), the
 * elimination vote (25s), its result (10s), the goodbye (20s) and the
 * re-entry (12s). Then the finale vote (30s). Phases that wait on people end
 * early once everyone is in: writing counts for 90% of its clock, the votes
 * and casting for about 70%. */
export function minutesFor(o: SeasonOptions, players: number): number {
  const n = Math.max(players, 4);
  const writing = WRITE_SECONDS.reduce((a, b) => a + b, 0) * (o.pace / 100) * 0.9;
  const casting = 45 * 0.7 + 4 + n;
  const perRound = 7 + (3 + 2.5 * n) + 25 * 0.7 + 12 + 10 + 25 * 0.7 + 10 + 15 + 12;
  const finale = 30 * 0.7;
  return Math.max(1, Math.round((casting + writing + 5 * perRound + finale) / 60));
}

/** The i18n keys for a round's title and its one-line rule. */
export function roundKeys(kind: RoundKind): { title: MessageKey; rule: MessageKey } {
  switch (kind) {
    case RoundKind.CONNECTIONS:
      return { title: "eh.round.connections", rule: "eh.round.connections.rule" };
    case RoundKind.ANONYMOUS:
      return { title: "eh.round.anonymous", rule: "eh.round.anonymous.rule" };
    case RoundKind.ACCUSATION:
      return { title: "eh.round.accusation", rule: "eh.round.accusation.rule" };
    case RoundKind.FINALE:
      return { title: "eh.round.finale", rule: "eh.round.finale.rule" };
    default:
      return { title: "eh.round.premiere", rule: "eh.round.premiere.rule" };
  }
}

/** The i18n keys for an advantage: its name, what it does in one sentence,
 * the line announcing it was played ("{name}" on "{target}"), and the prompt
 * its holder picks a target under. */
export function advantageKeys(a: Advantage): { name: MessageKey; help: MessageKey; played: MessageKey; pick: MessageKey } {
  switch (a) {
    case Advantage.BODYGUARD:
      return { name: "eh.adv.bodyguard", help: "eh.adv.bodyguard.help", played: "eh.adv.bodyguard.played", pick: "eh.adv.bodyguard.pick" };
    case Advantage.POINT_SWAP:
      return { name: "eh.adv.swap", help: "eh.adv.swap.help", played: "eh.adv.swap.played", pick: "eh.adv.swap.pick" };
    case Advantage.VOTE_CANCEL:
      return { name: "eh.adv.cancel", help: "eh.adv.cancel.help", played: "eh.adv.cancel.played", pick: "eh.adv.cancel.pick" };
    case Advantage.BONUS:
      return { name: "eh.adv.bonus", help: "eh.adv.bonus.help", played: "eh.adv.bonus.played", pick: "eh.adv.bonus.pick" };
    case Advantage.VOTE_BLOCK:
      return { name: "eh.adv.block", help: "eh.adv.block.help", played: "eh.adv.block.played", pick: "eh.adv.block.pick" };
    case Advantage.NOMINATION:
      return { name: "eh.adv.nominate", help: "eh.adv.nominate.help", played: "eh.adv.nominate.played", pick: "eh.adv.nominate.pick" };
    case Advantage.DOUBLE_VOTE:
      // Plays itself, like the House Shield, so it has no target to pick.
      return { name: "eh.adv.double", help: "eh.adv.double.help", played: "eh.adv.double.played", pick: "eh.adv.double.help" };
    default:
      return { name: "eh.adv.immunity", help: "eh.adv.immunity.help", played: "eh.adv.immunity.played", pick: "eh.adv.immunity.help" };
  }
}
