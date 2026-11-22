import { useCallback, useState, type ReactNode } from "react";
import { useCountdown } from "../../clock/useCountdown";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { mdErrorKey } from "./errors";
import { RoundKind } from "./gen/meltdown_pb";
import {
  encodeCastVote,
  encodeFinish,
  encodeHostEnd,
  encodeHostNext,
  encodePickPicture,
  encodeSubmitAnswer,
  encodeSubmitTwist,
} from "./messages";
import { PictureView } from "./parts/PictureView";
import { PostCard } from "./parts/PostCard";
import { FinalBoard, RevealedPost } from "./parts/Reveal";
import { HostPanel, PhoneClock, Seats } from "./parts/small";
import { Standings } from "./parts/Standings";
import { TextForm } from "./parts/TextForm";
import { useMeltdown } from "./useMeltdown";
import { isPlaying, roundName, type View } from "./view";
import "../../screens/lobby.css";
import "./meltdown.css";

// Internet Meltdown on one player's phone. The server's messages are folded
// into one View (see view.ts); this component picks the screen that view calls
// for and sends what the player does. Every post is shown here too, so the game
// plays fine with no main screen at all, players in different rooms included.
export function MeltdownGame(props: GameViewProps) {
  const { selfId, isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useMeltdown(props);
  // What this phone last sent, as the step it was sent from. Until the
  // server's answer arrives it keeps a button from being pressed twice; a
  // refusal (lastError) hands the control back.
  const [sentFor, setSentFor] = useState("");
  const [hostOpen, setHostOpen] = useState(false);
  // The twist being typed, for the live preview, and which phase it belongs to.
  const [draft, setDraft] = useState({ clock: "", text: "" });
  const left = useCountdown(view?.seconds ?? 0, view?.clockKey ?? "");

  const step = view
    ? `${view.clockKey}:${view.myAnswer ?? ""}:${view.myPick ?? ""}:${view.myTwist ?? ""}:${view.myVote ?? ""}`
    : "";
  const serverError = mdErrorKey(snapshot.lastError);
  const sending = sentFor === step && serverError === null;

  // Stable, so the form's send-on-zero effect does not re-run every render.
  const submit = useCallback(
    (payload: string) => {
      setSentFor(step);
      send(payload);
    },
    // send is rebuilt every render by useMeltdown but only ever does the same
    // two calls; step is what changes the meaning of a submission.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [step],
  );
  // Editing after a refusal hands the form back for good. Clearing the error
  // alone is not enough: sentFor still matches this step, so with the error
  // gone `sending` turns true again and the button stays disabled until the
  // phase ends. Guarded, so typing during an ordinary send can't re-arm it.
  const refused = serverError !== null;
  const edit = useCallback(
    (text: string) => {
      setDraft({ clock: view?.clockKey ?? "", text });
      if (refused) setSentFor("");
      actions.clearError();
    },
    [actions, view?.clockKey, refused],
  );

  if (!view) return null;

  const playing = isPlaying(view, selfId);
  const picture = view.intro.kind === RoundKind.PICTURE;
  const watching = <p className="status">{t("md.watching")}</p>;
  const waiting = (
    <>
      <p className="md-lead">{t("md.waitOthers")}</p>
      <Seats view={view} people={people} />
    </>
  );

  let body: ReactNode;
  switch (view.stage) {
    case "intro":
      body = <PhoneIntro view={view} />;
      break;

    case "answer":
      if (!playing) body = watching;
      else if (view.myAnswer !== null) {
        body = (
          <>
            <h1>{t("md.answer.locked")}</h1>
            <p className="md-question">{view.question}</p>
            <p className="md-mine">{view.myAnswer}</p>
            {waiting}
          </>
        );
      } else if (!view.question) body = <p className="status">{t("md.loading")}</p>;
      else {
        body = (
          <>
            <p className="md-small-head">{t("md.answer.kicker")}</p>
            <h1 className="md-question-big">{view.question}</h1>
            <TextForm
              key={view.clockKey}
              id="md-answer"
              label={t("md.answer.label")}
              maxLength={view.maxLength}
              submitLabel={t("md.answer.submit")}
              secondsLeft={left}
              sending={sending}
              serverError={serverError}
              onSubmit={(text) => submit(encodeSubmitAnswer(text))}
              onEdit={edit}
            />
          </>
        );
      }
      break;

    case "pick":
      if (!playing) body = watching;
      else if (view.myPick) {
        const chosen = view.pictures.find((p) => p.id === view.myPick);
        body = (
          <>
            <h1>{t("md.pick.locked")}</h1>
            {chosen && <PictureView picture={chosen} className="md-picture-hero" />}
            {waiting}
          </>
        );
      } else {
        body = (
          <>
            <h1>{t("md.pick.title")}</h1>
            <p className="md-lead">{t("md.pick.help")}</p>
            <div className="md-pick">
              {view.pictures.map((p) => (
                <button
                  key={p.id}
                  className="md-pick-option"
                  disabled={sending}
                  onClick={() => submit(encodePickPicture(p.id))}
                >
                  <PictureView picture={p} />
                  <span>{t("md.pick.this")}</span>
                </button>
              ))}
            </div>
          </>
        );
      }
      break;

    case "shuffle":
      body = (
        <>
          <h1>{t("md.shuffle.title")}</h1>
          <p className="md-lead">{picture ? t("md.shuffle.pictures") : t("md.shuffle.answers")}</p>
        </>
      );
      break;

    case "twist": {
      const task = view.task;
      if (!playing) body = watching;
      else if (!task) body = <p className="md-lead">{t("md.twist.none")}</p>;
      else {
        const sc = task.scenario!;
        const done = view.myTwist !== null;
        body = (
          <>
            <p className="md-small-head">{done ? t("md.twist.posted") : t("md.twist.kicker")}</p>
            <h1 className="md-instruction">{sc.instruction}</h1>
            {!done && <p className="status">{picture ? t("md.twist.pictureHelp") : t("md.twist.help")}</p>}
            <PostCard
              scenario={sc}
              answer={task.answer}
              picture={task.picture}
              twist={done ? view.myTwist! : draft.clock === view.clockKey ? draft.text : ""}
              draft={!done}
              className="md-preview"
            />
            {done ? (
              waiting
            ) : (
              <TextForm
                key={view.clockKey}
                id="md-twist"
                label={t("md.twist.label")}
                placeholder={sc.placeholder}
                maxLength={sc.maxLength}
                submitLabel={t("md.twist.submit")}
                secondsLeft={left}
                sending={sending}
                serverError={serverError}
                onSubmit={(text) => submit(encodeSubmitTwist(text))}
                onEdit={edit}
              />
            )}
          </>
        );
      }
      break;
    }

    case "vote":
      body = (
        <>
          <h1>{view.myVote ? t("md.vote.done") : t("md.vote.title")}</h1>
          <p className="status num">{t("md.votedCount", { n: view.voted, total: view.voters })}</p>
          {serverError && <p className="hint">{t(serverError)}</p>}
          <ul className="md-ballot" role="list">
            {view.posts.map((p) => {
              const own = p.id === view.ownPost;
              const mine = p.id === view.myVote;
              return (
                <li key={p.id} className="md-ballot-row" data-own={own} data-picked={mine}>
                  <PostCard scenario={p.scenario!} answer={p.answer} picture={p.picture} twist={p.twist} letter={p.id} />
                  {own ? (
                    <p className="status">{t("md.vote.yours")}</p>
                  ) : mine ? (
                    <p className="md-picked">{t("md.vote.picked")}</p>
                  ) : (
                    playing &&
                    !view.myVote && (
                      <button className="primary" disabled={sending} onClick={() => submit(encodeCastVote(p.id))}>
                        {t("md.vote.for", { letter: p.id })}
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

    case "results": {
      const results = [...(view.results?.results ?? [])].reverse();
      const earned = results.reduce(
        (sum, r) => sum + (r.authorId === selfId ? r.authorPoints : 0) + (r.twisterId === selfId ? r.twisterPoints : 0),
        0,
      );
      body = (
        <>
          <h1>{t("md.results.title")}</h1>
          {playing && <p className="md-lead num">{t("md.results.earned", { n: earned })}</p>}
          {view.results?.multiplier === 2 && <p className="md-double">{t("md.doubled")}</p>}
          {results.length === 0 && <p className="status">{t("md.results.empty")}</p>}
          {results.map((r, i) => (
            <RevealedPost key={r.post?.id ?? i} result={r} people={people} index={i} />
          ))}
        </>
      );
      break;
    }

    case "standings":
      body = (
        <>
          <h1>{t("md.standings.title")}</h1>
          <Standings standings={view.leaderboard?.standings ?? []} people={people} animate />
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
                {t("md.backToLobby")}
              </button>
            ) : (
              <p className="status">{t("md.waitClose")}</p>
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
    <main className="screen md" key={view.clockKey} data-stage={view.stage} data-clock={view.clockKey}>
      <div className="md-bar">
        <p className="status num">{t("md.bar.round", { n: view.intro.round, total: view.intro.rounds })}</p>
        {mine && (
          <p className="status num">
            {t("md.bar.score", { n: mine.score, rank: mine.rank })}
          </p>
        )}
      </div>
      <PhoneClock view={view} left={left} />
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

/** The round's title card. */
function PhoneIntro({ view }: { view: View }) {
  const { t } = useT();
  const picture = view.intro.kind === RoundKind.PICTURE;
  const name = roundName(view.intro, picture);
  return (
    <div className="md-intro">
      <p className="md-small-head num">{t("md.bar.round", { n: view.intro.round, total: view.intro.rounds })}</p>
      <h1 className="md-intro-title">{t(`md.round.${name}`)}</h1>
      <p className="md-lead">{picture ? t("md.intro.picture") : t("md.intro.text")}</p>
      {view.intro.doubled && <p className="md-double">{t("md.doubled")}</p>}
    </div>
  );
}
