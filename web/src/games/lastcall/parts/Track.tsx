import type { CSSProperties } from "react";
import { useT } from "../../../i18n";
import type { Runner } from "../gen/lastcall_pb";
import { Face } from "./small";
import type { People } from "./people";

interface Props {
  runners: Runner[];
  /** Where everyone was before this turn; the same as runners when nobody has
   * moved. They slide from there. */
  before: Runner[];
  dark: number;
  darkBefore: number;
  length: number;
  people: People;
}

/** The corridor, one lane a player: the far end on the left, the exit on the
 * right, the dark coming up from behind. Positions are handed to CSS as a
 * share of the way along (0 to 1), which moves things with transforms only. */
export function Track({ runners, before, dark, darkBefore, length, people }: Props) {
  const { t } = useT();
  const along = (distance: number) => Math.min(1, Math.max(0, (length - distance) / length));
  const was = new Map(before.map((r) => [r.playerId, r.distance]));
  const awake = dark <= length;
  return (
    <div
      className="lc-track"
      data-dark={awake}
      style={
        {
          "--lanes": runners.length,
          "--dark": along(dark),
          "--dark-from": along(darkBefore),
          "--was-dark": darkBefore <= length ? 1 : 0,
        } as CSSProperties
      }
    >
      <ol className="lc-lanes" role="list" aria-label={t("lc.escape.track")}>
        {runners.map((r) => {
          const name = people.nameFor(r.playerId);
          const state = r.caught ? "caught" : r.alive ? "alive" : "ghost";
          return (
            <li key={r.playerId} className="lc-lane" data-self={r.playerId === people.selfId} data-life={state}>
              <span
                className="lc-runner"
                style={{ "--at": along(r.distance), "--from": along(was.get(r.playerId) ?? r.distance) } as CSSProperties}
              >
                <Face id={r.playerId} life={state} people={people} />
              </span>
              <span className="visually-hidden">
                {r.distance <= 0 ? t("lc.escape.out", { name }) : t("lc.escape.where", { name, n: r.distance })}{" "}
                {r.caught ? t("lc.caught") : r.alive ? t("lc.alive") : t("lc.ghost")}
              </span>
            </li>
          );
        })}
      </ol>
      <span className="lc-dark" aria-hidden="true" />
      <span className="lc-exit">{t("lc.escape.exit")}</span>
    </div>
  );
}
