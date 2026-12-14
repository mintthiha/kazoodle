import { useState } from "react";
import { useAccount } from "../account";
import { useT } from "../i18n";
import { errorKey } from "../errorKey";
import type { Snapshot } from "../net/connection";

interface Props {
  snapshot: Snapshot;
  /** A code that arrived in the link (a scanned QR code), or "". It only
   * fills the field: the player still picks a name and presses Join. */
  initialCode?: string;
  onCreate: (displayName: string) => void;
  onJoin: (code: string, displayName: string) => void;
}

// First screen: optionally pick a name, then either create a room or join one
// by code. Leaving the name empty is a normal way in — the server names the
// player "Guest 2" and the round plays the same. Nothing here enforces a name,
// so the only thing standing between someone and a game is the room code.
export function JoinScreen({ snapshot, initialCode = "", onCreate, onJoin }: Props) {
  const { t } = useT();
  const { account } = useAccount();
  // Null until they type, and until then the field shows their account's name,
  // which can arrive after this screen does. Clearing the field is an answer too,
  // and means "as a guest", so it must not fill itself in again.
  const [typedName, setTypedName] = useState<string | null>(null);
  const name = typedName ?? account?.displayName ?? "";
  // A filled-in code also makes Join the primary button (see `joining`), so
  // someone arriving from a QR code sees the one button they want.
  const [code, setCode] = useState(initialCode);
  const [hint, setHint] = useState<string | null>(null);

  const trimmedName = name.trim();
  // Someone typing a code has told us which of the two doors they want, so that
  // door becomes the primary one. There is only ever one filled button.
  const joining = code.trim() !== "";

  function create() {
    setHint(null);
    onCreate(trimmedName);
  }

  function join() {
    if (!code.trim()) {
      setHint(t("join.codeRequired"));
      return;
    }
    setHint(null);
    onJoin(code.trim().toUpperCase(), trimmedName);
  }

  const key = errorKey(snapshot.lastError);
  const error = key ? t(key) : null;

  return (
    <main className="screen join">
      <h1>{t("join.heading")}</h1>

      <label className="field">
        <span>{t("join.nameLabel")}</span>
        <input
          value={name}
          onChange={(e) => setTypedName(e.target.value)}
          placeholder={t("join.namePlaceholder")}
          autoComplete="off"
          autoCapitalize="words"
          enterKeyHint="done"
        />
      </label>
      {/* Said once, under the field, rather than as a warning when they
          submit: being a guest is a choice, not a mistake. */}
      {!trimmedName && <p className="status">{t("join.nameOptional")}</p>}

      <button className={joining ? "secondary" : "primary"} onClick={create}>
        {t("join.createButton")}
      </button>

      <div className="divider">{t("join.or")}</div>

      <label className="field">
        <span>{t("join.codeLabel")}</span>
        <span className="entry-row">
          <input
            className="code-input"
            value={code}
            onChange={(e) => setCode(e.target.value)}
            placeholder={t("join.codePlaceholder")}
            autoComplete="off"
            autoCapitalize="characters"
            spellCheck={false}
            maxLength={8}
            enterKeyHint="go"
            onKeyDown={(e) => {
              if (e.key === "Enter") join();
            }}
          />
          <button className={joining ? "primary" : "secondary"} onClick={join}>
            {t("join.joinButton")}
          </button>
        </span>
      </label>

      {(hint || error) && <p className="hint">{hint ?? error}</p>}
    </main>
  );
}
