import { useState, type CSSProperties, type ReactNode } from "react";
import { useCountdown } from "../../clock/useCountdown";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { wwErrorKey } from "./errors";
import {
  encodeCastVote,
  encodeFinish,
  encodeHostEnd,
  encodeHostNext,
  encodeHostPause,
  encodeHostRestartRound,
  encodeHostResume,
  encodeSaveDraft,
  encodeSubmitAnswer,
  encodeSubmitWarmup,
} from "./messages";
import { Builder } from "./parts/Builder";
import { AnswerReveal, FinalBoard, Ledger, Standings } from "./parts/Reveal";
import { HostPanel, PhoneClock, Seats } from "./parts/small";
import { AnswerTiles } from "./parts/Tiles";
import { WarmupForm } from "./parts/Warmup";
import { roundName } from "./rules";
import { useWordWorks } from "./useWordWorks";
import { earnedFrom, isPlaying, type View } from "./view";
import "../../screens/lobby.css";
import "./wordworks.css";

// WordWorks on one player's phone. The server's messages are folded into one
// View (see view.ts); this component picks the screen that view calls for and
// sends what the player does. Every answer and result is shown here too, so
// the game plays fine with no main screen at all, players in different rooms
// included.
export function WordWorksGame(props: GameViewProps) {
  const { selfId, isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useWordWorks(props);
  // What this phone last sent, as the step it was sent from. Until the
  // server's answer arrives it keeps a button from being pressed twice; a
  // refusal (lastError) hands the control back.
  const [sentFor, setSentFor] = useState("");
  const [hostOpen, setHostOpen] = useState(false);
  const left = useCountdown(view?.seconds ?? 0, view?.clockKey ?? "");

  if (!view) return null;

  const step = `${view.phaseKey}:${view.responses.join("|")}:${view.myAnswer ? "a" : ""}:${view.myVote ?? ""}`;
  const serverError = wwErrorKey(snapshot.lastError);
  const sending = sentFor === step && serverError === null;
  const submit = (payload: string) => {
    setSentFor(step);
    send(payload);
  };

  const playing = isPlaying(view, selfId);
  const watching = <p className="status">{t("ww.watching")}</p>;
  const waiting = (
    <>
      <p className="ww-lead">{t("ww.waitOthers")}</p>
      <Seats view={view} people={people} />
    </>
  );

  let body: ReactNode;
  switch (view.stage) {
    case "intro":
      body = <PhoneIntro view={view} />;
      break;

    case "warmup": {
      if (!playing) body = watching;
      else if (!view.warmup || view.icebreakers.length === 0) body = <p className="status">{t("ww.loading")}</p>;
      else if (view.responses.every((r) => r !== null)) {
        body = (
          <>
            <h1>{t("ww.warmup.allSent")}</h1>
            {view.icebreakers.map((p, i) => (
              <div key={i} className="ww-icebreaker" data-sent="true">
                <p className="ww-icebreaker-prompt">{p}</p>
                <p className="ww-mine">{view.responses[i]}</p>
              </div>
            ))}
            {waiting}
          </>
        );
      } else {
        body = (
          <>
            <h1>{t("ww.warmup.title")}</h1>
            <p className="ww-lead">{t("ww.warmup.lead")}</p>
            <WarmupForm
              key={view.phaseKey}
              phase={view.warmup}
              icebreakers={view.icebreakers}
              responses={view.responses}
              secondsLeft={left}
              paused={view.paused}
              serverError={serverError}
              onSend={(i, text) => submit(encodeSubmitWarmup(i, text))}
              onEdit={actions.clearError}
            />
          </>
        );
      }
      break;
    }

    case "pool":
      body = (
        <div className="ww-pool-beat">
          <h1>{t("ww.pool.title")}</h1>
          <p className="ww-lead">{t("ww.pool.lead")}</p>
          <p className="ww-confetti" aria-hidden="true">
            {view.words.slice(0, 18).map((w, i) => (
              <span key={i} className="ww-tile" data-kind="word" style={{ "--i": i } as CSSProperties}>
                {w}
              </span>
            ))}
          </p>
        </div>
      );
      break;

    case "answer": {
      const phase = view.answer!;
      const head = (
        <>
          <p className="ww-small-head num">{t("ww.answer.kicker", { n: phase.promptIndex, total: phase.prompts })}</p>
          <h1 className="ww-prompt">{phase.prompt}</h1>
        </>
      );
      if (!playing) body = watching;
      else if (view.myAnswer) {
        body = (
          <>
            {head}
            <h2>{t("ww.answer.locked")}</h2>
            <p className="ww-mine">{view.myAnswer.text}</p>
            {view.myAnswer.auto && <p className="status">{t("ww.answer.auto")}</p>}
            {waiting}
          </>
        );
      } else if (!view.pool) body = <p className="status">{t("ww.loading")}</p>;
      else if (view.pool.tiles.length === 0) body = <p className="status">{t("ww.answer.noPool")}</p>;
      else {
        body = (
          <>
            {head}
            <Builder
              key={view.phaseKey}
              phase={phase}
              pool={view.pool}
              saved={view.draft}
              paused={view.paused}
              sending={sending}
              serverError={serverError}
              onDraft={(ids) => send(encodeSaveDraft(ids))}
              onSubmit={(ids) => submit(encodeSubmitAnswer(ids))}
            />
          </>
        );
      }
      break;
    }

    case "vote": {
      const vote = view.vote!;
      body = (
        <>
          <p className="ww-small-head">{vote.prompt}</p>
          <h1>{view.myVote ? t("ww.vote.done") : t("ww.vote.title")}</h1>
          <p className="status num">{t("ww.votedCount", { n: view.voted, total: view.voters })}</p>
          {vote.changesAllowed && playing && <p className="status">{t("ww.vote.changes")}</p>}
          {serverError && <p className="hint">{t(serverError)}</p>}
          <ul className="ww-ballot" role="list">
            {vote.answers.map((a) => {
              const own = a.id === view.ownAnswer;
              const mine = a.id === view.myVote;
              const canVote = playing && !own && !mine && (!view.myVote || vote.changesAllowed);
              return (
                <li key={a.id} className="ww-ballot-row" data-own={own} data-picked={mine}>
                  <div className="ww-ballot-head">
                    <span className="ww-letter" aria-hidden="true">
                      {a.id}
                    </span>
                    {a.authorId && <span className="status">{t("ww.vote.by", { name: people.nameFor(a.authorId) })}</span>}
                  </div>
                  <AnswerTiles tiles={a.tiles} text={a.text} />
                  {own ? (
                    <p className="status">{t("ww.vote.yours")}</p>
                  ) : mine ? (
                    <p className="ww-picked">{t("ww.vote.picked")}</p>
                  ) : (
                    canVote && (
                      <button
                        className={view.myVote ? "secondary" : "primary"}
                        disabled={sending || view.paused}
                        onClick={() => submit(encodeCastVote(a.id))}
                      >
                        {view.myVote ? t("ww.vote.change", { letter: a.id }) : t("ww.vote.for", { letter: a.id })}
                      </button>
                    )
                  )}
                </li>
              );
            })}
          </ul>
        </>
      );
      break;
    }

    case "results": {
      const results = view.results!;
      // Best first on a phone; the main screen builds up to it instead.
      const shown = [...results.results].reverse();
      body = (
        <>
          <p className="ww-small-head">{results.prompt}</p>
          <h1>{t("ww.results.title")}</h1>
          {playing && <p className="ww-lead num">{t("ww.results.earned", { n: earnedFrom(results, selfId) })}</p>}
          {shown.length === 0 && <p className="status">{t("ww.results.empty")}</p>}
          {results.voteSkipped && shown.length > 0 && <p className="status">{t("ww.results.skipped")}</p>}
          {shown.map((r, i) => (
            <AnswerReveal key={r.answer?.id ?? i} result={r} people={people} index={i} />
          ))}
          <Ledger lines={results.ledger} people={people} />
        </>
      );
      break;
    }

    case "standings":
      body = (
        <>
          <h1>{t("ww.standings.title")}</h1>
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
                {t("ww.backToLobby")}
              </button>
            ) : (
              <p className="status">{t("ww.waitClose")}</p>
            )}
          </div>
        </>
      );
      break;
  }

  const room = snapshot.room;
  const mine = view.standings?.standings.find((s) => s.playerId === selfId);
  return (
    // Keyed by the phase (not the clock, which a pause changes), so each
    // phase arrives with the shared screen-in motion and nothing from one
    // phase lingers into the next.
    <main className="screen ww" key={view.phaseKey} data-stage={view.stage} data-clock={view.clockKey} data-paused={view.paused}>
      <div className="ww-bar">
        <p className="status num">{t("ww.bar.round", { n: view.intro.round, total: view.intro.rounds })}</p>
        {mine && <p className="status num">{t("ww.bar.score", { n: mine.score, rank: mine.rank })}</p>}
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
          onRestart={() => send(encodeHostRestartRound())}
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

/** The round's title card. */
function PhoneIntro({ view }: { view: View }) {
  const { t } = useT();
  const name = roundName(view.intro.category);
  return (
    <div className="ww-intro">
      <p className="ww-small-head num">{t("ww.bar.round", { n: view.intro.round, total: view.intro.rounds })}</p>
      <h1 className="ww-intro-title">{t(`ww.round.${name}`)}</h1>
      <p className="ww-lead">{t(`ww.intro.${name}`)}</p>
      <p className="status num">{t("ww.intro.prompts", { n: view.intro.prompts })}</p>
      {view.intro.restarts > 0 && <p className="ww-badge">{t("ww.intro.restarted")}</p>}
    </div>
  );
}
