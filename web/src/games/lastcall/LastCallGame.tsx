import { useState, type ReactNode } from "react";
import { useCountdown } from "../../clock/useCountdown";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { lcErrorKey } from "./errors";
import { PhoneFloor } from "./floor/PhoneFloor";
import { Ending, FloorReason, type QuestionReveal } from "./gen/lastcall_pb";
import {
  encodeFinish,
  encodeHostEnd,
  encodeHostNext,
  encodeHostPause,
  encodeHostResume,
  encodeMove,
  encodePick,
  encodeSelection,
} from "./messages";
import { DarkNote, OptionKey, Picker, TurnNews } from "./parts/Escape";
import { FloorAside, FloorResults } from "./parts/FloorResults";
import type { People } from "./parts/people";
import { Faces, HostPanel, PhoneClock, Waiting } from "./parts/small";
import { Standings } from "./parts/Standings";
import { Track } from "./parts/Track";
import { BODY_OPTIONS, challengeName } from "./rules";
import { useLastCall } from "./useLastCall";
import { isAlive, isPlaying, moneyOf, trackOf, type View } from "./view";
import "../../screens/lobby.css";
import "./lastcall.css";

// Last Call on one player's phone. The server's messages are folded into one
// View (see view.ts); this component picks the screen that view calls for and
// sends what the player does. Every question and result is shown here too, so
// the game plays fine with no main screen at all.
export function LastCallGame(props: GameViewProps) {
  const { selfId, isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useLastCall(props);
  // What this phone last sent, as the step it was sent from. Until the
  // server's answer arrives it keeps a button from being pressed twice; a
  // refusal (lastError) hands the control back.
  const [sentFor, setSentFor] = useState("");
  const [hostOpen, setHostOpen] = useState(false);
  const left = useCountdown(view?.seconds ?? 0, view?.clockKey ?? "");

  if (!view) return null;

  const step = [view.phaseKey, view.mySum?.index, view.myBet !== null].join("|");
  const errorKey = lcErrorKey(snapshot.lastError);
  const sending = sentFor === step && snapshot.lastError === null;
  const submit = (payload: string) => {
    setSentFor(step);
    send(payload);
  };

  const playing = isPlaying(view, selfId);
  const alive = isAlive(view, selfId);
  const watching = <p className="status">{t("lc.watching")}</p>;
  const { stage } = view;

  let body: ReactNode;
  switch (stage.name) {
    case "intro":
      body = (
        <div className="lc-center">
          <p className="lc-small-head">{t("lc.intro.kicker")}</p>
          <h1 className="lc-title">{t("game.lastcall.name")}</h1>
          <Faces ids={view.playerIds} view={view} people={people} />
          <p className="lc-lead num">{t("lc.intro.alive", { n: view.playerIds.length })}</p>
          <p className="status num">{t("lc.intro.rounds", { min: stage.msg.minRounds, max: stage.msg.maxRounds })}</p>
        </div>
      );
      break;

    case "question": {
      const q = stage.msg;
      const head = (
        <>
          <p className="lc-small-head">{q.category}</p>
          <h1>{q.question}</h1>
        </>
      );
      if (!playing) {
        body = (
          <>
            {head}
            {watching}
          </>
        );
      } else if (view.myPick !== null) {
        body = (
          <>
            {head}
            <p className="lc-small-head">{t("lc.q.yours")}</p>
            <p className="lc-mine">{q.answers[view.myPick]}</p>
            <Waiting view={view} people={people} />
          </>
        );
      } else {
        body = (
          <>
            {head}
            {errorKey && <p className="hint">{t(errorKey)}</p>}
            <div className="lc-answers" role="group" aria-label={t("lc.q.answers")}>
              {q.answers.map((a, i) => (
                <button key={i} className="lc-answer" disabled={sending || view.paused} onClick={() => submit(encodePick(i))}>
                  {a}
                </button>
              ))}
            </div>
          </>
        );
      }
      break;
    }

    case "reveal":
      body = <PhoneReveal view={view} reveal={stage.msg} people={people} playing={playing} />;
      break;

    case "floorIntro": {
      const m = stage.msg;
      const showdown = m.reason === FloorReason.SHOWDOWN;
      const name = challengeName(m.challenge);
      body = (
        <div className="lc-center">
          <p className="lc-small-head lc-danger">{showdown ? t("lc.floor.showdown") : t("lc.floor.title")}</p>
          <h1 className="lc-title">{t(`lc.ch.${name}`)}</h1>
          <p className="lc-lead">{showdown ? t("lc.how.showdown") : t(`lc.how.${name}`)}</p>
          {m.target > 0 && m.atRiskIds.includes(selfId) && <p className="lc-target num">{t("lc.floor.target", { n: m.target })}</p>}
          <h2>{t("lc.floor.atRisk")}</h2>
          <Faces ids={m.atRiskIds} view={view} people={people} />
          {playing && (
            <p className={m.atRiskIds.includes(selfId) ? "lc-stakes" : "status"}>
              {m.atRiskIds.includes(selfId) ? t("lc.floor.youRisk") : t("lc.floor.youSafe")}
            </p>
          )}
        </div>
      );
      break;
    }

    case "floor":
      body = playing ? (
        <PhoneFloor
          step={stage.msg}
          view={view}
          people={people}
          left={left}
          sending={sending}
          errorKey={errorKey}
          onMove={(move) => submit(encodeMove(move))}
        />
      ) : (
        watching
      );
      break;

    case "floorReveal": {
      const m = stage.msg;
      const mine = m.results.find((r) => r.playerId === selfId);
      const bet = m.bets.find((b) => b.playerId === selfId);
      const deaths = m.results.filter((r) => r.died).length;
      const summary = deaths > 0 ? t("lc.fr.deaths", { n: deaths }) : t("lc.fr.nobody");
      body = (
        <>
          <p className="lc-small-head">{t(`lc.ch.${challengeName(m.challenge)}`)}</p>
          <h1 className="lc-title" data-died={mine?.died}>
            {mine ? (mine.died ? t("lc.fr.youDied") : t("lc.fr.youLived")) : summary}
          </h1>
          {mine?.died && <p className="lc-lead">{t("lc.fr.ghostNow")}</p>}
          {bet && <p className="lc-lead">{bet.won ? t("lc.fr.betWon") : t("lc.fr.betLost")}</p>}
          {m.prompt && <p className="status">{m.prompt}</p>}
          <FloorResults reveal={m} people={people} />
          <FloorAside reveal={m} people={people} />
        </>
      );
      break;
    }

    case "results": {
      const m = stage.msg;
      body = (
        <>
          <h1>{t("lc.results.title")}</h1>
          {m.revivedId && <p className="lc-lead">{t("lc.results.revived", { name: people.nameFor(m.revivedId) })}</p>}
          {m.showdownNext && <p className="lc-lead">{t("lc.results.showdown")}</p>}
          {m.escapeNext && <p className="lc-lead">{t("lc.results.escape")}</p>}
          <Standings standings={m.standings} people={people} />
        </>
      );
      break;
    }

    case "escapeIntro":
      body = (
        <>
          <h1 className="lc-title">{t("lc.escape.title")}</h1>
          {playing && (
            <p className="lc-lead">
              {alive ? t("lc.escape.howBody") : t("lc.escape.howGhost", { name: people.nameFor(view.alive[0] ?? "") })}
            </p>
          )}
          <PhoneTrack view={view} people={people} />
          <p className="status">{t("lc.escape.how")}</p>
        </>
      );
      break;

    case "escape": {
      const q = stage.msg;
      const caught = q.runners.find((r) => r.playerId === selfId)?.caught ?? false;
      let act: ReactNode;
      if (!playing) act = watching;
      else if (caught) act = <p className="lc-lead">{t("lc.escape.caught")}</p>;
      else if (view.mySelection) {
        act = (
          <>
            <p className="lc-small-head">{t("lc.escape.done")}</p>
            <p className="lc-mine">
              {view.mySelection.length > 0 ? view.mySelection.map((i) => q.options[i]).join(", ") : t("lc.escape.doneNone")}
            </p>
            <Waiting view={view} people={people} />
          </>
        );
      } else {
        act = (
          <>
            {errorKey && <p className="hint">{t(errorKey)}</p>}
            <Picker question={q} alive={alive} left={left} blocked={sending || view.paused} onSend={(s) => submit(encodeSelection(s))} />
          </>
        );
      }
      body = (
        <>
          <PhoneTrack view={view} people={people} />
          <DarkNote step={q.darkStep} />
          <h1>{q.category}</h1>
          {act}
        </>
      );
      break;
    }

    case "escapeResults": {
      const m = stage.msg;
      const move = m.moves.find((x) => x.playerId === selfId);
      // Who had the body while the options were up, and so judged only two.
      const judged = view.before.find((r) => r.playerId === selfId)?.alive ? BODY_OPTIONS : undefined;
      body = (
        <>
          {move && <h1>{move.gained > 0 ? t("lc.escape.steps", { n: move.gained }) : t("lc.escape.stood")}</h1>}
          <TurnNews results={m} people={people} />
          <PhoneTrack view={view} people={people} />
          <p className="lc-small-head">{m.category}</p>
          <OptionKey results={m} count={judged} />
        </>
      );
      break;
    }

    case "over": {
      const m = stage.msg;
      const won = m.winnerId !== "" && m.winnerId === selfId;
      const dark = m.ending === Ending.DARK;
      const name = people.nameFor(m.winnerId);
      let title = t("lc.over.nobody");
      if (won) title = dark ? t("lc.over.youWinDark") : t("lc.over.youWin");
      else if (m.winnerId) title = dark ? t("lc.over.winnerDark", { name }) : t("lc.over.winner", { name });
      body = (
        <>
          <h1 className="lc-title" data-won={m.winnerId !== ""}>
            {title}
          </h1>
          {m.ending === Ending.EARLY && <p className="lc-lead">{t("lc.over.earlyNote")}</p>}
          {dark && <p className="lc-lead">{t("lc.over.darkNote")}</p>}
          <p className="status">{m.line}</p>
          <Standings standings={m.standings} people={people} correct />
          <div className="dock">
            {isHost ? (
              <button className="primary" onClick={() => send(encodeFinish())}>
                {t("lc.backToLobby")}
              </button>
            ) : (
              <p className="status">{t("lc.waitClose")}</p>
            )}
          </div>
        </>
      );
      break;
    }
  }

  const room = snapshot.room;
  const escaping = stage.name.startsWith("escape");
  return (
    // Keyed by the phase (not the clock, which a pause changes), so each
    // phase arrives with the shared screen-in motion and nothing from one
    // phase lingers into the next.
    <main className="screen lc" key={view.phaseKey} data-stage={stage.name} data-clock={view.clockKey} data-paused={view.paused}>
      <div className="lc-bar">
        <p className="status num">
          {escaping ? t("lc.bar.escape") : view.round > 0 && t("lc.bar.round", { n: view.round, total: view.maxRounds })}
        </p>
        {playing && stage.name !== "over" && (
          <p className="lc-me" data-life={alive ? "alive" : "ghost"}>
            <span>{alive ? t("lc.alive") : t("lc.ghost")}</span>
            <span className="num">{people.money(moneyOf(view, selfId))}</span>
          </p>
        )}
      </div>
      <PhoneClock view={view} left={left} />
      {isHost && room && (
        <HostPanel
          playerIds={room.players.filter((p) => !p.screen).map((p) => p.id)}
          offline={room.offline}
          people={people}
          view={view}
          onNext={() => send(encodeHostNext())}
          onPause={() => send(encodeHostPause())}
          onResume={() => send(encodeHostResume())}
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

/** The track as this phase has it. */
function PhoneTrack({ view, people }: { view: View; people: People }) {
  return <Track {...trackOf(view)} people={people} />;
}

/** The answer, and what it means for this player first of all. */
function PhoneReveal({ view, reveal, people, playing }: { view: View; reveal: QuestionReveal; people: People; playing: boolean }) {
  const { t } = useT();
  const mine = reveal.picks.find((p) => p.playerId === people.selfId);
  const down = reveal.atRiskIds.includes(people.selfId);
  const streak = reveal.reason === FloorReason.STREAK;
  let fate = t("lc.reveal.youSafe");
  if (down) fate = streak ? t("lc.reveal.youDownStreak") : t("lc.reveal.youDown");
  else if (!isAlive(view, people.selfId)) fate = t("lc.reveal.youGhost");
  return (
    <>
      <p className="lc-small-head">{view.question?.question}</p>
      {mine && (
        <h1 className="lc-title" data-died={down && !streak}>
          {mine.correct ? t("lc.reveal.right") : mine.answer < 0 ? t("lc.reveal.none") : t("lc.reveal.wrong")}
          {mine.correct && <span className="lc-money num"> +{people.money(reveal.reward)}</span>}
        </h1>
      )}
      {playing && (down || !mine?.correct) && <p className="lc-lead">{fate}</p>}
      <section>
        <h2>{t("lc.reveal.was")}</h2>
        <p className="lc-mine">{view.question?.answers[reveal.correct]}</p>
        <p className="status">{reveal.explanation}</p>
      </section>
      {reveal.atRiskIds.length > 0 ? (
        <section>
          <h2 className="lc-danger">{streak ? t("lc.reveal.streak") : t("lc.reveal.down")}</h2>
          <Faces ids={reveal.atRiskIds} view={view} people={people} />
        </section>
      ) : (
        <p className="lc-lead">{t("lc.reveal.nobodyDown")}</p>
      )}
    </>
  );
}
