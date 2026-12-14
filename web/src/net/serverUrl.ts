// Where the session server is. One setting covers both of its doors: the game
// socket and the account endpoints live on the same server.

/** The session server's WebSocket URL. */
export function wsUrl(): string {
  if (import.meta.env.VITE_WS_URL) return import.meta.env.VITE_WS_URL;
  // Dev default: Vite on :5173, Go server on :8080, same host.
  const proto = location.protocol === "https:" ? "wss:" : "ws:";
  return `${proto}//${location.hostname}:8080/ws`;
}

/** The HTTP address of the server behind a WebSocket URL:
 * "wss://play.example/ws" becomes "https://play.example". */
export function httpOrigin(ws: string): string {
  return new URL(ws.replace(/^ws/, "http")).origin;
}
