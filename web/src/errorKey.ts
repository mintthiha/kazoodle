import type { MessageKey } from "./i18n";

// Every error code the server can send, mapped to the sentence the player
// reads. The server sends a code and an English message; only the code is
// used, because the server does not know which language this player reads.
//
// Codes live in server/internal/ws/conn.go and server/internal/authhttp/handler.go,
// except "unreachable", which is ours (net/auth.ts). A code with no entry here falls
// back to the generic line — wrong-but-honest beats a raw code on screen.
const ERRORS: Record<string, MessageKey> = {
  room_not_found: "error.room_not_found",
  not_host: "error.not_host",
  game_in_progress: "error.game_in_progress",
  unknown_game: "error.unknown_game",
  start_failed: "error.start_failed",
  already_in_room: "error.already_in_room",
  not_in_room: "error.not_in_room",
  session_expired: "error.session_expired",
  session_replaced: "error.session_replaced",
  kicked: "error.kicked",
  player_not_found: "error.player_not_found",
  kick_self: "error.kick_self",
  invalid_email: "error.invalid_email",
  password_too_short: "error.password_too_short",
  password_too_long: "error.password_too_long",
  email_taken: "error.email_taken",
  invalid_credentials: "error.invalid_credentials",
  too_many_attempts: "error.too_many_attempts",
  not_logged_in: "error.not_logged_in",
  unreachable: "error.unreachable",
};

/** The message key for a server error code, or null when there is no error.
 *
 * Unknown codes resolve to the generic line rather than null: an error the
 * player cannot be told about is how a button comes to look broken, which is
 * a bug this app has already shipped once. */
export function errorKey(code: string | null): MessageKey | null {
  if (!code) return null;
  return ERRORS[code] ?? "error.generic";
}
