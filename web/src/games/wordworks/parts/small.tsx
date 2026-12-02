import type { CSSProperties } from "react";
import { Countdown } from "../../../clock/Countdown";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { TwoTapButton } from "../../../screens/TwoTapButton";
import { isDone, type View } from "../view";
import type { People } from "./people";

// The little pieces several WordWorks screens share. Each is plain data-in,
// markup-out.

/** The current phase's clock on a phone. Only ever a display: the server ends
 * the phase. left comes from the caller's useCountdown, so a form that sends
 * on zero and this bar read the same clock. */
export function PhoneClock({ view, left }: { view: View; left: number | null }) {
  const { t } = useT();
  if (view.paused) return <PauseBanner view={view} />;
  if (left === null || view.stage === "final") return null;
  return (
    <Countdown
      seconds={left}
      total={view.seconds}
      label={left > 0 ? t("ww.secondsLeft", { n: left }) : t("ww.timeUp")}
    />
  );
}

/** Shown instead of the clock while the host has it stopped. role="status" so
 * a screen reader says so once, as it happens. */
export function PauseBanner({ view }: { view: View }) {
  const { t } = useT();
  return (
    <p className="ww-paused" role="status">
      <strong>{t("ww.paused")}</strong> {t("ww.pausedLeft", { n: view.pausedSeconds })}
    </p>
  );
}

/** Everyone in the round, lit up once they are done with the current phase:
 * who, never what. */
export function Seats({ view, people, className = "ww-seats" }: { view: View; people: People; className?: string }) {
  const { t } = useT();
  return (
    <ul className={className} role="list">
      {view.intro.playerIds.map((id) => {
        const done = isDone(view, id);
        return (
          <li key={id} className="ww-seat" data-done={done} style={{ "--hue": people.hueFor(id) } as CSSProperties}>
            <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
            <span className="ww-seat-name">{people.nameFor(id)}</span>
            <span className="ww-seat-state">{done ? t("ww.seat.done") : t("ww.seat.working")}</span>
          </li>
        );
      })}
    </ul>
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
  onRestart: () => void;
  onEnd: () => void;
  onRemove: (playerId: string) => void;
  open?: boolean;
  onToggle?: (open: boolean) => void;
}

/** The host's overrides, folded away so they never crowd the game. Every
 * phase runs on its own clock; these are for when the room needs a moment, or
 * a round went wrong. The two that throw work away take two taps. */
export function HostPanel(props: HostProps) {
  const { playerIds, offline, people, view, open, onToggle } = props;
  const { t } = useT();
  const live = view.stage !== "final";
  return (
    <details className="ww-host" open={open} onToggle={(e) => onToggle?.(e.currentTarget.open)}>
      <summary>{t("ww.host.title")}</summary>
      <div className="ww-host-body">
        {live && (
          <div className="ww-host-actions">
            {view.paused ? (
              <button className="primary" onClick={props.onResume}>
                {t("ww.host.resume")}
              </button>
            ) : (
              <button className="secondary" onClick={props.onPause}>
                {t("ww.host.pause")}
              </button>
            )}
            <button className="secondary" onClick={props.onNext}>
              {t("ww.host.next")}
            </button>
            <TwoTapButton label={t("ww.host.restart")} confirmLabel={t("ww.host.restartConfirm")} onConfirm={props.onRestart} />
            <TwoTapButton label={t("ww.host.end")} confirmLabel={t("ww.host.endConfirm")} onConfirm={props.onEnd} />
          </div>
        )}
        <h2>{t("ww.host.players")}</h2>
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
                  onConfirm={() => props.onRemove(id)}
                />
              )}
            </li>
          ))}
        </ul>
      </div>
    </details>
  );
}
