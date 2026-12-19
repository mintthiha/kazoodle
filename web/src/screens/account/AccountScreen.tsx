import { useAccount } from "../../account";
import { useT } from "../../i18n";
import { BackNav } from "../BackNav";
import { AccountForm } from "./AccountForm";
import { AccountDetails } from "./AccountDetails";
import "./account.css";

// The account page: the way in for a guest, and who you are once you are in.
// Nothing sends anyone here. An account is optional, so it is only ever reached
// from the hub's own button.
export function AccountScreen({ onExit }: { onExit: () => void }) {
  const { account } = useAccount();
  const { t } = useT();

  // It brings its own way back, which depends on what it is showing.
  if (account) return <AccountDetails account={account} onExit={onExit} />;

  // The way in shares the profile's flood of colour, so while the server is
  // still answering the screen is already the right colour, not a black flash.
  return (
    <>
      <div className="ac-backdrop" />
      <div className="ac-screen">
        <BackNav onExit={onExit} />
        {account === undefined ? (
          <main className="ac-main">
            <p className="ac-checking">{t("account.checking")}</p>
          </main>
        ) : (
          <AccountForm />
        )}
      </div>
    </>
  );
}
