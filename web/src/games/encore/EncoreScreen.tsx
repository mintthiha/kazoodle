import type { ReactNode } from "react";
import { useCountdown } from "../../clock/useCountdown";
import { useT } from "../../i18n";
import type { GameViewProps } from "../registry";
import { encodeFinish, encodeHostEnd, encodeHostNewPrompt, encodeHostNext } from "./messages";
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
import { HostPanel, PhaseClock, Seats } from "./parts/small";
import { advantageKeys } from "./rules";
import { useEncore } from "./useEncore";
import "./encore.css";

// Encore House on the main screen: the show everyone looks up at. It folds
// the same messages a phone does but only ever gets the public ones, so it
// shows the cast, the prompts, the answers, the advantages and the drama —
// and never a score until the finale. Nobody plays here; the only controls
// are the host's, when this screen is the host.
//
// Unlike the phones (true-black and flat), the main screen is a lit studio:
// see the "Main screen" section of encore.css.
export function EncoreScreen(props: GameViewProps) {
  const { isHost } = props;
  const { t } = useT();
  const { view, people, send, snapshot, actions } = useEncore(props);
  const left = useCountdown(view?.seconds ?? 0, view?.clockKey ?? "");
  if (!view) return null;

  let stage: ReactNode;
  switch (view.stage) {
    case "casting":
      stage = (
        <>
          <h1 className="eh-tv-title">{t("eh.tv.casting")}</h1>
          <p className="eh-tv-sub">{t("eh.rule.cast")}</p>
        </>
      );
      break;
    case "cast":
      stage = (
        <>
          <h1 className="eh-tv-title">{t("eh.cast.title")}</h1>
          <CastGrid view={view} people={people} />
        </>
      );
      break;
    case "intro":
      stage = <PromptCard view={view} people={people} />;
      break;
    case "write":
      stage = (
        <>
          <PromptCard view={view} people={people} withRule={false} />
          <p className="eh-tv-sub">{t("eh.tv.write")}</p>
        </>
      );
      break;
    case "answers":
      stage = (
        <>
          <PromptCard view={view} people={people} withRule={false} />
          <AnswerList view={view} people={people} mode="show" />
        </>
      );
      break;
    case "vote":
      stage = (
        <>
          <p className="eh-tv-sub">{t("eh.tv.vote")}</p>
          <AnswerList view={view} people={people} mode="show" />
        </>
      );
      break;
    case "result":
      stage = (
        <>
          <ResultBanner view={view} people={people} />
          <AnswerList view={view} people={people} mode="result" />
        </>
      );
      break;
    case "advantage": {
      const ap = view.advantage!;
      const keys = advantageKeys(ap.advantage);
      stage = (
        <section className="eh-banner">
          <p className="eh-kicker">{t(keys.name)}</p>
          <h1>{t("eh.adv.waiting", { names: people.list(ap.holderIds.map(people.stageFor)), advantage: t(keys.name) })}</h1>
          <p className="eh-tv-sub">{t(keys.help)}</p>
        </section>
      );
      break;
    }
    case "elimVote": {
      const ev = view.elim!;
      stage = (
        <section className="eh-banner">
          {ev.runoff && <p className="eh-kicker eh-hot">{t("eh.elim.runoff")}</p>}
          <h1>{ev.runoff ? t("eh.elim.runoffTitle") : t("eh.elim.title")}</h1>
          <p className="eh-tv-sub">{t("eh.tv.elim")}</p>
          {!ev.runoff && <PlaysList plays={ev.plays} people={people} />}
          {ev.runoff && <CastGrid view={view} people={people} ids={ev.candidateIds} />}
        </section>
      );
      break;
    }
    case "elimResult":
      stage = <ElimResultCard view={view} people={people} />;
      break;
    case "goodbye":
      stage = (
        <section className="eh-banner">
          <h1>{t("eh.goodbye.waiting", { name: people.stageFor(view.goodbye!.playerId) })}</h1>
        </section>
      );
      break;
    case "reentry":
      stage = <ReentryCard view={view} people={people} />;
      break;
    case "finaleVote":
      stage = (
        <section className="eh-banner">
          <p className="eh-kicker">{t("eh.finale.kicker")}</p>
          <h1>{t("eh.finale.title")}</h1>
          <p className="eh-tv-sub">{t("eh.tv.finale", { n: view.finaleVote?.pointsPerVote ?? 0 })}</p>
          <FinaleCast view={view} people={people} />
        </section>
      );
      break;
    case "final":
      stage = (
        <>
          <FinalBoard view={view} people={people} />
          {isHost ? (
            <button className="primary eh-tv-finish" onClick={() => send(encodeFinish())}>
              {t("eh.backToLobby")}
            </button>
          ) : (
            <p className="eh-tv-sub">{t("eh.waitClose")}</p>
          )}
        </>
      );
      break;
  }

  const room = snapshot.room;
  // The studio lights follow the show: warm for the challenge, hot red for
  // the elimination, a doorbell blue for the re-entry, gold for the finale.
  const scene =
    view.stage === "elimVote" || view.stage === "elimResult" || view.stage === "goodbye"
      ? "danger"
      : view.stage === "reentry"
        ? "door"
        : view.stage === "final" || view.stage === "result" || view.stage === "advantage" || view.stage === "finaleVote"
          ? "gold"
          : "studio";
  const pending: Record<string, string> = {
    casting: t("eh.casting.pending"),
    write: t("eh.write.writing"),
    vote: t("eh.vote.voting"),
    advantage: t("eh.adv.choosing"),
    elimVote: t("eh.elim.voting"),
    goodbye: t("eh.write.writing"),
    finaleVote: t("eh.vote.voting"),
  };

  return (
    <main className="eh eh-tv" data-stage={view.stage} data-clock={view.clockKey} data-scene={scene}>
      <header className="eh-tv-bar">
        <span className="eh-tv-brand">{t("game.encore.name")}</span>
        {view.round && view.stage !== "final" && (
          <span className="eh-tv-round num">{t("eh.bar.round", { n: view.round.round, total: view.round.rounds })}</span>
        )}
        {room && <span className="eh-tv-code num">{t("eh.tv.code", { code: room.code })}</span>}
      </header>

      {/* Keyed by the clock, so each phase arrives with its own entrance. */}
      <div className="eh-tv-stage" key={view.clockKey}>
        {stage}
      </div>

      {view.stage !== "final" && (
        <footer className="eh-tv-foot">
          <Seats view={view} people={people} pending={pending[view.stage] ?? ""} />
          <PhaseClock view={view} left={left} />
        </footer>
      )}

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
        />
      )}
    </main>
  );
}
