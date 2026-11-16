import type { ReactNode } from "react";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { encodeFinish, encodeHostEnd, encodeHostNext } from "./messages";
import { Clock, HostPanel } from "./parts/small";
import { TvBattle, TvFinal, TvIntro, TvLineup, TvResult, TvSeats, TvWinner } from "./parts/TvStages";
import { useShirts } from "./useShirts";
import type { Stage } from "./view";
import "./shirts.css";

/** Which lighting the stage is in. Making things is the workshop (teal),
 * battles are the arena (crimson), and a winner gets the gold. */
const SCENE: Record<Stage, "make" | "arena" | "crown"> = {
  intro: "make",
  draw: "make",
  slogans: "make",
  design: "make",
  gallery: "arena",
  battle: "arena",
  battleResult: "arena",
  roundWinner: "crown",
  final: "crown",
};

// Shirt Showdown on the main screen: the TV everyone looks up at. It folds the
// same messages a phone does but only ever gets the public ones, so it shows
// who is still making things, the lineup, the battles and the winners, and
// nothing secret. Nobody draws or votes here; the only controls are the
// host's, when this screen is the host.
//
// Unlike the phones (true-black and flat), the TV is a lit stage: see the
// "Main screen" section of shirts.css.
export function ShirtsScreen(props: GameViewProps) {
  const { isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useShirts(props);
  if (!view) return null;

  let stage: ReactNode;
  switch (view.stage) {
    case "intro":
      stage = <TvIntro view={view} />;
      break;
    case "draw":
      stage = <TvSeats view={view} people={people} call={t("ss.tv.draw")} />;
      break;
    case "slogans":
      stage = <TvSeats view={view} people={people} call={t("ss.tv.slogans")} />;
      break;
    case "design":
      stage = <TvSeats view={view} people={people} call={t("ss.tv.design")} />;
      break;
    case "gallery":
      stage = <TvLineup view={view} />;
      break;
    case "battle":
      stage = <TvBattle view={view} battle={view.battle!} />;
      break;
    case "battleResult":
      stage = <TvResult view={view} result={view.result!} people={people} />;
      break;
    case "roundWinner":
      stage = <TvWinner view={view} winner={view.winner!} people={people} />;
      break;
    case "final":
      stage = (
        <>
          <TvFinal view={view} final={view.final!} people={people} />
          {isHost ? (
            <button className="primary ss-tv-finish" onClick={() => send(encodeFinish())}>
              {t("ss.backToLobby")}
            </button>
          ) : (
            <p className="ss-tv-sub">{t("ss.waitClose")}</p>
          )}
        </>
      );
      break;
  }

  const room = snapshot.room;
  return (
    <main className="ss ss-tv" data-stage={view.stage} data-scene={SCENE[view.stage]} data-clock={view.clockKey}>
      <header className="ss-tv-bar">
        <span className="ss-tv-brand">{t("game.shirts.name")}</span>
        <span className="ss-tv-round num">
          {view.intro.final ? t("ss.bar.final") : t("ss.bar.round", { n: view.intro.round, total: view.intro.rounds })}
        </span>
        {room && <span className="ss-tv-code num">{room.code}</span>}
      </header>
      <Clock view={view} />
      {/* Keyed by the clock, so each phase arrives with its own entrance. */}
      <div className="ss-tv-stage" key={view.clockKey}>
        {stage}
      </div>
      {isHost && room && (
        <HostPanel
          playerIds={room.players.filter((p) => !p.screen).map((p) => p.id)}
          offline={room.offline}
          people={people}
          canAdvance={view.stage !== "final"}
          onNext={() => send(encodeHostNext())}
          onEnd={() => send(encodeHostEnd())}
          onRemove={actions.kickPlayer}
        />
      )}
    </main>
  );
}
