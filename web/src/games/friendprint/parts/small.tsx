import type { CSSProperties } from "react";
import { Countdown } from "../../../clock/Countdown";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { TwoTapButton } from "../../../screens/TwoTapButton";
import type { Role } from "../gen/friendprint_pb";
import type { View } from "../view";
import type { People } from "./people";

// The little pieces several Friendprint screens share. Each is plain data-in,
// markup-out.

/** The current phase's clock. Only ever a display: the server ends the phase.
 * left comes from the caller's useCountdown, so anything else on the screen
 * that reacts to the clock reads the same one. */
export function PhaseClock({ view, left }: { view: View; left: number | null }) {
  const { t } = useT();
  if (left === null || view.stage === "final") return null;
  return (
    <Countdown
      seconds={left}
      total={view.seconds}
      label={left > 0 ? t("fp.secondsLeft", { n: left }) : t("fp.timeUp")}
    />
  );
}

/** A role's card: its name and the line that explains it. */
export function RoleCard({ role, index }: { role: Role; index?: number }) {
  return (
    <div className="fp-role" style={{ "--i": index ?? 0 } as CSSProperties}>
      <h2 className="fp-role-name">{role.name}</h2>
      <p className="fp-role-desc">{role.description}</p>
    </div>
  );
}

/** One person, as their avatar and name. */
export function Person({ id, people }: { id: string; people: People }) {
  const { t } = useT();
  return (
    <span className="fp-person-chip">
      <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
      <span className="fp-person-name">
        {people.nameFor(id)}
        {id === people.selfId && <span className="you"> {t("fp.you")}</span>}
      </span>
    </span>
  );
}

/** Everyone the current phase is waiting on, lit up once they are done: who,
 * never what. pending is what the others are still doing ("choosing…"). */
export function Seats({ view, people, pending }: { view: View; people: People; pending: string }) {
  const { t } = useT();
  if (view.progress.length === 0) return null;
  return (
    <ul className="fp-seats" role="list">
      {view.progress.map((p) => (
        <li
          key={p.playerId}
          className="fp-seat"
          data-done={p.done}
          style={{ "--hue": people.hueFor(p.playerId) } as CSSProperties}
        >
          <Avatar name={people.nameFor(p.playerId)} hue={people.hueFor(p.playerId)} />
          <span className="fp-seat-name">{people.nameFor(p.playerId)}</span>
          <span className="fp-seat-state">{p.done ? t("fp.seat.done") : pending}</span>
        </li>
      ))}
    </ul>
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
    <details className="fp-host" open={open} onToggle={(e) => onToggle?.(e.currentTarget.open)}>
      <summary>{t("fp.host.title")}</summary>
      <div className="fp-host-body">
        {canAdvance && (
          <div className="fp-host-actions">
            <button className="secondary" onClick={onNext}>
              {t("fp.host.next")}
            </button>
            <TwoTapButton label={t("fp.host.end")} confirmLabel={t("fp.host.endConfirm")} onConfirm={onEnd} />
          </div>
        )}
        <h2>{t("fp.host.players")}</h2>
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
