import type { ReactNode } from "react";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import {
  encodeFinish,
  encodeHostEnd,
  encodeHostNext,
  encodeHostPause,
  encodeHostRestartRound,
  encodeHostResume,
} from "./messages";
import { FinalBoard } from "./parts/Reveal";
import { HostPanel } from "./parts/small";
import { TvAnswer, TvClock, TvIntro, TvPool, TvResults, TvStandings, TvVote, TvWarmup } from "./parts/Tv";
import { roundName } from "./rules";
import { useWordWorks } from "./useWordWorks";
import "./wordworks.css";

// WordWorks on the main screen: the TV everyone looks up at. It folds the
// same messages a phone does but only ever gets the public ones, so it shows
// who is still working, the answers, the reveals and the scores, and nothing
// secret. Nobody plays here; the only controls are the host's, when this
// screen is the host.
//
// Unlike the phones (true-black and flat), the TV is the interview room: a
// lit kraft-paper desk under a lamp. See "Main screen" in wordworks.css.
export function WordWorksScreen(props: GameViewProps) {
  const { isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useWordWorks(props);
  if (!view) return null;

  let stage: ReactNode;
  switch (view.stage) {
    case "intro":
      stage = <TvIntro view={view} />;
      break;
    case "warmup":
      stage = <TvWarmup view={view} people={people} />;
      break;
    case "pool":
      stage = <TvPool view={view} />;
      break;
    case "answer":
      stage = <TvAnswer view={view} people={people} />;
      break;
    case "vote":
      stage = <TvVote view={view} people={people} />;
      break;
    case "results":
      stage = <TvResults view={view} people={people} />;
      break;
    case "standings":
      stage = <TvStandings view={view} people={people} />;
      break;
    case "final":
      stage = (
        <div className="ww-tv-column ww-tv-narrow">
          <FinalBoard final={view.final!} people={people} />
          {isHost ? (
            <button className="primary ww-tv-finish" onClick={() => send(encodeFinish())}>
              {t("ww.backToLobby")}
            </button>
          ) : (
            <p className="ww-tv-sub">{t("ww.waitClose")}</p>
          )}
        </div>
      );
      break;
  }

  const room = snapshot.room;
  return (
    <main className="ww ww-tv" data-stage={view.stage} data-clock={view.clockKey} data-paused={view.paused}>
      <header className="ww-tv-top">
        <span className="ww-tv-brand">{t("game.wordworks.name")}</span>
        <span className="ww-tv-round num">
          {t(`ww.round.${roundName(view.intro.category)}`)} · {t("ww.bar.round", { n: view.intro.round, total: view.intro.rounds })}
        </span>
        {room && <span className="ww-tv-code num">{t("ww.tv.code", { code: room.code })}</span>}
      </header>
      <TvClock view={view} />
      {/* Keyed by the phase, so each one arrives with its own entrance. */}
      <section className="ww-tv-stage" key={view.phaseKey}>
        {stage}
      </section>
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
        />
      )}
    </main>
  );
}
