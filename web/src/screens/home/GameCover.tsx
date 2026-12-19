import { useT } from "../../i18n";

interface Props {
  gameId: string;
  name: string;
}

// A game's cover art: the hero at the middle of its slide on the hub. Imposter's
// cover is the game's whole idea: the same word on every slip, except one. Any
// game added later falls back to its initial until it earns its own cover.
//
// Decorative, hence aria-hidden: the name and hook beside it say the same thing
// in words, and a screen reader should not read "Lighthouse" three times.
export function GameCover({ gameId, name }: Props) {
  const { t } = useT();

  if (gameId === "fibblash") {
    // The spec's own example: four answers to "bubble wrap was first made
    // as…", and only one of them true, highlighted the way the reveal does.
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-slips">
          <span className="cover-slip">{t("game.fibblash.cover1")}</span>
          <span className="cover-slip">
            <mark>{t("game.fibblash.cover2")}</mark>
          </span>
          <span className="cover-slip">{t("game.fibblash.cover3")}</span>
          <span className="cover-slip">{t("game.fibblash.cover4")}</span>
        </span>
      </span>
    );
  }

  if (gameId === "shirts") {
    // Two plain tees squaring up: the showdown is the game.
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-shirts">
          <CoverShirt fill="#f5f5f5" />
          <span className="cover-vs">VS</span>
          <CoverShirt fill="var(--accent)" />
        </span>
      </span>
    );
  }

  if (gameId === "meltdown") {
    // The whole game in one post: innocent words, and the hashtag someone
    // else added to them.
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-post">
          <span className="cover-post-head">
            <span className="cover-post-avatar" />
            <span className="cover-post-name" />
          </span>
          <span className="cover-post-text">
            {t("game.meltdown.coverWords")} <b>{t("game.meltdown.coverTag")}</b>
          </span>
        </span>
      </span>
    );
  }

  if (gameId === "friendprint") {
    // One role card and the three friends it could go to, one of them
    // already picked: the whole game is that choice.
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-role">
          <span className="cover-role-name">{t("game.friendprint.coverRole")}</span>
          <span className="cover-role-line">{t("game.friendprint.coverLine")}</span>
          <span className="cover-role-faces">
            <span />
            <span className="cover-role-pick" />
            <span />
          </span>
        </span>
      </span>
    );
  }

  if (gameId === "encore") {
    // The whole twist on one card: the old name struck out, the new one
    // walking straight back in.
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-recast">
          <span className="cover-recast-old">
            <s>{t("game.encore.coverOld")}</s>
            <span className="cover-recast-stamp">{t("game.encore.coverOut")}</span>
          </span>
          <span className="cover-recast-new">
            <span className="cover-recast-look">🕶️</span>
            {t("game.encore.coverNew")}
          </span>
          <span className="cover-recast-back">{t("game.encore.coverBack")}</span>
        </span>
      </span>
    );
  }

  if (gameId === "wordworks") {
    // Four tiles cut from four different people's warm-ups, put back
    // together as one very confident interview answer.
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-tiles">
          <span className="cover-tile">{t("game.wordworks.cover1")}</span>
          <span className="cover-tile">{t("game.wordworks.cover2")}</span>
          <span className="cover-tile">{t("game.wordworks.cover3")}</span>
          <span className="cover-tile cover-tile-hot">{t("game.wordworks.cover4")}</span>
        </span>
      </span>
    );
  }

  if (gameId === "lastcall") {
    // The last minute of every match: the one with a body, a ghost right
    // behind them, and one lit door.
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-corridor">
          <span className="cover-ghost" />
          <span className="cover-body" />
          <span className="cover-exit">{t("game.lastcall.coverExit")}</span>
        </span>
      </span>
    );
  }

  if (gameId === "wavelength") {
    // The scale everyone is guessing along, and the one number it is.
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-scale">
          {Array.from({ length: 10 }, (_, i) => (
            <span key={i} className={i === 6 ? "cover-scale-pick" : undefined}>
              {i + 1}
            </span>
          ))}
        </span>
      </span>
    );
  }

  if (gameId === "imposter") {
    const word = t("game.imposter.coverWord");
    return (
      <span className="tile-cover" aria-hidden="true">
        <span className="cover-slips">
          <span className="cover-slip">{word}</span>
          <span className="cover-slip">{word}</span>
          <span className="cover-slip">{word}</span>
          <span className="cover-slip cover-slip-odd">?</span>
        </span>
      </span>
    );
  }

  return (
    <span className="tile-cover" aria-hidden="true">
      <span className="cover-letter">{name.slice(0, 1)}</span>
    </span>
  );
}

/** A blank tee, the same outline the game prints on. The fill goes in style,
 * not the fill attribute, because an SVG attribute cannot read a CSS variable
 * such as the game's --accent. */
function CoverShirt({ fill }: { fill: string }) {
  return (
    <svg className="cover-shirt" viewBox="0 0 100 100">
      <path
        d="M35 6 C39 11 61 11 65 6 L84 13 L96 33 L83 40 L78 34 L78 95 Q50 98 22 95 L22 34 L17 40 L4 33 L16 13 Z"
        style={{ fill }}
      />
    </svg>
  );
}
