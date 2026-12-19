import { type CSSProperties, useEffect, useRef, useState } from "react";
import { useAccount } from "../../account";
import { AvatarIcon } from "../../avatars/AvatarIcon";
import { CAST, characterFor } from "../../avatars/cast";
import { BRAND } from "../../brand";
import { errorKey } from "../../errorKey";
import { useT } from "../../i18n";
import { useReducedMotion } from "../../motion";
import type { Account } from "../../net/gen/auth_pb";
import { BackNav } from "../BackNav";
import { AvatarPicker } from "./AvatarPicker";
import { wordLines } from "./ring";
import { useRing } from "./useRing";
import "./stage.css";

interface Props {
  account: Account;
  onExit: () => void;
}

/** Behind the group photo, before anyone has been picked. */
const NOBODY_COLOUR = "#c9b8ff";

// Logged in: your character cheering in front of your name. Choosing one happens
// on the same stage, because the fun of it is the cast running on and off.
export function AccountDetails({ account, onExit }: Props) {
  const { logOut, setAvatar } = useAccount();
  const { t } = useT();
  const [choosing, setChoosing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  /** The pick being saved. It is shown at once, as if it had worked already. */
  const [saving, setSaving] = useState<string | null>(null);

  const mine = characterFor(saving ?? account.avatar);
  const formation = choosing ? "ring" : mine ? "solo" : "photo";
  const ring = useRing({
    count: CAST.length,
    start: mine ? CAST.indexOf(mine) : 0,
    formation,
    reducedMotion: useReducedMotion(),
    onTapFront: () => void pick(),
  });
  const front = CAST[ring.active];
  const colour = (choosing ? front : mine)?.colour ?? NOBODY_COLOUR;

  async function pick() {
    setError(null);
    setSaving(front.id);
    setChoosing(false);
    const res = await setAvatar(front.id);
    setSaving(null);
    if (res.ok) return;
    setError(res.code);
    setChoosing(true); // back to where they can try again
  }

  function choose() {
    setError(null);
    if (mine) ring.goTo(CAST.indexOf(mine));
    setChoosing(true);
  }

  function stopChoosing() {
    setError(null);
    setChoosing(false);
  }

  async function leave() {
    setError(null);
    const res = await logOut();
    // On success this screen is replaced by the form, so there is nothing to do.
    if (!res.ok) setError(res.code);
  }

  // Someone with a character only needs the other pictures once they open the ring.
  const [castNeeded, setCastNeeded] = useState(false);
  if (formation !== "solo" && !castNeeded) setCastNeeded(true);

  // Fetch the cheer while they are still deciding, so that it is there at once.
  useEffect(() => {
    if (choosing) new Image().src = front.cheer;
  }, [choosing, front]);

  // The button that was just pressed has gone, so a keyboard or screen reader
  // needs somewhere to carry on from.
  const heading = useRef<HTMLHeadingElement>(null);
  const wasChoosing = useRef(choosing);
  useEffect(() => {
    if (wasChoosing.current !== choosing)
      heading.current?.focus({ preventScroll: true });
    wasChoosing.current = choosing;
  }, [choosing]);

  const key = errorKey(error);
  const problem = key && (
    <p className="av-error" role="alert">
      {t(key)}
    </p>
  );
  const word = choosing
    ? t(front.nameKey)
    : account.displayName || (mine ? t(mine.nameKey) : BRAND.name);
  const chooseButton = (
    <button
      className={mine ? "av-second" : "av-main"}
      onClick={choose}
      disabled={saving !== null}
    >
      {t(mine ? "account.changeAvatar" : "account.chooseAvatar")}
    </button>
  );
  const lines = wordLines(word);
  const longest = Math.max(...lines.map((l) => [...l].length));

  return (
    <>
      <div className="av-backdrop" style={{ backgroundColor: colour }} />
      <main
        className="av-screen"
        style={{ "--stage": colour } as CSSProperties}
      >
        {choosing ? (
          <BackNav label={t("account.backToProfile")} onExit={stopChoosing} />
        ) : (
          <BackNav onExit={onExit} />
        )}
        <h1 ref={heading} tabIndex={-1}>
          {t(choosing ? "account.chooseAvatar" : "account.loggedIn")}
        </h1>

        {/* A picture of what the words below say, so a screen reader skips it. */}
        <div
          className="av-floor"
          data-formation={formation}
          ref={ring.floorRef}
          onPointerDown={ring.onPointerDown}
          aria-hidden="true"
        >
          <p
            className="av-word"
            key={word}
            style={
              {
                "--chars": Math.max(longest, 4),
                "--lines": lines.length,
              } as CSSProperties
            }
          >
            {lines.map((l, i) => (
              <span key={i}>{l}</span>
            ))}
          </p>
          {CAST.map((c, i) => (
            <div className="av-figure" key={c.id} ref={ring.figureRef(i)}>
              {castNeeded && <img src={c.offer} alt="" draggable={false} />}
            </div>
          ))}
          {mine && !choosing && (
            <div className="av-figure av-cheer" key={mine.id}>
              <img src={mine.cheer} alt="" draggable={false} />
            </div>
          )}
        </div>

        {choosing ? (
          <AvatarPicker
            active={ring.active}
            goTo={ring.goTo}
            step={ring.step}
            onPick={pick}
          >
            {problem}
          </AvatarPicker>
        ) : (
          <div className="av-panel">
            <div className="av-who">
              {mine && <AvatarIcon character={mine} />}
              <div>
                {account.displayName && (
                  <p className="av-name">{account.displayName}</p>
                )}
                <p className="av-email">{account.email}</p>
              </div>
            </div>
            {problem}
            {/* Until there is a character, choosing one is the thing to do. */}
            {!mine && chooseButton}
            <button className={mine ? "av-main" : "av-second"} onClick={onExit}>
              {t("account.pickGame")}
            </button>
            {mine && chooseButton}
            <button className="av-leave" onClick={leave}>
              {t("account.logout")}
            </button>
          </div>
        )}
      </main>
    </>
  );
}
