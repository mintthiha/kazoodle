import { useState, type ReactNode } from "react";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { ssErrorKey } from "./errors";
import {
  encodeCastVote,
  encodeFinish,
  encodeFinishSlogans,
  encodeHostEnd,
  encodeHostNext,
  encodeSubmitDrawing,
  encodeSubmitShirt,
  encodeSubmitSlogan,
} from "./messages";
import { Designer } from "./parts/Designer";
import { DrawStep } from "./parts/DrawStep";
import { ShirtView } from "./parts/ShirtView";
import { SloganStep } from "./parts/SloganStep";
import { BattleStage, FinalStage, IntroStage, LineupStage, ResultStage, WinnerStage } from "./parts/Stages";
import { Clock, HostPanel, Seats } from "./parts/small";
import { useShirts } from "./useShirts";
import { isPlaying } from "./view";
import "../../screens/lobby.css";
import "./shirts.css";

// Shirt Showdown on one player's phone. The server's messages are folded into
// one View (see view.ts); this component picks the screen that view calls for
// and sends what the player does. Everything public is shown here too, so the
// game plays fine with no main screen at all.
export function ShirtsGame(props: GameViewProps) {
  const { selfId, isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useShirts(props);
  // What this phone last sent, as "<clock>:<step>". Until the server's answer
  // arrives it keeps a button from being pressed twice; a refusal
  // (lastError) hands the control back.
  const [sentFor, setSentFor] = useState("");
  const [hostOpen, setHostOpen] = useState(false);

  if (!view) return null;

  const serverError = ssErrorKey(snapshot.lastError);
  const playing = isPlaying(view, selfId);
  const roomCode = snapshot.room?.code ?? "";
  // Which step of the phase this phone is on, so "sending" clears by itself
  // once the server accepts it and the step moves on.
  const step = `${view.clockKey}:${view.drawDone}:${view.mySlogans.length}:${view.slogansDone}:${view.myShirt?.id ?? ""}:${view.myVote ?? ""}`;
  const sending = sentFor === step && serverError === null;

  function submit(payload: string) {
    setSentFor(step);
    send(payload);
  }

  // Editing after a refusal hands the control back for good. Clearing the
  // error alone is not enough: sentFor still matches this step, so with the
  // error gone `sending` turns true again and the button stays disabled until
  // the phase ends. Guarded, so editing during an ordinary send can't re-arm it.
  function clearRefusal() {
    if (serverError) setSentFor("");
    actions.clearError();
  }

  const waiting = (
    <>
      <p className="ss-lead">{t("ss.waitOthers")}</p>
      <Seats view={view} people={people} />
    </>
  );

  let body: ReactNode;
  switch (view.stage) {
    case "intro":
      body = <IntroStage view={view} />;
      break;

    case "draw":
      body = playing ? (
        <DrawStep
          view={view}
          roomCode={roomCode}
          sending={sending}
          serverError={serverError}
          onSubmit={(i, d) => submit(encodeSubmitDrawing(i, d))}
        />
      ) : (
        <p className="status">{t("ss.watching")}</p>
      );
      break;

    case "slogans":
      body = playing ? (
        <SloganStep
          view={view}
          sending={sending}
          serverError={serverError}
          onAdd={(i, text) => submit(encodeSubmitSlogan(i, text))}
          onDone={() => submit(encodeFinishSlogans())}
          onEdit={clearRefusal}
        />
      ) : (
        <p className="status">{t("ss.watching")}</p>
      );
      break;

    case "design":
      if (!playing) {
        body = <p className="status">{t("ss.watching")}</p>;
      } else if (view.myShirt) {
        body = (
          <>
            <h1>{t("ss.design.printed")}</h1>
            <ShirtView shirt={view.myShirt} className="ss-shirt-hero" />
            {waiting}
          </>
        );
      } else if (!view.hand) {
        body = <p className="status">{t("ss.design.dealing")}</p>;
      } else if (view.hand.drawings.length === 0 && view.hand.slogans.length === 0) {
        body = (
          <>
            <h1>{t("ss.design.title")}</h1>
            <p className="ss-lead">{t("ss.design.emptyHand")}</p>
          </>
        );
      } else {
        body = (
          <>
            <h1>{t("ss.design.title")}</h1>
            <Designer
              hand={view.hand}
              seconds={view.seconds}
              clockKey={view.clockKey}
              sending={sending}
              serverError={serverError}
              onSubmit={(d, s, l) => submit(encodeSubmitShirt(d, s, l))}
            />
          </>
        );
      }
      break;

    case "gallery":
      body = <LineupStage view={view} />;
      break;

    case "battle": {
      const canVote = playing && view.myVote === null;
      body = (
        <BattleStage
          view={view}
          battle={view.battle!}
          onVote={canVote ? (id) => submit(encodeCastVote(id)) : undefined}
          sending={sending}
        />
      );
      break;
    }

    case "battleResult":
      body = <ResultStage view={view} result={view.result!} people={people} />;
      break;

    case "roundWinner":
      body = <WinnerStage view={view} winner={view.winner!} people={people} />;
      break;

    case "final":
      body = (
        <>
          <FinalStage view={view} final={view.final!} people={people} />
          <div className="dock">
            {isHost ? (
              <button className="primary" onClick={() => send(encodeFinish())}>
                {t("ss.backToLobby")}
              </button>
            ) : (
              <p className="status">{t("ss.waitClose")}</p>
            )}
          </div>
        </>
      );
      break;
  }

  const room = snapshot.room;
  return (
    // Keyed by the clock, so each phase arrives with the shared screen-in
    // motion and nothing from one phase lingers into the next.
    <main className="screen ss" key={view.clockKey} data-stage={view.stage} data-clock={view.clockKey}>
      <div className="ss-bar">
        <p className="status num">
          {view.intro.final ? t("ss.bar.final") : t("ss.bar.round", { n: view.intro.round, total: view.intro.rounds })}
        </p>
      </div>
      <Clock view={view} />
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
