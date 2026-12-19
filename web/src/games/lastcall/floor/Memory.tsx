import { useState } from "react";
import { useT } from "../../../i18n";
import { Vault } from "../parts/Vault";
import { useAutoSend } from "../useAutoSend";
import type { ActProps } from "./act";

/** Repeating the pattern. Never more tiles than were lit. */
export function Memory({ step, view, left, sending, onMove }: ActProps) {
  const { t } = useT();
  const [tiles, setTiles] = useState<number[]>([]);
  const send = () => onMove({ case: "tiles", value: { tiles } });
  useAutoSend(left, tiles.length > 0 && !sending, send);

  const tap = (i: number) =>
    setTiles((cur) => (cur.includes(i) ? cur.filter((x) => x !== i) : cur.length < step.litCount ? [...cur, i] : cur));
  return (
    <>
      <h1>{t("lc.memory.play")}</h1>
      <p className="lc-lead num">{t("lc.memory.count", { n: tiles.length, total: step.litCount })}</p>
      <Vault grid={step.grid} lit={tiles} onTap={tap} />
      <div className="dock">
        <button className="primary" disabled={sending || view.paused || tiles.length === 0} onClick={send}>
          {t("lc.memory.send")}
        </button>
      </div>
    </>
  );
}
