import { useCallback, useState, type CSSProperties, type ReactNode } from "react";
import { useCountdown } from "../../clock/useCountdown";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { ehErrorKey } from "./errors";
import { RoundKind, ScoreReason } from "./gen/encore_pb";
import {
  encodeFinish,
  encodeHostEnd,
  encodeHostNewPrompt,
  encodeHostNext,
  encodeSetProfile,
  encodeSubmitAnswer,
  encodeSubmitGoodbye,
  encodeSubmitSpeech,
  encodeUseAdvantage,
  encodeVoteAnswer,
  encodeVoteEliminate,
  encodeVoteFinale,
} from "./messages";
import { ProfileForm, TextForm } from "./parts/Forms";
import type { People } from "./parts/people";
import {
  AnswerList,
  CastGrid,
  ElimResultCard,
  FinalBoard,
  FinaleCast,
  PlaysList,
  PromptCard,
  ReentryCard,
  ResultBanner,
} from "./parts/Show";
import { HostPanel, Person, PhaseClock, Seats } from "./parts/small";
import { advantageKeys } from "./rules";
import { useEncore } from "./useEncore";
import { accusable, isPlaying, isWaitedOn, targetsFor, type View } from "./view";
import "../../screens/lobby.css";
import "./encore.css";

// Encore House on one player's phone. The server's messages are folded into
// one View (see view.ts); this component picks the screen that view calls
// for and sends what the player does. Everything the main screen shows is
// shown here too, so the game plays fine with no main screen at all.
export function EncoreGame(props: GameViewProps) {
  const { selfId, isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useEncore(props);
  // What this phone last sent, as the step it was sent from. Until the
  // server's answer arrives it keeps a button from being pressed twice; a
  // refusal (lastError) hands the control back.
  const [sentFor, setSentFor] = useState("");
  const [hostOpen, setHostOpen] = useState(false);
  // Whether the player has reopened an answer already sent, to change it.
  const [editingFor, setEditingFor] = useState("");
  // Who the player is about to accuse, before the answer is sent: tagged with
  // the clock it was picked under, so it never outlives its round.
  const [aim, setAim] = useState({ key: "", id: "" });
  const left = useCountdown(view?.seconds ?? 0, view?.clockKey ?? "");

  const step = view
    ? [
        view.clockKey,
        view.myProfile?.tag ?? "",
        view.myProfile?.lookId ?? "",
        view.myAnswer ?? "",
        view.myTarget ?? "",
        view.myVote ?? "",
        view.myAdvantage?.targetId ?? "",
        view.myElimVote ?? "",
        view.myGoodbye ?? "",
        view.myFinaleVote ?? "",
        view.speeches[selfId] ?? "",
      ].join("|")
    : "";
  const serverError = ehErrorKey(snapshot.lastError);
  const sending = sentFor === step && serverError === null;

  // Stable, so the text form's send-on-zero effect does not re-run every
  // render.
  const submit = useCallback(
    (payload: string) => {
      setSentFor(step);
      setEditingFor("");
      send(payload);
    },
    // send is rebuilt every render by useEncore but only ever does the same
    // two calls; step is what changes the meaning of a submission.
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
  const watching = <p className="status">{t("eh.watching")}</p>;
  const pending = (key: Parameters<typeof t>[0]) => <Seats view={view} people={people} pending={t(key)} />;

  let body: ReactNode;
  switch (view.stage) {
    case "casting":
      body = (
        <>
          <h1>{t("eh.casting.title")}</h1>
          {!playing ? (
            watching
          ) : (
            <>
              <p className="status">{t("eh.casting.default")}</p>
              <ProfileForm
                casting={view.casting}
                saved={view.myProfile}
                hue={people.hueFor(selfId)}
                sending={sending}
                serverError={serverError}
                onSave={(tag, lookId) => submit(encodeSetProfile(tag, lookId))}
                onEdit={clearRefusal}
              />
            </>
          )}
          {view.myProfile && pending("eh.casting.pending")}
        </>
      );
      break;

    case "cast":
      body = (
        <>
          <h1>{t("eh.cast.title")}</h1>
          <CastGrid view={view} people={people} />
        </>
      );
      break;

    case "intro":
      body = <PromptCard view={view} people={people} />;
      break;

    case "write": {
      const round = view.round!;
      const editing = editingFor === view.clockKey;
      const accusing = round.kind === RoundKind.ACCUSATION;
      // The pick on screen: a fresh one this round, else the one sent.
      const target = aim.key === view.clockKey ? aim.id : (view.myTarget ?? "");
      if (!playing || !round.playerIds.includes(selfId)) {
        body = (
          <>
            <PromptCard view={view} people={people} withRule={false} />
            {watching}
          </>
        );
      } else if (view.myAnswer !== null && !editing) {
        body = (
          <>
            <PromptCard view={view} people={people} withRule={false} />
            <p className="eh-small-head">{t("eh.write.sent")}</p>
            {view.myTarget && <p className="eh-lead">{t("eh.accuse.accusing", { name: people.stageFor(view.myTarget) })}</p>}
            <p className="eh-mine">{view.myAnswer}</p>
            <p className="status">{t("eh.write.editHelp")}</p>
            <button className="secondary" onClick={() => setEditingFor(view.clockKey)}>
              {t("eh.write.edit")}
            </button>
            {pending("eh.write.writing")}
          </>
        );
      } else {
        body = (
          <>
            <PromptCard view={view} people={people} withRule={false} />
            {accusing && (
              <fieldset className="eh-accuse">
                <legend>{t("eh.accuse.pick")}</legend>
                <ul className="eh-targets" role="list">
                  {accusable(view, selfId, people.here).map((id) => (
                    <li key={id}>
                      <button
                        type="button"
                        className="eh-target"
                        aria-pressed={target === id}
                        onClick={() => {
                          setAim({ key: view.clockKey, id });
                          clearRefusal();
                        }}
                      >
                        <Person id={id} view={view} people={people} />
                      </button>
                    </li>
                  ))}
                </ul>
              </fieldset>
            )}
            {accusing && target === "" && <p className="status">{t("eh.accuse.pickFirst")}</p>}
            <TextForm
              key={`${view.clockKey}:${editing}`}
              id="eh-answer"
              label={accusing && target ? t("eh.accuse.label", { name: people.stageFor(target) }) : t("eh.write.label")}
              maxLength={round.maxLength}
              submitLabel={t("eh.write.send")}
              initial={view.myAnswer ?? ""}
              ready={!accusing || target !== ""}
              secondsLeft={left}
              sending={sending}
              serverError={serverError}
              onSubmit={(text) => submit(encodeSubmitAnswer(text, accusing ? target : ""))}
              onEdit={clearRefusal}
            />
          </>
        );
      }
      break;
    }

    case "answers":
      body = (
        <>
          <PromptCard view={view} people={people} withRule={false} />
          <AnswerList view={view} people={people} mode="show" />
        </>
      );
      break;

    case "vote": {
      const canVote = isWaitedOn(view, selfId) && view.myVote === null;
      body = (
        <>
          <PromptCard view={view} people={people} withRule={false} />
          <h2 className="eh-step">{view.myVote ? t("eh.vote.voted") : t("eh.vote.title")}</h2>
          {canVote && <p className="status">{t("eh.vote.help")}</p>}
          {playing && !isWaitedOn(view, selfId) && <p className="status">{t("eh.vote.nothing")}</p>}
          {serverError && <p className="hint">{t(serverError)}</p>}
          <AnswerList
            view={view}
            people={people}
            mode="vote"
            onVote={canVote ? (id) => submit(encodeVoteAnswer(id)) : undefined}
            disabled={sending}
          />
          {!canVote && pending("eh.vote.voting")}
        </>
      );
      break;
    }

    case "result": {
      const r = view.result!;
      const mineVotes = r.results.find((x) => x.answerId === view.myEntry)?.votes ?? 0;
      body = (
        <>
          <ResultBanner view={view} people={people} />
          {view.myAdvantage && (
            <p className="eh-you-won">{t("eh.result.youWon", { advantage: t(advantageKeys(view.myAdvantage.advantage).name) })}</p>
          )}
          {view.myEntry && <p className="eh-you-scored">{t("eh.result.yourVotes", { n: mineVotes })}</p>}
          {r.bonusIds.includes(selfId) && <p className="eh-you-scored">{t("eh.result.yourBonus")}</p>}
          <AnswerList view={view} people={people} mode="result" />
        </>
      );
      break;
    }

    case "advantage": {
      const ap = view.advantage!;
      const keys = advantageKeys(ap.advantage);
      const holding = view.myAdvantage !== null && ap.holderIds.includes(selfId);
      if (holding && view.myAdvantage!.targetId === "") {
        const targets = targetsFor(ap.advantage, selfId, people.here.filter((id) => view.casting.playerIds.includes(id)));
        body = (
          <>
            <p className="eh-kicker">{t(keys.name)}</p>
            <h1>{t(keys.pick)}</h1>
            <p className="status">{t(keys.help)}</p>
            {serverError && <p className="hint">{t(serverError)}</p>}
            <ul className="eh-targets" role="list">
              {targets.map((id) => (
                <li key={id}>
                  <button
                    className="eh-target"
                    disabled={sending}
                    aria-label={t("eh.adv.useOn", { name: people.stageFor(id) })}
                    onClick={() => submit(encodeUseAdvantage(id))}
                  >
                    <Person id={id} view={view} people={people} />
                  </button>
                </li>
              ))}
            </ul>
          </>
        );
      } else if (holding) {
        body = (
          <>
            <p className="eh-kicker">{t(keys.name)}</p>
            <h1>{t("eh.adv.used")}</h1>
            <Person id={view.myAdvantage!.targetId} view={view} people={people} />
            {pending("eh.adv.choosing")}
          </>
        );
      } else {
        body = (
          <>
            <p className="eh-kicker">{t(keys.name)}</p>
            <h1>{t("eh.adv.waiting", { names: people.list(ap.holderIds.map(people.stageFor)), advantage: t(keys.name) })}</h1>
            <p className="status">{t(keys.help)}</p>
            {pending("eh.adv.choosing")}
          </>
        );
      }
      break;
    }

    case "elimVote":
      body = <ElimVote view={view} people={people} sending={sending} serverError={serverError} onVote={(id) => submit(encodeVoteEliminate(id))} />;
      break;

    case "elimResult":
      body = (
        <>
          <ElimResultCard view={view} people={people} />
          {view.elimResult?.eliminatedId === selfId && <p className="eh-you-out">{t("eh.elimResult.you")}</p>}
        </>
      );
      break;

    case "goodbye": {
      const g = view.goodbye!;
      if (g.playerId !== selfId) {
        body = (
          <>
            <h1>{t("eh.goodbye.waiting", { name: people.stageFor(g.playerId) })}</h1>
            {pending("eh.write.writing")}
          </>
        );
      } else if (view.myGoodbye !== null) {
        body = (
          <>
            <h1>{t("eh.goodbye.title")}</h1>
            <p className="eh-small-head">{t("eh.goodbye.sent")}</p>
            <p className="eh-mine">{view.myGoodbye}</p>
          </>
        );
      } else {
        body = (
          <>
            <h1>{t("eh.goodbye.title")}</h1>
            <p className="status">{t("eh.goodbye.help")}</p>
            <TextForm
              key={view.clockKey}
              id="eh-goodbye"
              label={t("eh.goodbye.label")}
              maxLength={g.maxLength}
              submitLabel={t("eh.goodbye.send")}
              secondsLeft={left}
              sending={sending}
              serverError={serverError}
              onSubmit={(text) => submit(encodeSubmitGoodbye(text))}
              onEdit={clearRefusal}
            />
          </>
        );
      }
      break;
    }

    case "reentry":
      body = <ReentryCard view={view} people={people} />;
      break;

    case "finaleVote": {
      const fv = view.finaleVote!;
      const canVote = isWaitedOn(view, selfId) && view.myFinaleVote === null;
      body = (
        <>
          <p className="eh-kicker">{t("eh.finale.kicker")}</p>
          <h1>{view.myFinaleVote ? t("eh.elim.voted") : t("eh.finale.title")}</h1>
          {canVote && <p className="status">{t("eh.finale.help", { n: fv.pointsPerVote })}</p>}
          {serverError && <p className="hint">{t(serverError)}</p>}
          {canVote ? (
            <ul className="eh-targets" role="list">
              {fv.contestants
                .filter((c) => c.playerId !== selfId && people.here.includes(c.playerId))
                .map((c) => (
                  <li key={c.playerId}>
                    <button
                      className="eh-target"
                      disabled={sending}
                      aria-label={t("eh.finale.voteFor", { name: people.stageFor(c.playerId) })}
                      onClick={() => submit(encodeVoteFinale(c.playerId))}
                    >
                      <Person id={c.playerId} view={view} people={people} />
                    </button>
                  </li>
                ))}
            </ul>
          ) : (
            <>
              {view.myFinaleVote && (
                <p className="eh-picked">
                  {t("eh.vote.picked")}: {people.stageFor(view.myFinaleVote)}
                </p>
              )}
              {!playing && <FinaleCast view={view} people={people} />}
              {pending("eh.vote.voting")}
            </>
          )}
        </>
      );
      break;
    }

    case "final": {
      const winner = view.final?.winnerIds.includes(selfId) ?? false;
      const spoken = view.speeches[selfId] !== undefined;
      body = (
        <>
          <FinalBoard view={view} people={people} />
          {winner && !spoken && (
            // --count, so the box waits for the reveal like the title does.
            <section className="eh-speech-form" style={{ "--count": view.final?.standings.length ?? 0 } as CSSProperties}>
              <h2 className="eh-step">{t("eh.speech.title")}</h2>
              <p className="status">{t("eh.speech.help")}</p>
              <TextForm
                id="eh-speech"
                label={t("eh.speech.label")}
                maxLength={view.final?.maxSpeechLength ?? 0}
                submitLabel={t("eh.speech.send")}
                docked={false}
                autoFocus={false}
                secondsLeft={null}
                sending={sending}
                serverError={serverError}
                onSubmit={(text) => submit(encodeSubmitSpeech(text))}
                onEdit={clearRefusal}
              />
            </section>
          )}
          <div className="dock">
            {isHost ? (
              <button className="primary" onClick={() => send(encodeFinish())}>
                {t("eh.backToLobby")}
              </button>
            ) : (
              <p className="status">{t("eh.waitClose")}</p>
            )}
          </div>
        </>
      );
      break;
    }
  }

  const room = snapshot.room;
  const round = view.round;
  return (
    // Keyed by the clock, so each phase arrives with the shared screen-in
    // motion and nothing from one phase lingers into the next.
    <main className="screen eh" key={view.clockKey} data-stage={view.stage} data-clock={view.clockKey}>
      <div className="eh-bar">
        <p className="status num">
          {round ? t("eh.bar.round", { n: round.round, total: round.rounds }) : t("eh.bar.casting")}
        </p>
        {view.myScore && view.stage !== "final" && <p className="eh-bar-score num">{t("eh.bar.score", { n: view.myScore.score })}</p>}
      </div>
      {view.cast[selfId] && view.stage !== "cast" && view.stage !== "final" && (
        <div className="eh-me">
          <Person id={selfId} view={view} people={people} />
          <span className="eh-me-tag">{view.cast[selfId].tag}</span>
        </div>
      )}
      <PhaseClock view={view} left={left} />
      {isHost && room && (
        <HostPanel
          playerIds={room.players.filter((p) => !p.screen).map((p) => p.id)}
          offline={room.offline}
          people={people}
          canAdvance={view.stage !== "final"}
          onNewPrompt={view.stage === "intro" || view.stage === "write" ? () => send(encodeHostNewPrompt()) : undefined}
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

interface ElimProps {
  view: View;
  people: People;
  sending: boolean;
  serverError: ReturnType<typeof ehErrorKey>;
  onVote: (playerId: string) => void;
}

/** The secret elimination ballot: the advantages in play, then a button per
 * contestant who can be voted out, never yourself. */
function ElimVote({ view, people, sending, serverError, onVote }: ElimProps) {
  const { t } = useT();
  const ev = view.elim!;
  const self = people.selfId;
  const blocked = ev.blockedIds.includes(self);
  const canVote = isWaitedOn(view, self) && view.myElimVote === null;
  // A Point Swap or a Bonus this phone was part of: its new score, privately.
  const touched = ev.plays.some((p) => p.playerId === self || p.targetId === self);
  const news =
    touched && view.myScore?.reason === ScoreReason.SWAP
      ? t("eh.adv.swapped", { n: view.myScore.score })
      : touched && view.myScore?.reason === ScoreReason.BONUS
        ? t("eh.adv.bonused", { n: view.myScore.score })
        : null;

  return (
    <>
      {ev.runoff && <p className="eh-kicker eh-hot">{t("eh.elim.runoff")}</p>}
      <h1>{view.myElimVote ? t("eh.elim.voted") : ev.runoff ? t("eh.elim.runoffTitle") : t("eh.elim.title")}</h1>
      {news && <p className="eh-you-scored">{news}</p>}
      {!ev.runoff && <PlaysList plays={ev.plays} people={people} />}
      {blocked && <p className="eh-you-out">{t("eh.elim.blocked")}</p>}
      {canVote && <p className="status">{t("eh.elim.help")}</p>}
      {view.myElimVote && <p className="status">{t("eh.elim.votedHelp")}</p>}
      {serverError && <p className="hint">{t(serverError)}</p>}
      {canVote ? (
        <ul className="eh-targets" role="list">
          {ev.candidateIds
            .filter((id) => id !== self && people.here.includes(id))
            .map((id) => (
              <li key={id}>
                <button
                  className="eh-target"
                  disabled={sending}
                  aria-label={t("eh.elim.voteFor", { name: people.stageFor(id) })}
                  onClick={() => onVote(id)}
                >
                  <Person id={id} view={view} people={people} />
                  {ev.protectedIds.includes(id) && <span className="eh-safe">{t("eh.elim.safe")}</span>}
                </button>
              </li>
            ))}
        </ul>
      ) : (
        <>
          {view.myElimVote && (
            <p className="eh-picked">
              {t("eh.vote.picked")}: {people.stageFor(view.myElimVote)}
            </p>
          )}
          <Seats view={view} people={people} pending={t("eh.elim.voting")} />
        </>
      )}
    </>
  );
}
