import { useState } from "react";
import { useAccount } from "../../account";
import { errorKey } from "../../errorKey";
import { useT } from "../../i18n";
import type { Account } from "../../net/gen/auth_pb";

interface Props {
  account: Account;
  onExit: () => void;
}

// Logged in: your name on a slip of paper, the way the games write things down.
export function AccountDetails({ account, onExit }: Props) {
  const { logOut } = useAccount();
  const { t } = useT();
  const [error, setError] = useState<string | null>(null);

  async function leave() {
    setError(null);
    const res = await logOut();
    // On success this screen is replaced by the form, so there is nothing to do.
    if (!res.ok) setError(res.code);
  }

  const key = errorKey(error);

  return (
    <main className="screen">
      <h1>{t("account.loggedIn")}</h1>
      <div className="name-slip">
        {account.displayName && <p className="name-slip-name">{account.displayName}</p>}
        <p className="name-slip-email">{account.email}</p>
      </div>
      <button className="primary" onClick={onExit}>
        {t("account.pickGame")}
      </button>
      <button className="danger" onClick={leave}>
        {t("account.logout")}
      </button>
      {key && (
        <p className="hint" role="alert">
          {t(key)}
        </p>
      )}
    </main>
  );
}
