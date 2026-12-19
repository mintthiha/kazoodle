import type { MessageKey } from "../../i18n";

// The server's refusals of a Last Call action, as the sentence to show beside
// the control that sent it. The codes come from
// server/internal/games/lastcall/rules.go. Most can't happen from this client,
// which checks the same rules before sending; they are here for the ones it
// can't check (an answer that lands a moment after the clock) and so nothing
// ever reads as broken.
//
// already_done maps to null on purpose: it means a resend after a dropped
// connection arrived for something the server already has, which the screen is
// already showing. So does locked: the sum buttons are already greyed out.

const ERRORS: Record<string, MessageKey | null> = {
  "lastcall.too_late": "lc.error.tooLate",
  "lastcall.paused": "lc.error.paused",
  "lastcall.bad_letters": "lc.error.letters",
  "lastcall.text_empty": "lc.error.empty",
  "lastcall.text_too_long": "lc.error.tooLong",
  "lastcall.drawing_empty": "lc.error.drawingEmpty",
  "lastcall.drawing_too_big": "lc.error.drawingTooBig",
  "lastcall.own_entry": "lc.error.ownEntry",
  "lastcall.already_done": null,
  "lastcall.locked": null,
  "lastcall.not_yours": "lc.error.generic",
  "lastcall.bad_move": "lc.error.generic",
  "lastcall.not_playing": "lc.error.generic",
  game_action_failed: "lc.error.generic",
};

/** The warning for a server error code, or null if there is nothing to say
 * about a Last Call action. */
export function lcErrorKey(code: string | null): MessageKey | null {
  if (!code) return null;
  return ERRORS[code] ?? null;
}
