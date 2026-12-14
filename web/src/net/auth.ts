// The account endpoints (../../../schema/proto/core/auth.proto). Plain HTTP, not
// the game socket: the login lives in a cookie, and only an HTTP reply can set one.
//
// The cookie is HttpOnly, so nothing here, or anywhere in the page, can read it.
// The only way to know who is logged in is to ask the server.

import { create, fromJsonString, toJsonString } from "@bufbuild/protobuf";
import { CurrentAccountSchema, LogInSchema, SetAvatarSchema, SignUpSchema, type Account } from "./gen/auth_pb";
import { ErrorInfoSchema } from "./gen/protocol_pb";

/** How a request went. `account` is null for a guest. `code` is one of the
 * server's error codes, or "unreachable" when no answer came back at all. */
export type AuthResult = { ok: true; account: Account | null } | { ok: false; code: string };

export interface AuthClient {
  me: () => Promise<AuthResult>;
  signUp: (email: string, password: string, displayName: string) => Promise<AuthResult>;
  logIn: (email: string, password: string) => Promise<AuthResult>;
  logOut: () => Promise<AuthResult>;
  /** Changes the logged-in account's character, by its id in avatars/cast.ts. */
  setAvatar: (avatar: string) => Promise<AuthResult>;
}

/** Give up on a request after this long: on bad signal one can hang for minutes. */
const TIMEOUT_MS = 10_000;

/** A newer server may add fields that this build does not know. */
const LENIENT = { ignoreUnknownFields: true };

/** The account endpoints of the server at `origin`. Nothing here throws: every
 * failure comes back as a code. */
export function createAuthClient(origin: string, fetchFn: typeof fetch = fetch): AuthClient {
  /** Sends one request and reads its reply. */
  async function call(method: "GET" | "POST", path: string, body?: string): Promise<AuthResult> {
    let status: number;
    let text: string;
    try {
      const res = await fetchFn(`${origin}/auth/${path}`, {
        method,
        body,
        headers: body === undefined ? undefined : { "Content-Type": "application/json" },
        // Without this the browser neither sends nor stores the cookie, because
        // the server is on another origin.
        credentials: "include",
        signal: AbortSignal.timeout(TIMEOUT_MS),
      });
      status = res.status;
      text = await res.text();
    } catch {
      return { ok: false, code: "unreachable" };
    }

    try {
      if (status === 204) return { ok: true, account: null };
      if (status >= 200 && status < 300) {
        return { ok: true, account: fromJsonString(CurrentAccountSchema, text, LENIENT).account ?? null };
      }
      return { ok: false, code: fromJsonString(ErrorInfoSchema, text, LENIENT).code || "internal" };
    } catch {
      // Not our server's JSON: a proxy's error page, most likely.
      return { ok: false, code: "internal" };
    }
  }

  return {
    me: () => call("GET", "me"),
    signUp: (email, password, displayName) =>
      call("POST", "signup", toJsonString(SignUpSchema, create(SignUpSchema, { email, password, displayName }))),
    logIn: (email, password) =>
      call("POST", "login", toJsonString(LogInSchema, create(LogInSchema, { email, password }))),
    logOut: () => call("POST", "logout"),
    setAvatar: (avatar) => call("POST", "avatar", toJsonString(SetAvatarSchema, create(SetAvatarSchema, { avatar }))),
  };
}
