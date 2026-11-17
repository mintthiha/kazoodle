import type { MessageKey } from "../../i18n";

// The server's refusals of a Friendprint action, as the sentence to show
// beside the control that sent it. The codes come from
// server/internal/games/friendprint/rules.go. Most can't happen from this
// client, which keeps to the same rules before sending; they are here for the
// ones it can't check (a tap that lands a moment after the clock) and so
// nothing ever reads as broken.
//
// already_done maps to null on purpose: it means a resend after a dropped
// connection arrived for something the server already has, which the screen
// is already showing.

const ERRORS: Record<string, MessageKey | null> = {
  "friendprint.too_late": "fp.error.tooLate",
  "friendprint.ballot_incomplete": "fp.error.incomplete",
  "friendprint.ballot_locked": null,
  "friendprint.already_done": null,
  "friendprint.unknown_role": "fp.error.ballot",
  "friendprint.unknown_player": "fp.error.ballot",
  "friendprint.duplicate_player": "fp.error.ballot",
  "friendprint.one_word": "fp.error.oneWord",
  "friendprint.word_empty": "fp.error.wordEmpty",
  "friendprint.word_too_long": "fp.error.wordTooLong",
  "friendprint.own_vote": "fp.error.ownVote",
  "friendprint.no_such_theme": "fp.error.generic",
  "friendprint.no_such_candidate": "fp.error.generic",
  "friendprint.not_candidate": "fp.error.generic",
  "friendprint.cannot_vote": "fp.error.generic",
  "friendprint.not_playing": "fp.error.generic",
  game_action_failed: "fp.error.generic",
};

/** The warning for a server error code, or null if there is nothing to say
 * about a Friendprint action. */
export function fpErrorKey(code: string | null): MessageKey | null {
  if (!code) return null;
  return ERRORS[code] ?? null;
}
