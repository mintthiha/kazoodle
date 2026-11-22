import { useCallback, useState, type CSSProperties, type ReactNode } from "react";
import { useCountdown } from "../../clock/useCountdown";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import type { Ballot } from "./ballot";
import { fpErrorKey } from "./errors";
import {
  encodeFinish,
  encodeHostEnd,
  encodeHostNext,
  encodeLockIn,
  encodeSaveBallot,
  encodeSubmitDefence,
  encodeVoteTheme,
  encodeVoteTie,
} from "./messages";
import { BallotEditor } from "./parts/BallotEditor";
import { FinalBoard } from "./parts/Final";
import type { People } from "./parts/people";
import { RecapList, RoleRevealCard, VerdictCard } from "./parts/Reveal";
import { HostPanel, Person, PhaseClock, RoleCard, Seats } from "./parts/small";
import { Standings } from "./parts/Standings";
import { DefenceForm, Defences } from "./parts/TieBreak";
import { useFriendprint } from "./useFriendprint";
import { isPlaying, roleOf, type View } from "./view";
import "../../screens/lobby.css";
import "./friendprint.css";

// Friendprint on one player's phone. The server's messages are folded into one
// View (see view.ts); this component picks the screen that view calls for and
// sends what the player does. Everything the main screen shows is shown here
// too, so the game plays fine with no main screen at all, players in
// different rooms included.
export function FriendprintGame(props: GameViewProps) {
  const { selfId, isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useFriendprint(props);
  // What this phone last sent, as the step it was sent from. Until the
  // server's answer arrives it keeps a button from being pressed twice; a
  // refusal (lastError) hands the control back.
  const [sentFor, setSentFor] = useState("");
  const [hostOpen, setHostOpen] = useState(false);
  const left = useCountdown(view?.seconds ?? 0, view?.clockKey ?? "");

  const step = view
    ? `${view.clockKey}:${view.myThemeVote ?? ""}:${view.locked}:${view.myDefence ?? ""}:${view.myTieVote ?? ""}`
    : "";
  const serverError = fpErrorKey(snapshot.lastError);
  const sending = sentFor === step && serverError === null;

  // Stable, so the defence form's send-on-zero effect does not re-run every
  // render.
  const submit = useCallback(
    (payload: string) => {
      setSentFor(step);
      send(payload);
    },
    // send is rebuilt every render by useFriendprint but only ever does the
    // same two calls; step is what changes the meaning of a submission.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [step],
  );

  if (!view) return null;

  // Editing after a refusal hands the form back for good. Clearing the error
  // alone is not enough: sentFor still matches this step, so with the error
  // gone `sending` turns true again and the button stays disabled until the
  // phase ends. Guarded, so editing during an ordinary send can't re-arm it.
  function clearRefusal() {
    if (serverError) setSentFor("");
    actions.clearError();
  }

  const playing = isPlaying(view, selfId);
  const watching = <p className="status">{t("fp.watching")}</p>;

  let body: ReactNode;
  switch (view.stage) {
    case "theme":
      body = (
        <>
          <h1>{view.myThemeVote ? t("fp.theme.voted") : t("fp.theme.title")}</h1>
          <p className="status">{t("fp.theme.help")}</p>
          {serverError && <p className="hint">{t(serverError)}</p>}
          <ul className="fp-themes" role="list">
            {view.round.themes.map((theme) => {
              const mine = theme.id === view.myThemeVote;
              return (
                <li key={theme.id}>
                  <button
                    className="fp-theme"
                    aria-pressed={mine}
                    disabled={!playing || sending || (view.myThemeVote !== null && !mine)}
                    onClick={() => !view.myThemeVote && submit(encodeVoteTheme(theme.id))}
                  >
                    <span className="fp-theme-name">{theme.name}</span>
                    <span className="fp-theme-desc">{theme.description}</span>
                    {mine && <span className="fp-picked">{t("fp.theme.yours")}</span>}
                  </button>
                </li>
              );
            })}
          </ul>
          {!playing && watching}
          {view.myThemeVote && <Seats view={view} people={people} pending={t("fp.theme.choosing")} />}
        </>
      );
      break;

    case "roles":
      body = <RolesList view={view} />;
      break;

    case "assign": {
      const roles = view.roles?.roles ?? [];
      if (!playing) body = watching;
      else if (view.locked) {
        body = (
          <>
            <h1>{t("fp.assign.locked")}</h1>
            <p className="status">{t("fp.assign.lockedHelp")}</p>
            <ul className="fp-recap" role="list">
              {roles.map((role) => (
                <li key={role.id} className="fp-recap-row">
                  <span className="fp-recap-role">{role.name}</span>
                  {view.ballot[role.id] && <Person id={view.ballot[role.id]} people={people} />}
                </li>
              ))}
            </ul>
            <p className="fp-lead">{t("fp.waitOthers")}</p>
            <Seats view={view} people={people} pending={t("fp.assign.matching")} />
          </>
        );
      } else {
        body = (
          <>
            <h1>{t("fp.assign.title")}</h1>
            <p className="status">{t("fp.assign.help")}</p>
            <BallotEditor
              key={view.clockKey}
              roles={roles}
              cast={view.round.playerIds}
              people={people}
              saved={view.ballot}
              secondsLeft={left}
              sending={sending}
              serverError={serverError}
              // Saves are not gated by `sending`: there is one per tap, and
              // each replaces the last.
              onSave={(ballot: Ballot) => send(encodeSaveBallot(ballot))}
              onLock={(ballot: Ballot) => {
                // Saved once more first, so what is locked is exactly what is
                // on screen even if an earlier save was lost on the way.
                send(encodeSaveBallot(ballot));
                submit(encodeLockIn());
              }}
            />
          </>
        );
      }
      break;
    }

    case "reveal":
      body = (
        <>
          <RoleRevealCard view={view} people={people} />
          {playing && <MyPick view={view} people={people} />}
        </>
      );
      break;

    case "defence": {
      const d = view.defence!;
      const role = roleOf(view, d.roleId);
      const tied = people.list(d.candidateIds.map(people.nameFor));
      const candidate = d.candidateIds.includes(selfId);
      body = (
        <>
          <p className="fp-kicker">{d.suddenDeath ? t("fp.tie.sudden") : t("fp.tie.title")}</p>
          <h1>{t("fp.tie.for", { names: tied, role: role?.name ?? "" })}</h1>
          {role && <p className="fp-role-desc">{role.description}</p>}
          {!candidate ? (
            <>
              <p className="fp-lead">{t("fp.tie.writing")}</p>
              <Seats view={view} people={people} pending={t("fp.tie.writingState")} />
            </>
          ) : view.myDefence !== null ? (
            <>
              <p className="fp-small-head">{t("fp.tie.sent")}</p>
              <p className="fp-mine-word">{view.myDefence}</p>
              <Seats view={view} people={people} pending={t("fp.tie.writingState")} />
            </>
          ) : (
            <>
              <p className="fp-lead">{t("fp.tie.defend")}</p>
              <DefenceForm
                key={view.clockKey}
                maxLength={d.maxLength}
                secondsLeft={left}
                sending={sending}
                serverError={serverError}
                onSubmit={(word) => submit(encodeSubmitDefence(word))}
                onEdit={clearRefusal}
              />
            </>
          )}
        </>
      );
      break;
    }

    case "tieVote": {
      const tv = view.tieVote!;
      const role = roleOf(view, tv.roleId);
      const voter = tv.voterIds.includes(selfId);
      const canVote = voter && view.myTieVote === null;
      body = (
        <>
          <p className="fp-kicker">{tv.suddenDeath ? t("fp.tie.sudden") : t("fp.tie.title")}</p>
          <h1>{view.myTieVote ? t("fp.tie.voted") : t("fp.tie.voteTitle", { role: role?.name ?? "" })}</h1>
          {!voter && <p className="fp-lead">{t("fp.tie.deciding")}</p>}
          {serverError && <p className="hint">{t(serverError)}</p>}
          <Defences
            defences={tv.defences}
            people={people}
            picked={view.myTieVote}
            onVote={canVote ? (id) => submit(encodeVoteTie(id)) : undefined}
            disabled={sending}
          />
          {!canVote && <Seats view={view} people={people} pending={t("fp.tie.voting")} />}
        </>
      );
      break;
    }

    case "verdict": {
      const v = view.verdict!;
      body = (
        <>
          <VerdictCard view={view} people={people} />
          {v.winnerId === selfId && v.bonus > 0 && <p className="fp-you-scored">{t("fp.verdict.youWon", { n: v.bonus })}</p>}
          {v.scorerIds.includes(selfId) && <p className="fp-you-scored">{t("fp.reveal.youScored")}</p>}
        </>
      );
      break;
    }

    case "recap":
      body = (
        <>
          <p className="fp-kicker">{view.roles?.theme?.name}</p>
          <h1>{t("fp.recap.title")}</h1>
          <RecapList view={view} people={people} />
        </>
      );
      break;

    case "standings":
      body = (
        <>
          <h1>{t("fp.standings.title")}</h1>
          <Standings standings={view.leaderboard?.standings ?? []} people={people} />
        </>
      );
      break;

    case "final":
      body = (
        <>
          <FinalBoard final={view.final!} people={people} />
          <div className="dock">
            {isHost ? (
              <button className="primary" onClick={() => send(encodeFinish())}>
                {t("fp.backToLobby")}
              </button>
            ) : (
              <p className="status">{t("fp.waitClose")}</p>
            )}
          </div>
        </>
      );
      break;
  }

  const room = snapshot.room;
  const mine = view.standings?.standings.find((s) => s.playerId === selfId);
  return (
    // Keyed by the clock, so each phase arrives with the shared screen-in
    // motion and nothing from one phase lingers into the next.
    <main className="screen fp" key={view.clockKey} data-stage={view.stage} data-clock={view.clockKey}>
      <div className="fp-bar">
        <p className="status num">{t("fp.bar.round", { n: view.round.round, total: view.round.rounds })}</p>
        {mine && <p className="status num">{t("fp.bar.score", { n: mine.score, rank: mine.rank })}</p>}
      </div>
      <PhaseClock view={view} left={left} />
      {isHost && room && (
        <HostPanel
          playerIds={room.players.filter((p) => !p.screen).map((p) => p.id)}
          offline={room.offline}
          people={people}
          canAdvance={view.stage !== "final"}
          onNext={() => send(encodeHostNext())}
          onEnd={() => send(encodeHostEnd())}
          onRemove={actions.kickPlayer}
          open={hostOpen}
          onToggle={setHostOpen}
        />
      )}
      {body}
    </main>
  );
}

/** The chosen theme and its roles, before the matching opens. */
function RolesList({ view }: { view: View }) {
  const { t } = useT();
  const rp = view.roles;
  if (!rp) return null;
  return (
    <>
      <p className="fp-kicker">{t("fp.roles.kicker")}</p>
      <h1 className="fp-theme-title">{rp.theme?.name}</h1>
      <p className="fp-lead">{rp.theme?.description}</p>
      {rp.drawn && <p className="status">{t("fp.roles.drawn")}</p>}
      <div className="fp-roles">
        {rp.roles.map((role, i) => (
          <RoleCard key={role.id} role={role} index={i} />
        ))}
      </div>
      <p className="status">{t("fp.roles.help")}</p>
    </>
  );
}

/** Under a reveal, what this phone's own ballot said about the role. It
 * arrives with the result, never before it. */
function MyPick({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const reveal = view.reveal;
  if (!reveal) return null;
  const pick = view.ballot[reveal.roleId];
  // --n is how many bars the reveal has, so the stylesheet can time this line
  // to land after the last of them.
  const late = { "--n": reveal.tallies.length } as CSSProperties;
  if (reveal.scorerIds.includes(people.selfId)) {
    return (
      <p className="fp-you-scored fp-late" style={late}>
        {t("fp.reveal.youScored")}
      </p>
    );
  }
  return (
    <p className="status fp-late" style={late}>
      {pick ? t("fp.reveal.youSaid", { name: people.nameFor(pick) }) : t("fp.reveal.youSkipped")}
    </p>
  );
}
