import type { ReactNode } from "react";
import { useCountdown } from "../../clock/useCountdown";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { encodeFinish, encodeHostEnd, encodeHostNext } from "./messages";
import { FinalBoard } from "./parts/Final";
import { RoleRevealCard, VerdictCard } from "./parts/Reveal";
import { HostPanel, PhaseClock } from "./parts/small";
import { TvDefence, TvRecap, TvRoles, TvSeats, TvStandings, TvTheme, TvTieVote } from "./parts/Tv";
import { useFriendprint } from "./useFriendprint";
import "./friendprint.css";

// Friendprint on the main screen: the TV everyone looks up at. It folds the
// same messages a phone does but only ever gets the public ones, so it shows
// the themes, the roles, who is still busy, the reveals and the scores, and
// never a ballot. Nobody plays here; the only controls are the host's, when
// this screen is the host.
//
// Unlike the phones (true-black and flat), the TV is a lit stage: see the
// "Main screen" section of friendprint.css.
export function FriendprintScreen(props: GameViewProps) {
  const { isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useFriendprint(props);
  const left = useCountdown(view?.seconds ?? 0, view?.clockKey ?? "");
  if (!view) return null;

  let stage: ReactNode;
  switch (view.stage) {
    case "theme":
      stage = <TvTheme view={view} />;
      break;
    case "roles":
      stage = <TvRoles view={view} matching={false} />;
      break;
    case "assign":
      stage = <TvRoles view={view} matching />;
      break;
    case "reveal":
      stage = <RoleRevealCard view={view} people={people} />;
      break;
    case "defence":
      stage = <TvDefence view={view} people={people} />;
      break;
    case "tieVote":
      stage = <TvTieVote view={view} people={people} />;
      break;
    case "verdict":
      stage = <VerdictCard view={view} people={people} />;
      break;
    case "recap":
      stage = <TvRecap view={view} people={people} />;
      break;
    case "standings":
      stage = <TvStandings view={view} people={people} />;
      break;
    case "final":
      stage = (
        <>
          <FinalBoard final={view.final!} people={people} />
          {isHost ? (
            <button className="primary fp-tv-finish" onClick={() => send(encodeFinish())}>
              {t("fp.backToLobby")}
            </button>
          ) : (
            <p className="fp-tv-sub">{t("fp.waitClose")}</p>
          )}
        </>
      );
      break;
  }

  const room = snapshot.room;
  // The stage's colour follows the mood: calm while people choose, hot for a
  // tie-break, gold for the results.
  const scene =
    view.stage === "defence" || view.stage === "tieVote" || view.stage === "verdict"
      ? "tie"
      : view.stage === "standings" || view.stage === "final"
        ? "crown"
        : "room";

  return (
    <main className="fp fp-tv" data-stage={view.stage} data-clock={view.clockKey} data-scene={scene}>
      <header className="fp-tv-bar">
        <span className="fp-tv-brand">{t("game.friendprint.name")}</span>
        {view.stage !== "final" && (
          <span className="fp-tv-round num">{t("fp.bar.round", { n: view.round.round, total: view.round.rounds })}</span>
        )}
        {room && <span className="fp-tv-code num">{t("fp.tv.code", { code: room.code })}</span>}
      </header>

      {/* Keyed by the clock, so each phase arrives with its own entrance. */}
      <div className="fp-tv-stage" key={view.clockKey}>
        {stage}
      </div>

      {view.stage !== "final" && (
        <footer className="fp-tv-foot">
          <TvSeats view={view} people={people} />
          <PhaseClock view={view} left={left} />
        </footer>
      )}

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
