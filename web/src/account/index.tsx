// Who this browser is logged in as, for the whole app. A provider and its hook
// belong together, so this file exports both, as ../i18n does.
/* eslint-disable react-refresh/only-export-components */

import { createContext, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { createAuthClient, type AuthClient, type AuthResult } from "../net/auth";
import type { Account } from "../net/gen/auth_pb";
import { httpOrigin, wsUrl } from "../net/serverUrl";

interface AccountContextValue {
  /** The logged-in account, null for a guest, undefined until the server has
   * answered for the first time. */
  account: Account | null | undefined;
  signUp: AuthClient["signUp"];
  logIn: AuthClient["logIn"];
  logOut: AuthClient["logOut"];
  setAvatar: AuthClient["setAvatar"];
}

const AccountContext = createContext<AccountContextValue | null>(null);

/** Asks the server who is logged in, and keeps the answer up to date. */
export function AccountProvider({ children }: { children: ReactNode }) {
  const [client] = useState(() => createAuthClient(httpOrigin(wsUrl())));
  const [account, setAccount] = useState<Account | null | undefined>(undefined);
  // Counts logins and logouts, so that a slow "who am I?" sent before one of
  // them cannot arrive after it and undo it.
  const changes = useRef(0);

  useEffect(() => {
    async function check() {
      const before = changes.current;
      const res = await client.me();
      if (changes.current !== before) return;
      if (res.ok) setAccount(res.account);
      // No answer: carry on as a guest, or as whoever was already logged in.
      else setAccount((known) => known ?? null);
    }
    void check();
    // Someone who opened the app with no signal is asked about again once there
    // is some.
    window.addEventListener("online", check);
    return () => window.removeEventListener("online", check);
  }, [client]);

  const value = useMemo<AccountContextValue>(() => {
    /** Applies a login, logout or change that worked, and passes the result on. */
    async function apply(request: Promise<AuthResult>): Promise<AuthResult> {
      const res = await request;
      if (res.ok) {
        changes.current++;
        setAccount(res.account);
      }
      return res;
    }
    return {
      account,
      signUp: (email, password, name) => apply(client.signUp(email, password, name)),
      logIn: (email, password) => apply(client.logIn(email, password)),
      logOut: () => apply(client.logOut()),
      setAvatar: (avatar) => apply(client.setAvatar(avatar)),
    };
  }, [account, client]);

  return <AccountContext.Provider value={value}>{children}</AccountContext.Provider>;
}

/** The current account, and the ways to change it. */
export function useAccount(): AccountContextValue {
  const ctx = useContext(AccountContext);
  if (ctx === null) throw new Error("useAccount must be used within <AccountProvider>");
  return ctx;
}
