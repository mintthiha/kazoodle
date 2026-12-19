import { useRef, useState, type FormEvent } from "react";
import { useAccount } from "../../account";
import { errorKey } from "../../errorKey";
import { useT } from "../../i18n";
import { Crowd } from "./Crowd";

/** The errors that are about one field, which is then the one to go back to. */
const EMAIL_ERRORS = ["invalid_email", "email_taken"];
const PASSWORD_ERRORS = [
  "password_too_short",
  "password_too_long",
  "invalid_credentials",
];

// Log in and sign up are one form with one field's difference, so switching keeps
// what was already typed. The server checks everything; repeating its rules here
// would be a second copy to keep in step.
export function AccountForm() {
  const { logIn, signUp } = useAccount();
  const { t } = useT();
  const [joining, setJoining] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [shown, setShown] = useState(false);
  /** Whether the password box has the caret, so the crowd can look away. */
  const [typingPassword, setTypingPassword] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const emailRef = useRef<HTMLInputElement>(null);
  const passwordRef = useRef<HTMLInputElement>(null);

  async function submit(e: FormEvent) {
    e.preventDefault(); // or the browser reloads the page
    if (busy) return;
    setError(null);
    setBusy(true);
    const res = await (joining
      ? signUp(email, password, name)
      : logIn(email, password));
    // On success this form is replaced by the account, so there is nothing to do.
    if (res.ok) return;
    setBusy(false);
    setError(res.code);
    if (EMAIL_ERRORS.includes(res.code)) emailRef.current?.focus();
    if (PASSWORD_ERRORS.includes(res.code)) passwordRef.current?.focus();
  }

  function switchMode() {
    setJoining(!joining);
    setError(null);
  }

  const key = errorKey(error);

  return (
    <main className="ac-main">
      {/* Once the password is showing anyway there is nothing to look away from. */}
      <Crowd hiding={typingPassword && !shown} />

      <div className="ac-card">
        <h1>{t(joining ? "account.signupTitle" : "account.loginTitle")}</h1>
        <p className="ac-why">{t("account.why")}</p>

        {/* noValidate: the browser's own bubbles speak the browser's language, not
          the one picked in the app. */}
        <form className="account-form" onSubmit={submit} noValidate>
          <div className="field">
            <span>
              <label htmlFor="account-email">{t("account.email")}</label>
            </span>
            <input
              id="account-email"
              ref={emailRef}
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              autoComplete="email"
              aria-invalid={error !== null && EMAIL_ERRORS.includes(error)}
              aria-describedby={key ? "account-error" : undefined}
            />
          </div>

          <div className="field">
            <span>
              <label htmlFor="account-password">{t("account.password")}</label>
            </span>
            <div className="entry-row">
              <input
                id="account-password"
                ref={passwordRef}
                type={shown ? "text" : "password"}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                onFocus={() => setTypingPassword(true)}
                onBlur={() => setTypingPassword(false)}
                // Tells a password manager whether to fill one in or suggest one.
                autoComplete={joining ? "new-password" : "current-password"}
                autoCapitalize="none"
                spellCheck={false}
                aria-invalid={error !== null && PASSWORD_ERRORS.includes(error)}
                aria-describedby={
                  key
                    ? "account-error"
                    : joining
                      ? "account-password-rule"
                      : undefined
                }
              />
              <button
                type="button"
                className="secondary"
                aria-label={t(
                  shown ? "account.hidePassword" : "account.showPassword",
                )}
                onClick={() => setShown(!shown)}
              >
                {t(shown ? "account.hide" : "account.show")}
              </button>
            </div>
            {joining && (
              <p className="field-note" id="account-password-rule">
                {t("account.passwordRule")}
              </p>
            )}
          </div>

          {joining && (
            <div className="field">
              <span>
                <label htmlFor="account-name">{t("account.name")}</label>
              </span>
              <input
                id="account-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={t("join.namePlaceholder")}
                maxLength={24} // the server cuts it here anyway
                autoComplete="nickname"
                autoCapitalize="words"
                aria-describedby="account-name-rule"
              />
              <p className="field-note" id="account-name-rule">
                {t("account.nameRule")}
              </p>
            </div>
          )}

          {key && (
            <p className="hint" id="account-error" role="alert">
              {t(key)}
            </p>
          )}

          <button type="submit" className="primary" disabled={busy}>
            {busy
              ? t(joining ? "account.signingUp" : "account.loggingIn")
              : t(joining ? "account.signup" : "account.login")}
          </button>
        </form>
      </div>

      <button className="account-switch" onClick={switchMode}>
        {t(joining ? "account.toLogin" : "account.toSignup")}
      </button>
    </main>
  );
}
