import type { CSSProperties } from "react";
import { useT } from "../../../i18n";

interface Props {
  grid: number;
  lit: readonly number[];
  /** Tiles someone chose, to set beside the pattern in a reveal. */
  chosen?: readonly number[];
  /** Makes the tiles buttons. */
  onTap?: (tile: number) => void;
}

/** The memory vault: a square of tiles, some of them lit. */
export function Vault({ grid, lit, chosen, onTap }: Props) {
  const { t } = useT();
  const tiles = Array.from({ length: grid * grid }, (_, i) => i);
  return (
    <div className="lc-vault" style={{ "--grid": grid } as CSSProperties} role={onTap ? "group" : "img"} aria-label={t("lc.ch.memory")}>
      {tiles.map((i) => {
        const on = lit.includes(i);
        const label = t("lc.memory.tile", { row: Math.floor(i / grid) + 1, col: (i % grid) + 1 });
        if (onTap) return <button key={i} className="lc-tile" aria-pressed={on} aria-label={label} onClick={() => onTap(i)} />;
        return <span key={i} className="lc-tile" data-lit={on} data-chosen={chosen?.includes(i)} />;
      })}
    </div>
  );
}
