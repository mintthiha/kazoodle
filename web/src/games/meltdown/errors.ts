import type { MessageKey } from "../../i18n";

// The server's refusals of an Internet Meltdown action, as the sentence to show
// beside the control that sent it. The codes come from
// server/internal/games/meltdown/rules.go. Most can't happen from this client,
// which checks the same rules before sending; they are here for the ones it
// can't check (a submission that lands a moment after the clock) and so
// nothing ever reads as broken.
//
// already_done and already_voted map to null on purpose: they mean a resend
// after a dropped connection arrived for something the server already has,
// which the screen is already showing.

const ERRORS: Record<string, MessageKey | null> = {
  "meltdown.too_late": "md.error.tooLate",
  "meltdown.text_empty": "md.error.empty",
  "meltdown.text_too_long": "md.error.tooLong",
  "meltdown.own_post": "md.error.ownPost",
  "meltdown.already_done": null,
  "meltdown.already_voted": null,
  "meltdown.not_offered": "md.error.generic",
  "meltdown.no_task": "md.error.generic",
  "meltdown.no_such_post": "md.error.generic",
  "meltdown.cannot_vote": "md.error.generic",
  "meltdown.not_playing": "md.error.generic",
  game_action_failed: "md.error.generic",
};

/** The warning for a server error code, or null if there is nothing to say
 * about an Internet Meltdown action. */
export function mdErrorKey(code: string | null): MessageKey | null {
  if (!code) return null;
  return ERRORS[code] ?? null;
}
