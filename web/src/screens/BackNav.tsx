import { useT } from "../i18n";

interface Props {
  onExit: () => void;
  /** Where back leads, when it is not the shelf of games. */
  label?: string;
}

// Back to the shelf of games, or wherever the label says.
export function BackNav({ onExit, label }: Props) {
  const { t } = useT();

  return (
    <nav className="session-nav">
      <button className="back" onClick={onExit}>
        <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
          <path d="M15 5l-7 7 7 7" fill="none" stroke="currentColor" strokeWidth="2.25" />
        </svg>
        {label ?? t("nav.allGames")}
      </button>
    </nav>
  );
}
