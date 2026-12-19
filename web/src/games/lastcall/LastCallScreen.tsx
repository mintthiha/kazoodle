import type { ReactNode } from "react";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { encodeFinish, encodeHostEnd, encodeHostNext, encodeHostPause, encodeHostResume } from "./messages";
import { HostPanel } from "./parts/small";
import {
  TvClock,
  TvEscape,
  TvEscapeIntro,
  TvEscapeResults,
  TvFloor,
  TvFloorIntro,
  TvFloorReveal,
  TvIntro,
  TvOver,
  TvQuestion,
  TvResults,
  TvReveal,
} from "./parts/Tv";
import { useLastCall } from "./useLastCall";
import type { Stage } from "./view";
import "./lastcall.css";

// Last Call on the main screen: the TV everyone looks up at. It folds the same
// messages a phone does but only ever gets the public ones, so it has nothing
// secret to give away. Nobody plays here; the only controls are the host's,
// when this screen is the host.
//
// Unlike the phones (true-black and flat), the TV is a lit set: see "Main
// screen" in lastcall.css.
export function LastCallScreen(props: GameViewProps) {
  const { isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useLastCall(props);
  if (!view) return null;

  const { stage } = view;
  const common = { view, people };
  let body: ReactNode;
  switch (stage.name) {
    case "intro":
      body = <TvIntro msg={stage.msg} {...common} />;
      break;
    case "question":
      body = <TvQuestion msg={stage.msg} {...common} />;
      break;
    case "reveal":
      body = <TvReveal msg={stage.msg} {...common} />;
      break;
    case "floorIntro":
      body = <TvFloorIntro msg={stage.msg} {...common} />;
      break;
    case "floor":
      body = <TvFloor msg={stage.msg} {...common} />;
      break;
    case "floorReveal":
      body = <TvFloorReveal msg={stage.msg} {...common} />;
      break;
    case "results":
      body = <TvResults msg={stage.msg} {...common} />;
      break;
    case "escapeIntro":
      body = <TvEscapeIntro {...common} />;
      break;
    case "escape":
      body = <TvEscape msg={stage.msg} {...common} />;
      break;
    case "escapeResults":
      body = <TvEscapeResults msg={stage.msg} {...common} />;
      break;
    case "over":
      body = (
        <TvOver msg={stage.msg} {...common}>
          {isHost ? (
            <button className="primary lc-tv-finish" onClick={() => send(encodeFinish())}>
              {t("lc.backToLobby")}
            </button>
          ) : (
            <p className="lc-tv-sub">{t("lc.waitClose")}</p>
          )}
        </TvOver>
      );
      break;
  }

  const room = snapshot.room;
  const set = setFor(stage);
  return (
    <main className="lc lc-tv" data-stage={stage.name} data-set={set} data-clock={view.clockKey} data-paused={view.paused}>
      <header className="lc-tv-top">
        <span className="lc-tv-brand">{t("game.lastcall.name")}</span>
        <span className="lc-tv-round num">
          {set === "corridor" ? t("lc.bar.escape") : view.round > 0 && t("lc.bar.round", { n: view.round, total: view.maxRounds })}
        </span>
        {room && <span className="lc-tv-code num">{t("lc.tv.code", { code: room.code })}</span>}
      </header>
      <TvClock view={view} />
      {/* Keyed by the phase, so each one arrives with its own entrance. */}
      <section className="lc-tv-stage" key={view.phaseKey}>
        {body}
      </section>
      {/* What the host of the show is saying, in the phases they speak in. */}
      <p className="lc-tv-line">{"line" in stage.msg && stage.msg.line}</p>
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
        />
      )}
    </main>
  );
}

/** Which set the phase is filmed on: the studio, the Killing Floor, or the
 * corridor. */
function setFor(stage: Stage): "studio" | "floor" | "corridor" {
  if (stage.name.startsWith("floor")) return "floor";
  if (stage.name.startsWith("escape") || stage.name === "over") return "corridor";
  return "studio";
}
