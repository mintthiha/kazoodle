import type { CSSProperties } from "react";
import { Countdown } from "../../../clock/Countdown";
import { useCountdown } from "../../../clock/useCountdown";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { TwoTapButton } from "../../../screens/TwoTapButton";
import type { Credits } from "../gen/shirts_pb";
import type { View } from "../view";
import type { People } from "./people";

// The little pieces several Shirt Showdown screens share. Each is plain
// data-in, markup-out.

/** The current phase's clock, when it has one. Only ever a display: the server
 * ends the phase. */
export function Clock({ view }: { view: View }) {
  const { t } = useT();
  const left = useCountdown(view.seconds, view.clockKey);
  if (left === null || view.stage === "gallery" || view.stage === "final") return null;
  return (
    <Countdown
      seconds={left}
      total={view.seconds}
      label={left > 0 ? t("ss.secondsLeft", { n: left }) : t("ss.timeUp")}
    />
  );
}

/** Everyone taking part, lit up once they are done with the current phase:
 * who, never what. Shown big on the TV and small on a phone that is waiting. */
export function Seats({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  // What each player is working towards: drawings due, or the slogans needed
  // before they can call it done. Design has one shirt, so no count.
  const target = view.stage === "draw" ? view.drawCount : view.stage === "slogans" ? view.sloganMin : 0;
  return (
    <ul className="ss-seats" role="list">
      {view.intro.playerIds.map((id) => {
        const p = view.progress.find((row) => row.playerId === id);
        const done = p?.done ?? false;
        return (
          <li key={id} className="ss-seat" data-done={done} style={{ "--hue": people.hueFor(id) } as CSSProperties}>
            <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
            <span className="ss-seat-name">{people.nameFor(id)}</span>
            <span className="ss-seat-state num">
              {done ? t("ss.seatDone") : target > 0 ? `${p?.count ?? 0}/${target}` : "…"}
            </span>
          </li>
        );
      })}
    </ul>
  );
}

/** Who made a shirt: designer, artist, writer. A part the shirt has none of
 * (a hand dealt no slogans) is left out. */
export function CreditLine({ credits, people }: { credits: Credits | undefined; people: People }) {
  const { t } = useT();
  if (!credits) return null;
  const rows: [string, string][] = [];
  if (credits.designerId) rows.push([t("ss.credit.design"), people.nameFor(credits.designerId)]);
  if (credits.artistId) rows.push([t("ss.credit.art"), people.nameFor(credits.artistId)]);
  if (credits.writerId) rows.push([t("ss.credit.words"), people.nameFor(credits.writerId)]);
  return (
    <dl className="ss-credits">
      {rows.map(([role, name]) => (
        <div key={role}>
          <dt>{role}</dt>
          <dd>{name}</dd>
        </div>
      ))}
    </dl>
  );
}

interface HostProps {
  playerIds: string[];
  offline: string[];
  people: People;
  canAdvance: boolean;
  onNext: () => void;
  onEnd: () => void;
  onRemove: (playerId: string) => void;
  open?: boolean;
  onToggle?: (open: boolean) => void;
}

/** The host's overrides, folded away so they never crowd the game. Everything
 * runs on its own clock; these are for a phone face down in a pocket. */
export function HostPanel({ playerIds, offline, people, canAdvance, onNext, onEnd, onRemove, open, onToggle }: HostProps) {
  const { t } = useT();
  return (
    <details className="ss-host" open={open} onToggle={(e) => onToggle?.(e.currentTarget.open)}>
      <summary>{t("ss.host.title")}</summary>
      <div className="ss-host-body">
        {canAdvance && (
          <div className="ss-host-actions">
            <button className="secondary" onClick={onNext}>
              {t("ss.host.next")}
            </button>
            <TwoTapButton label={t("ss.host.end")} confirmLabel={t("ss.host.endConfirm")} onConfirm={onEnd} />
          </div>
        )}
        <h2>{t("ss.host.players")}</h2>
        <ul className="roster" role="list">
          {playerIds.map((id) => (
            <li key={id} className="roster-row">
              <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
              <span className="roster-name">{people.nameFor(id)}</span>
              {offline.includes(id) && <span className="pill pill-offline">{t("lobby.offline")}</span>}
              {id !== people.selfId && (
                <TwoTapButton
                  label={t("lobby.remove")}
                  confirmLabel={t("lobby.removeConfirm")}
                  onConfirm={() => onRemove(id)}
                />
              )}
            </li>
          ))}
        </ul>
      </div>
    </details>
  );
}
