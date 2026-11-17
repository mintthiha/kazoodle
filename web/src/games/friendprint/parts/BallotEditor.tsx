import { useEffect, useState } from "react";
import { useT, type MessageKey } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { assign, filledCount, firstOpenRole, roleHeldBy, type Ballot } from "../ballot";
import type { Role } from "../gen/friendprint_pb";
import type { People } from "./people";

interface Props {
  roles: Role[];
  /** Everyone who can be given a role, this player included. */
  cast: string[];
  people: People;
  /** The ballot as the server holds it. */
  saved: Ballot;
  /** Seconds left on the phone's clock, or null without one. */
  secondsLeft: number | null;
  /** True from pressing Lock in until the server confirms or refuses. */
  sending: boolean;
  serverError: MessageKey | null;
  /** Called with the whole ballot after every change. */
  onSave: (ballot: Ballot) => void;
  onLock: (ballot: Ballot) => void;
}

// The ballot: every role in a list, one of them open at a time with the
// people to choose from. Picking someone closes the role and opens the next
// one still empty, so filling it in is a tap per role; any role can be tapped
// to reopen it. Once they are all matched the list is the review, and Lock in
// is the only thing left to press.
//
// The draft lives here so a tap shows at once, and every change is sent to
// the server straight away: the server's copy is the one that counts when the
// clock runs out or the phone drops.
export function BallotEditor({ roles, cast, people, saved, secondsLeft, sending, serverError, onSave, onLock }: Props) {
  const { t } = useT();
  // null until the first tap: until then the server's copy is shown, which
  // is how a phone that reloads mid-ballot picks up where it left off.
  const [local, setLocal] = useState<Ballot | null>(null);
  // The role the player chose to reopen. null means "wherever comes next".
  const [chosen, setChosen] = useState<string | null>(null);

  // A refusal means this draft and the server's copy have come apart. Go
  // back to the server's, which is the one that will be counted.
  useEffect(() => {
    if (serverError) setLocal(null);
  }, [serverError]);

  const ballot = local ?? saved;
  const roleIds = roles.map((r) => r.id);
  const filled = filledCount(roleIds, ballot);
  const complete = filled === roles.length;
  const open = chosen ?? firstOpenRole(roleIds, ballot) ?? null;
  const nameOf = (roleId: string) => roles.find((r) => r.id === roleId)?.name ?? "";

  function pick(roleId: string, playerId: string) {
    const next = assign(ballot, roleId, playerId);
    setLocal(next);
    setChosen(null);
    onSave(next);
  }

  const closing = secondsLeft !== null && secondsLeft <= 10;

  return (
    <>
      <p className="fp-count num" aria-live="polite">
        {t("fp.assign.count", { n: filled, total: roles.length })}
      </p>
      <ol className="fp-ballot" role="list">
        {roles.map((role) => {
          const holder = ballot[role.id];
          const isOpen = role.id === open;
          return (
            <li key={role.id} className="fp-slot" data-open={isOpen} data-filled={!!holder}>
              <button
                className="fp-slot-head"
                aria-expanded={isOpen}
                onClick={() => setChosen(isOpen && complete ? null : role.id)}
              >
                <span className="fp-slot-role">{role.name}</span>
                {holder ? (
                  <span className="fp-slot-who">
                    <Avatar name={people.nameFor(holder)} hue={people.hueFor(holder)} />
                    {people.nameFor(holder)}
                  </span>
                ) : (
                  <span className="fp-slot-empty">{t("fp.assign.empty")}</span>
                )}
              </button>
              {isOpen && (
                <div className="fp-picker">
                  <p className="fp-role-desc">{role.description}</p>
                  <div className="fp-people" role="group" aria-label={t("fp.assign.pickFor", { role: role.name })}>
                    {cast.map((id) => {
                      const held = roleHeldBy(ballot, id);
                      const elsewhere = held !== undefined && held !== role.id;
                      return (
                        <button
                          key={id}
                          className="fp-person"
                          aria-pressed={holder === id}
                          data-used={elsewhere}
                          onClick={() => pick(role.id, id)}
                        >
                          <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
                          <span className="fp-person-text">
                            <span className="fp-person-name">
                              {people.nameFor(id)}
                              {id === people.selfId && <span className="you"> {t("fp.you")}</span>}
                            </span>
                            {elsewhere && <span className="fp-person-role">{nameOf(held)}</span>}
                          </span>
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}
            </li>
          );
        })}
      </ol>
      {serverError && <p className="hint">{t(serverError)}</p>}
      {closing ? (
        <p className="hint" role="status">
          {t("fp.assign.closing", { n: secondsLeft })}
        </p>
      ) : (
        <p className="status">{t("fp.assign.warning")}</p>
      )}
      <div className="dock">
        <button className="primary" disabled={!complete || sending} onClick={() => onLock(ballot)}>
          {complete ? t("fp.assign.lock") : t("fp.assign.lockNeeds", { n: roles.length - filled })}
        </button>
      </div>
    </>
  );
}
