import type { MessageKey } from "../../i18n";

// The server's refusals of an Encore House action, as the sentence to show
// beside the control that sent it. The codes come from
// server/internal/games/encore/rules.go. Most can't happen from this client,
// which keeps to the same rules before sending; they are here for the ones it
// can't check (a tap that lands a moment after the clock) and so nothing ever
// reads as broken.
//
// already_done maps to null on purpose: it means a resend after a dropped
// connection arrived for something the server already has, which the screen
// is already showing.

const ERRORS: Record<string, MessageKey | null> = {
  "encore.too_late": "eh.error.tooLate",
  "encore.already_done": null,
  "encore.tag_empty": "eh.error.tagEmpty",
  "encore.tag_too_long": "eh.error.tooLong",
  "encore.answer_empty": "eh.error.empty",
  "encore.answer_too_long": "eh.error.tooLong",
  "encore.goodbye_empty": "eh.error.empty",
  "encore.goodbye_too_long": "eh.error.tooLong",
  "encore.own_answer": "eh.error.ownAnswer",
  "encore.own_vote": "eh.error.ownVote",
  "encore.cannot_vote": "eh.error.cannotVote",
  "encore.bad_target": "eh.error.badTarget",
  "encore.target_needed": "eh.error.targetNeeded",
  "encore.not_winner": "eh.error.generic",
  "encore.speech_empty": "eh.error.empty",
  "encore.speech_too_long": "eh.error.tooLong",
  "encore.no_more_prompts": "eh.error.noMorePrompts",
  "encore.no_such_look": "eh.error.generic",
  "encore.no_such_answer": "eh.error.generic",
  "encore.no_such_candidate": "eh.error.generic",
  "encore.no_advantage": "eh.error.generic",
  "encore.not_eliminated": "eh.error.generic",
  "encore.not_playing": "eh.error.generic",
  game_action_failed: "eh.error.generic",
};

/** The warning for a server error code, or null if there is nothing to say
 * about an Encore House action. */
export function ehErrorKey(code: string | null): MessageKey | null {
  if (!code) return null;
  return ERRORS[code] ?? null;
}
