import type { MessageKey } from "../../i18n";

// The server's refusals of a WordWorks action, as the sentence to show beside
// the control that sent it. The codes come from
// server/internal/games/wordworks/rules.go. Most can't happen from this
// client, which checks the same rules before sending; they are here for the
// ones it can't check (a submission that lands a moment after the clock, a
// pause that arrives as the button is pressed) and so nothing ever reads as
// broken.
//
// already_done and already_voted map to null on purpose: they mean a resend
// after a dropped connection arrived for something the server already has,
// which the screen is already showing.

const ERRORS: Record<string, MessageKey | null> = {
  "wordworks.too_late": "ww.error.tooLate",
  "wordworks.paused": "ww.error.paused",
  "wordworks.text_empty": "ww.error.empty",
  "wordworks.text_too_long": "ww.error.tooLong",
  "wordworks.too_few_words": "ww.error.tooFewWords",
  "wordworks.too_many_words": "ww.error.tooManyWords",
  "wordworks.too_few_tiles": "ww.error.tooFewTiles",
  "wordworks.too_many_tiles": "ww.error.tooManyTiles",
  "wordworks.too_many_helpers": "ww.error.tooManyHelpers",
  "wordworks.only_helpers": "ww.error.onlyHelpers",
  "wordworks.tile_spent": "ww.error.spent",
  "wordworks.own_answer": "ww.error.ownAnswer",
  "wordworks.already_done": null,
  "wordworks.already_voted": null,
  "wordworks.duplicate_tile": "ww.error.generic",
  "wordworks.not_your_tile": "ww.error.generic",
  "wordworks.no_such_prompt": "ww.error.generic",
  "wordworks.no_such_answer": "ww.error.generic",
  "wordworks.cannot_vote": "ww.error.generic",
  "wordworks.not_playing": "ww.error.generic",
  game_action_failed: "ww.error.generic",
};

/** The warning for a server error code, or null if there is nothing to say
 * about a WordWorks action. */
export function wwErrorKey(code: string | null): MessageKey | null {
  if (!code) return null;
  return ERRORS[code] ?? null;
}
