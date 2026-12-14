import { useAccount } from "../../account";
import { AvatarIcon } from "../../avatars/AvatarIcon";
import { characterFor } from "../../avatars/cast";
import { useT } from "../../i18n";

// The hub's way to the account page. On a phone there is only room for the mark,
// so the words are hidden there and the label carries them.
export function AccountButton({ onClick }: { onClick: () => void }) {
  const { account } = useAccount();
  const { t } = useT();

  const name = account?.displayName || t("account.nav");
  const character = characterFor(account?.avatar ?? "");
  const label = account ? name : t("account.login");

  return (
    // Invisible until the server has answered, so someone who is logged in never
    // sees "Log in" flash past. It keeps its place, so nothing moves.
    <button
      className="hs-account"
      data-loading={account === undefined || undefined}
      aria-label={account ? `${t("account.nav")}: ${name}` : label}
      onClick={onClick}
      data-rise="2"
    >
      {character ? (
        <AvatarIcon character={character} />
      ) : account ? (
        <span className="hs-account-mark" aria-hidden="true">
          {[...name][0].toUpperCase()}
        </span>
      ) : (
        <svg viewBox="0 0 28 28" aria-hidden="true">
          <path d="M14 14a5 5 0 1 0 0-10 5 5 0 0 0 0 10z M4.5 24c1-4.6 4.8-7 9.5-7s8.5 2.4 9.5 7" />
        </svg>
      )}
      <span className="hs-account-label">{label}</span>
    </button>
  );
}
