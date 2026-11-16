import type { MessageKey } from "../../i18n";

// The server's refusals of a Shirt Showdown action, as the sentence to show
// beside the control that sent it. The codes come from
// server/internal/games/shirts/rules.go. Most can't happen from this client,
// which checks the same rules before sending; they are here for the ones it
// can't check (a submission that lands a moment after the clock) and so
// nothing ever reads as broken.

const ERRORS: Record<string, MessageKey> = {
  "shirts.too_late": "ss.error.tooLate",
  "shirts.drawing_empty": "ss.error.drawingEmpty",
  "shirts.drawing_too_big": "ss.error.drawingTooBig",
  "shirts.slogan_too_long": "ss.error.sloganTooLong",
  "shirts.slogan_empty": "ss.error.generic",
  "shirts.too_many_slogans": "ss.error.generic",
  "shirts.too_few_slogans": "ss.error.tooFewSlogans",
  "shirts.wrong_index": "ss.error.generic",
  "shirts.already_done": "ss.error.generic",
  "shirts.drawing_bad": "ss.error.generic",
  "shirts.not_in_hand": "ss.error.generic",
  "shirts.layout_bad": "ss.error.generic",
  "shirts.already_voted": "ss.error.generic",
  "shirts.no_such_shirt": "ss.error.generic",
  "shirts.cannot_vote": "ss.error.generic",
  game_action_failed: "ss.error.generic",
};

/** The warning for a server error code, or null if the code is not about a
 * Shirt Showdown action. */
export function ssErrorKey(code: string | null): MessageKey | null {
  if (!code) return null;
  return ERRORS[code] ?? null;
}
