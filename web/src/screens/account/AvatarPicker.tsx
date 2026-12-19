import type { ReactNode } from "react";
import { AvatarIcon } from "../../avatars/AvatarIcon";
import { CAST } from "../../avatars/cast";
import { useT } from "../../i18n";

interface Props {
  /** Who is at the front of the ring. */
  active: number;
  goTo: (i: number) => void;
  step: (dir: 1 | -1) => void;
  onPick: () => void;
  /** Anything that went wrong, shown above the buttons. */
  children?: ReactNode;
}

// The controls under the ring: who is at the front, a face for each character,
// and the button that picks the one at the front.
export function AvatarPicker({ active, goTo, step, onPick, children }: Props) {
  const { t } = useT();
  const front = CAST[active];

  return (
    <div className="av-panel">
      <p className="av-line" aria-live="polite">
        <span className="visually-hidden">{t(front.nameKey)}. </span>
        {t(front.lineKey)}
      </p>
      <div className="av-faces" role="group" aria-label={t("account.avatars")}>
        {CAST.map((c, i) => (
          <button
            key={c.id}
            aria-label={t(c.nameKey)}
            aria-current={i === active ? "true" : undefined}
            onClick={() => goTo(i)}
          >
            <AvatarIcon character={c} />
          </button>
        ))}
      </div>
      {children}
      <div className="av-actions">
        <button
          className="av-arrow"
          aria-label={t("account.prevAvatar")}
          onClick={() => step(-1)}
        >
          <svg viewBox="0 0 28 28" aria-hidden="true">
            <path d="M24 14H4 M12 6l-8 8 8 8" />
          </svg>
        </button>
        <button className="av-main" onClick={onPick}>
          {t("account.pickAvatar", { name: t(front.nameKey) })}
        </button>
        <button
          className="av-arrow"
          aria-label={t("account.nextAvatar")}
          onClick={() => step(1)}
        >
          <svg viewBox="0 0 28 28" aria-hidden="true">
            <path d="M4 14h20 M16 6l8 8-8 8" />
          </svg>
        </button>
      </div>
    </div>
  );
}
