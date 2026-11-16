import type { ReactNode } from "react";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { RoundKind } from "./gen/meltdown_pb";
import { encodeFinish, encodeHostEnd, encodeHostNext } from "./messages";
import { FinalBoard } from "./parts/Reveal";
import { HostPanel } from "./parts/small";
import { BlockClock, TvBuddies, TvIntro, TvPopups, TvResults, TvShuffle, TvStandings, TvVote } from "./parts/Tv";
import { useMeltdown } from "./useMeltdown";
import { roundName } from "./view";
import "./meltdown.css";

// Internet Meltdown on the main screen: the TV everyone looks up at. It folds
// the same messages a phone does but only ever gets the public ones, so it
// shows who is still typing, the posts, the reveals and the scores, and
// nothing secret. Nobody plays here; the only controls are the host's, when
// this screen is the host.
//
// Unlike the phones (true-black and flat), the TV is an old desktop with a
// browser window on it: see the "Main screen" section of meltdown.css.
export function MeltdownScreen(props: GameViewProps) {
  const { isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useMeltdown(props);
  if (!view) return null;

  const picture = view.intro.kind === RoundKind.PICTURE;
  let stage: ReactNode;
  let status = "";
  switch (view.stage) {
    case "intro":
      stage = <TvIntro view={view} />;
      break;
    case "answer":
      stage = <TvBuddies view={view} people={people} call={t("md.tv.answer")} />;
      break;
    case "pick":
      stage = <TvBuddies view={view} people={people} call={t("md.tv.pick")} />;
      break;
    case "shuffle":
      stage = <TvShuffle view={view} />;
      break;
    case "twist":
      stage = <TvBuddies view={view} people={people} call={picture ? t("md.tv.caption") : t("md.tv.twist")} />;
      break;
    case "vote":
      stage = <TvVote view={view} />;
      status = t("md.votedCount", { n: view.voted, total: view.voters });
      break;
    case "results":
      stage = <TvResults view={view} people={people} />;
      break;
    case "standings":
      stage = <TvStandings view={view} people={people} />;
      break;
    case "final":
      stage = (
        <>
          <FinalBoard final={view.final!} people={people} />
          {isHost ? (
            <button className="primary md-tv-finish" onClick={() => send(encodeFinish())}>
              {t("md.backToLobby")}
            </button>
          ) : (
            <p className="md-tv-sub">{t("md.waitClose")}</p>
          )}
        </>
      );
      break;
  }

  const room = snapshot.room;
  const name = t(`md.round.${roundName(view.intro, picture)}`);
  const path = view.stage === "final" ? "results" : `round-${view.intro.round}/${view.stage}`;
  return (
    <main className="md md-tv" data-stage={view.stage} data-clock={view.clockKey}>
      <section className="md-win">
        <header className="md-win-title">
          <span className="md-win-icon" aria-hidden="true" />
          <span className="md-win-name">
            {t("game.meltdown.name")} – {view.stage === "final" ? t("md.final.window") : name}
          </span>
          <span className="md-win-buttons" aria-hidden="true">
            <span>_</span>
            <span>□</span>
            <span>×</span>
          </span>
        </header>
        <div className="md-win-address">
          <span className="md-win-nav" aria-hidden="true">
            ◀ ▶ ⟳
          </span>
          <span className="md-win-url">{t("md.tv.url", { path })}</span>
          {room && <span className="md-win-code num">{t("md.tv.code", { code: room.code })}</span>}
        </div>
        {/* Keyed by the clock, so each phase arrives with its own entrance. */}
        <div className="md-win-page" key={view.clockKey}>
          {stage}
        </div>
        <footer className="md-win-status">
          <span>{status || t("md.tv.statusDone")}</span>
          <BlockClock view={view} />
        </footer>
      </section>
      <TvPopups view={view} people={people} />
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
