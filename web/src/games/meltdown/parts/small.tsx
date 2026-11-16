import type { CSSProperties } from "react";
import { Countdown } from "../../../clock/Countdown";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { TwoTapButton } from "../../../screens/TwoTapButton";
import type { PostResult } from "../gen/meltdown_pb";
import { isDone, type View } from "../view";
import type { People } from "./people";

// The little pieces several Internet Meltdown screens share. Each is plain
// data-in, markup-out.

/** The current phase's clock on a phone. Only ever a display: the server ends
 * the phase. left comes from the caller's useCountdown, so the form that
 * sends on zero and this bar read the same clock. */
export function PhoneClock({ view, left }: { view: View; left: number | null }) {
  const { t } = useT();
  if (left === null || view.stage === "final") return null;
  return (
    <Countdown
      seconds={left}
      total={view.seconds}
      label={left > 0 ? t("md.secondsLeft", { n: left }) : t("md.timeUp")}
    />
  );
}

/** Everyone in the round, lit up once they are done with the current phase:
 * who, never what. */
export function Seats({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <ul className="md-seats" role="list">
      {view.intro.playerIds.map((id) => {
        const done = isDone(view, id);
        return (
          <li key={id} className="md-seat" data-done={done} style={{ "--hue": people.hueFor(id) } as CSSProperties}>
            <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
            <span className="md-seat-name">{people.nameFor(id)}</span>
            <span className="md-seat-state">{done ? t("md.seat.done") : t("md.seat.typing")}</span>
          </li>
        );
      })}
    </ul>
  );
}

/** Who was behind a post, and what it earned them. */
export function Credits({ result, people }: { result: PostResult; people: People }) {
  const { t } = useT();
  const picture = !!result.post?.picture;
  return (
    <dl className="md-credits">
      <div>
        <dt>{picture ? t("md.credit.picked") : t("md.credit.said")}</dt>
        <dd>
          {people.nameFor(result.authorId)}
          {result.autoAnswer && <span className="md-auto"> {picture ? t("md.credit.autoPick") : t("md.credit.auto")}</span>}
        </dd>
        <dd className="md-points num">{t("md.points", { n: result.authorPoints })}</dd>
      </div>
      <div>
        <dt>{picture ? t("md.credit.captioned") : t("md.credit.twisted")}</dt>
        <dd>{people.nameFor(result.twisterId)}</dd>
        <dd className="md-points num">{t("md.points", { n: result.twisterPoints })}</dd>
      </div>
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
    <details className="md-host" open={open} onToggle={(e) => onToggle?.(e.currentTarget.open)}>
      <summary>{t("md.host.title")}</summary>
      <div className="md-host-body">
        {canAdvance && (
          <div className="md-host-actions">
            <button className="secondary" onClick={onNext}>
              {t("md.host.next")}
            </button>
            <TwoTapButton label={t("md.host.end")} confirmLabel={t("md.host.endConfirm")} onConfirm={onEnd} />
          </div>
        )}
        <h2>{t("md.host.players")}</h2>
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
