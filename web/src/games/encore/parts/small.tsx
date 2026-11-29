import type { CSSProperties } from "react";
import { Countdown } from "../../../clock/Countdown";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { TwoTapButton } from "../../../screens/TwoTapButton";
import type { Contestant } from "../gen/encore_pb";
import type { View } from "../view";
import type { People } from "./people";

// The little pieces several Encore House screens share. Each is plain
// data-in, markup-out.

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
      label={left > 0 ? t("eh.secondsLeft", { n: left }) : t("eh.timeUp")}
    />
  );
}

/** A contestant's look: their emoji on a disc in their own hue. */
export function Look({ c, id, people }: { c: Contestant | undefined; id: string; people: People }) {
  if (!c) return <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />;
  return (
    <span className="eh-look" aria-hidden="true" style={{ "--hue": people.hueFor(id) } as CSSProperties}>
      {c.look}
    </span>
  );
}

/** One contestant as the show presents them: look, stage name, defining
 * detail, and the names they went by before a recast. */
export function ContestantCard({
  c,
  people,
  index = 0,
  note,
}: {
  c: Contestant;
  people: People;
  index?: number;
  note?: string;
}) {
  const { t } = useT();
  return (
    <div className="eh-card" style={{ "--i": index, "--hue": people.hueFor(c.playerId) } as CSSProperties}>
      <Look c={c} id={c.playerId} people={people} />
      <span className="eh-card-text">
        <span className="eh-card-name">
          {people.stageFor(c.playerId)}
          {c.playerId === people.selfId && <span className="you"> {t("eh.you")}</span>}
        </span>
        <span className="eh-card-tag">{c.tag}</span>
        {c.previousNames.length > 0 && (
          <span className="eh-card-note">{t("eh.card.was", { names: people.list(c.previousNames) })}</span>
        )}
        {note && <span className="eh-card-note">{note}</span>}
      </span>
    </div>
  );
}

/** One person, small: their look and stage name. */
export function Person({ id, view, people }: { id: string; view: View; people: People }) {
  return (
    <span className="eh-person">
      <Look c={view.cast[id]} id={id} people={people} />
      <span className="eh-person-name">{people.stageFor(id)}</span>
    </span>
  );
}

/** Everyone the current phase is waiting on, lit up once they are done: who,
 * never what. pending is what the others are still doing ("writing…"). */
export function Seats({ view, people, pending }: { view: View; people: People; pending: string }) {
  const { t } = useT();
  if (view.progress.length === 0) return null;
  return (
    <ul className="eh-seats" role="list">
      {view.progress.map((p) => (
        <li
          key={p.playerId}
          className="eh-seat"
          data-done={p.done}
          style={{ "--hue": people.hueFor(p.playerId) } as CSSProperties}
        >
          <Look c={view.cast[p.playerId]} id={p.playerId} people={people} />
          <span className="eh-seat-name">{people.stageFor(p.playerId)}</span>
          <span className="eh-seat-state">{p.done ? t("eh.seat.done") : pending}</span>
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
  /** Set while the prompt can still be swapped. */
  onNewPrompt?: () => void;
  onNext: () => void;
  onEnd: () => void;
  onRemove: (playerId: string) => void;
  open?: boolean;
  onToggle?: (open: boolean) => void;
}

/** The host's overrides, folded away so they never crowd the game.
 * Everything runs on its own clock; these are for a phone face down in a
 * pocket. */
export function HostPanel({ playerIds, offline, people, canAdvance, onNewPrompt, onNext, onEnd, onRemove, open, onToggle }: HostProps) {
  const { t } = useT();
  return (
    <details className="eh-host" open={open} onToggle={(e) => onToggle?.(e.currentTarget.open)}>
      <summary>{t("eh.host.title")}</summary>
      <div className="eh-host-body">
        {canAdvance && (
          <div className="eh-host-actions">
            <button className="secondary" onClick={onNext}>
              {t("eh.host.next")}
            </button>
            {onNewPrompt && (
              <button className="secondary" onClick={onNewPrompt}>
                {t("eh.host.newPrompt")}
              </button>
            )}
            <TwoTapButton label={t("eh.host.end")} confirmLabel={t("eh.host.endConfirm")} onConfirm={onEnd} />
          </div>
        )}
        <h2>{t("eh.host.players")}</h2>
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
