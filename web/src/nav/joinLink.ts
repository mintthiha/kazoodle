// The link a QR code carries: a game's page with the room code already in it,
// so a scanning phone lands on the join screen with the code filled in. Pure
// functions only, like ./route, so both directions are testable without a
// browser.

/** The query parameter that carries a room code. */
const CODE_PARAM = "code";

/** Same cap as the join screen's code field. */
const MAX_CODE_LEN = 8;

/** joinLink is the full URL a phone opens to join `code` in `gameId`. `origin`
 * is the page's own (`window.location.origin`): a phone that scans the code
 * reaches the same server the host did. */
export function joinLink(origin: string, gameId: string, code: string): string {
  const url = new URL(`/${gameId}`, origin);
  url.searchParams.set(CODE_PARAM, code);
  return url.toString();
}

/** codeFromSearch reads a room code back out of a query string such as
 * `?code=abcd`. It is upper-cased and stripped to letters and digits, the way
 * the join field treats typing; anything else in the link is ignored. A link
 * without a usable code gives "", which the join screen shows as an empty
 * field. */
export function codeFromSearch(search: string): string {
  const raw = new URLSearchParams(search).get(CODE_PARAM) ?? "";
  return raw
    .toUpperCase()
    .replace(/[^A-Z0-9]/g, "")
    .slice(0, MAX_CODE_LEN);
}
