import type { CSSProperties } from "react";
import { Countdown } from "../../../clock/Countdown";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { TwoTapButton } from "../../../screens/TwoTapButton";
import { lifeOf, type Life, type View } from "../view";
import type { People } from "./people";

// The little pieces several Last Call screens share. Each is plain data-in,
// markup-out.

/** A player's face. A living one is solid; a ghost is the same face hollowed
 * out to its outline; one the dark has taken is barely there. Decorative: the
 * name, and the state in words, are always beside it. */
export function Face({ id, life, people }: { id: string; life: Life; people: People }) {
  return (
    <span className="lc-face" data-life={life} style={{ "--hue": people.hueFor(id) } as CSSProperties}>
      <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
    </span>
  );
}

/** A row of faces with their names: who is at risk, who is playing. */
export function Faces({ ids, view, people, life }: { ids: readonly string[]; view: View; people: People; life?: Life }) {
  return (
    <ul className="lc-faces" role="list">
      {ids.map((id, i) => (
        <li key={id} style={{ "--i": i } as CSSProperties}>
          <Face id={id} life={life ?? lifeOf(view, id)} people={people} />
          <span>{people.nameFor(id)}</span>
        </li>
      ))}
    </ul>
  );
}

/** The current phase's clock on a phone. Only ever a display: the server ends
 * the phase. left comes from the caller's useCountdown, so a form that sends
 * on zero and this bar read the same clock. */
export function PhoneClock({ view, left }: { view: View; left: number | null }) {
  const { t } = useT();
  if (view.paused) return <PauseBanner view={view} />;
  if (left === null || view.stage.name === "over") return null;
  return <Countdown seconds={left} total={view.seconds} label={left > 0 ? t("lc.secondsLeft", { n: left }) : t("lc.timeUp")} />;
}

/** Shown instead of the clock while the host has it stopped. role="status" so
 * a screen reader says so once, as it happens. */
export function PauseBanner({ view }: { view: View }) {
  const { t } = useT();
  return (
    <p className="lc-paused" role="status">
      <strong>{t("lc.paused")}</strong> {t("lc.pausedLeft", { n: view.pausedSeconds })}
    </p>
  );
}

/** Everyone the phase is waiting on, lit up once they are done: who, never
 * what. */
export function Seats({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const ids = view.playerIds.filter((id) => view.done.includes(id) || view.waiting.includes(id));
  return (
    <ul className="lc-seats" role="list">
      {ids.map((id) => {
        const done = view.done.includes(id);
        return (
          <li key={id} className="lc-seat" data-done={done}>
            <Face id={id} life={lifeOf(view, id)} people={people} />
            <span className="lc-seat-name">{people.nameFor(id)}</span>
            <span className="lc-seat-state">{done ? t("lc.seat.done") : t("lc.seat.working")}</span>
          </li>
        );
      })}
    </ul>
  );
}

/** "Waiting for the others", with who. */
export function Waiting({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <section>
      <h2>{t("lc.waitOthers")}</h2>
      <Seats view={view} people={people} />
    </section>
  );
}

interface HostProps {
  playerIds: string[];
  offline: string[];
  people: People;
  view: View;
  onNext: () => void;
  onPause: () => void;
  onResume: () => void;
  onEnd: () => void;
  onRemove: (playerId: string) => void;
  open?: boolean;
  onToggle?: (open: boolean) => void;
}

/** The host's overrides, folded away so they never crowd the game. Every
 * phase runs on its own clock; these are for when the room needs a moment. */
export function HostPanel(props: HostProps) {
  const { playerIds, offline, people, view, open, onToggle } = props;
  const { t } = useT();
  return (
    <details className="lc-host" open={open} onToggle={(e) => onToggle?.(e.currentTarget.open)}>
      <summary>{t("lc.host.title")}</summary>
      <div className="lc-host-body">
        {view.stage.name !== "over" && (
          <div className="lc-host-actions">
            {view.paused ? (
              <button className="primary" onClick={props.onResume}>
                {t("lc.host.resume")}
              </button>
            ) : (
              <button className="secondary" onClick={props.onPause}>
                {t("lc.host.pause")}
              </button>
            )}
            <button className="secondary" onClick={props.onNext}>
              {t("lc.host.next")}
            </button>
            <TwoTapButton label={t("lc.host.end")} confirmLabel={t("lc.host.endConfirm")} onConfirm={props.onEnd} />
          </div>
        )}
        <h2>{t("lc.host.players")}</h2>
        <ul className="roster" role="list">
          {playerIds.map((id) => (
            <li key={id} className="roster-row">
              <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
              <span className="roster-name">{people.nameFor(id)}</span>
              {offline.includes(id) && <span className="pill pill-offline">{t("lobby.offline")}</span>}
              {id !== people.selfId && (
                <TwoTapButton label={t("lobby.remove")} confirmLabel={t("lobby.removeConfirm")} onConfirm={() => props.onRemove(id)} />
              )}
            </li>
          ))}
        </ul>
      </div>
    </details>
  );
}
