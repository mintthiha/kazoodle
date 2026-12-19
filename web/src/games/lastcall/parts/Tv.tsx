import type { CSSProperties, ReactNode } from "react";
import { Countdown } from "../../../clock/Countdown";
import { useCountdown } from "../../../clock/useCountdown";
import { useT } from "../../../i18n";
import {
  Challenge,
  Ending,
  FloorReason,
  Step,
  type EscapeQuestion,
  type EscapeResults,
  type FloorIntro,
  type FloorReveal,
  type FloorStep,
  type GameOver,
  type MatchIntro,
  type QuestionPhase,
  type QuestionReveal,
  type RoundResults,
} from "../gen/lastcall_pb";
import { challengeName } from "../rules";
import { lifeOf, trackOf, type View } from "../view";
import { DarkNote, OptionKey, TurnNews } from "./Escape";
import { FloorAside, FloorResults } from "./FloorResults";
import { Glass } from "./Glass";
import type { People } from "./people";
import { Face, Faces, PauseBanner } from "./small";
import { Sketch } from "./Sketch";
import { Standings } from "./Standings";
import { Track } from "./Track";
import { Vault } from "./Vault";

// The main screen, one component a phase. Big, few words, readable from a
// sofa; nothing here can be pressed.

interface Props<M> {
  msg: M;
  view: View;
  people: People;
}

export function TvClock({ view }: { view: View }) {
  const { t } = useT();
  const left = useCountdown(view.seconds, view.clockKey);
  if (view.paused) return <PauseBanner view={view} />;
  if (left === null || view.stage.name === "over") return <span className="lc-tv-gap" />;
  return <Countdown seconds={left} total={view.seconds} label={left > 0 ? t("lc.secondsLeft", { n: left }) : t("lc.timeUp")} />;
}

/** Who the phase is waiting on: faces along the bottom, lit once done. */
function TvSeats({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const ids = view.playerIds.filter((id) => view.done.includes(id) || view.waiting.includes(id));
  return (
    <ul className="lc-tv-seats" role="list">
      {ids.map((id) => {
        const done = view.done.includes(id);
        return (
          <li key={id} data-done={done}>
            <Face id={id} life={lifeOf(view, id)} people={people} />
            <span>{people.nameFor(id)}</span>
            <small>{done ? t("lc.seat.done") : t("lc.seat.working")}</small>
          </li>
        );
      })}
    </ul>
  );
}

export function TvIntro({ msg, view, people }: Props<MatchIntro>) {
  const { t } = useT();
  return (
    <div className="lc-tv-column">
      <h1 className="lc-tv-logo">{t("game.lastcall.name")}</h1>
      <p className="lc-tv-sub">{t("lc.intro.kicker")}</p>
      <Faces ids={msg.playerIds} view={view} people={people} />
      <p className="lc-tv-sub num">{t("lc.intro.rounds", { min: msg.minRounds, max: msg.maxRounds })}</p>
    </div>
  );
}

export function TvQuestion({ msg, view, people }: Props<QuestionPhase>) {
  return (
    <div className="lc-tv-column">
      <p className="lc-tv-kicker">{msg.category}</p>
      <h1 className="lc-tv-question">{msg.question}</h1>
      <ul className="lc-tv-answers" role="list">
        {msg.answers.map((a, i) => (
          <li key={i} style={{ "--i": i } as CSSProperties}>
            {a}
          </li>
        ))}
      </ul>
      <TvSeats view={view} people={people} />
    </div>
  );
}

export function TvReveal({ msg, view, people }: Props<QuestionReveal>) {
  const { t } = useT();
  const none = msg.picks.filter((p) => p.answer < 0);
  return (
    <div className="lc-tv-column">
      <p className="lc-tv-sub">{view.question?.question}</p>
      <ul className="lc-tv-answers" role="list" data-revealed="true">
        {view.question?.answers.map((a, i) => (
          <li key={i} data-right={i === msg.correct}>
            {a}
            <span className="lc-tv-pickers">
              {msg.picks
                .filter((p) => p.answer === i)
                .map((p) => (
                  <span key={p.playerId}>
                    <Face id={p.playerId} life={lifeOf(view, p.playerId)} people={people} />
                    {people.nameFor(p.playerId)}
                  </span>
                ))}
            </span>
          </li>
        ))}
      </ul>
      <p className="lc-tv-sub">{msg.explanation}</p>
      {none.length > 0 && (
        <p className="lc-tv-sub">
          {t("lc.reveal.none")}: {people.list(none.map((p) => people.nameFor(p.playerId)))}
        </p>
      )}
      {msg.atRiskIds.length > 0 ? (
        <div className="lc-tv-down">
          <h2>{msg.reason === FloorReason.STREAK ? t("lc.reveal.streak") : t("lc.reveal.down")}</h2>
          <Faces ids={msg.atRiskIds} view={view} people={people} />
        </div>
      ) : (
        <h2 className="lc-tv-heading">{t("lc.reveal.nobodyDown")}</h2>
      )}
    </div>
  );
}

export function TvFloorIntro({ msg, view, people }: Props<FloorIntro>) {
  const { t } = useT();
  const showdown = msg.reason === FloorReason.SHOWDOWN;
  const name = challengeName(msg.challenge);
  return (
    <div className="lc-tv-column">
      <p className="lc-tv-kicker">{showdown ? t("lc.floor.showdown") : t("lc.floor.title")}</p>
      <h1 className="lc-tv-title">{t(`lc.ch.${name}`)}</h1>
      <p className="lc-tv-rules">{showdown ? t("lc.how.showdown") : t(`lc.how.${name}`)}</p>
      <Faces ids={msg.atRiskIds} view={view} people={people} />
    </div>
  );
}

/** The table the challenge is played on, while it is played. */
function Prop({ msg }: { msg: FloorStep }) {
  const { t } = useT();
  if (msg.step === Step.VOTE) {
    const sketch = msg.challenge === Challenge.SKETCH;
    return (
      <ul className="lc-tv-entries" role="list" data-kind={sketch ? "sketch" : "quip"}>
        {msg.entries.map((e, i) => (
          <li key={e.id} style={{ "--i": i } as CSSProperties}>
            <span className="lc-letter">{e.id}</span>
            {sketch ? <Sketch drawing={e.drawing} label={t("lc.sketch.of", { id: e.id })} /> : <p>{e.text}</p>}
          </li>
        ))}
      </ul>
    );
  }
  switch (msg.challenge) {
    case Challenge.POISON:
      return (
        <div className="lc-tv-glasses">
          {Array.from({ length: msg.glasses }, (_, i) => (
            <span key={i}>
              <Glass />
              <span className="num">{i + 1}</span>
            </span>
          ))}
        </div>
      );
    case Challenge.MEMORY:
      return <Vault grid={msg.grid} lit={msg.lit} />;
    case Challenge.SCRAMBLE:
      return (
        <div className="lc-letters">
          {msg.letters.map((l, i) => (
            <span key={i} className="lc-letter">
              {l}
            </span>
          ))}
        </div>
      );
    default:
      return null;
  }
}

export function TvFloor({ msg, view, people }: Props<FloorStep>) {
  const { t } = useT();
  let title = t(`lc.ch.${challengeName(msg.challenge)}`);
  if (msg.step === Step.WATCH) title = t("lc.memory.watch");
  else if (msg.step === Step.POISON) title = t("lc.tv.poisoning");
  else if (msg.step === Step.VOTE) title = msg.challenge === Challenge.SKETCH ? t("lc.vote.sketch") : t("lc.vote.quip");
  else if (msg.challenge === Challenge.BETRAY) title = t("lc.betray.title", { money: people.money(msg.pot) });
  return (
    <div className="lc-tv-column">
      <h1 className="lc-tv-heading">{title}</h1>
      {msg.prompt && <p className="lc-tv-prompt">{msg.prompt}</p>}
      <Prop msg={msg} />
      {msg.step !== Step.WATCH && <TvSeats view={view} people={people} />}
    </div>
  );
}

export function TvFloorReveal({ msg, people }: Props<FloorReveal>) {
  const { t } = useT();
  const deaths = msg.results.filter((r) => r.died).length;
  return (
    <div className="lc-tv-column">
      <p className="lc-tv-kicker">{t(`lc.ch.${challengeName(msg.challenge)}`)}</p>
      {msg.prompt && <p className="lc-tv-sub">{msg.prompt}</p>}
      <div className="lc-tv-split">
        <FloorResults reveal={msg} people={people} />
        <div className="lc-tv-aside">
          <FloorAside reveal={msg} people={people} />
        </div>
      </div>
      {/* After the cards, which turn over one at a time: the count would
          give them away. */}
      <h1 className="lc-tv-heading lc-tv-toll" style={{ "--i": msg.results.length } as CSSProperties}>
        {deaths > 0 ? t("lc.fr.deaths", { n: deaths }) : t("lc.fr.nobody")}
      </h1>
    </div>
  );
}

export function TvResults({ msg, people }: Props<RoundResults>) {
  const { t } = useT();
  return (
    <div className="lc-tv-column">
      <h1 className="lc-tv-heading">{t("lc.results.title")}</h1>
      {msg.revivedId && <p className="lc-tv-sub">{t("lc.results.revived", { name: people.nameFor(msg.revivedId) })}</p>}
      {msg.showdownNext && <p className="lc-tv-sub">{t("lc.results.showdown")}</p>}
      {msg.escapeNext && <p className="lc-tv-sub">{t("lc.results.escape")}</p>}
      <Standings standings={msg.standings} people={people} />
    </div>
  );
}

export function TvEscapeIntro({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <div className="lc-tv-column">
      <h1 className="lc-tv-title">{t("lc.escape.title")}</h1>
      <Track {...trackOf(view)} people={people} />
      <p className="lc-tv-rules">{t("lc.escape.how")}</p>
    </div>
  );
}

export function TvEscape({ msg, view, people }: Props<EscapeQuestion>) {
  return (
    <div className="lc-tv-column">
      <Track {...trackOf(view)} people={people} />
      <h1 className="lc-tv-heading">{msg.category}</h1>
      <ul className="lc-tv-answers lc-tv-three" role="list">
        {msg.options.map((o, i) => (
          <li key={i} style={{ "--i": i } as CSSProperties}>
            {o}
          </li>
        ))}
      </ul>
      <DarkNote step={msg.darkStep} />
      <TvSeats view={view} people={people} />
    </div>
  );
}

export function TvEscapeResults({ msg, view, people }: Props<EscapeResults>) {
  return (
    <div className="lc-tv-column">
      <Track {...trackOf(view)} people={people} />
      <TurnNews results={msg} people={people} />
      <h1 className="lc-tv-heading">{msg.category}</h1>
      <OptionKey results={msg} />
    </div>
  );
}

export function TvOver({ msg, view, people, children }: Props<GameOver> & { children: ReactNode }) {
  const { t } = useT();
  const name = people.nameFor(msg.winnerId);
  const dark = msg.ending === Ending.DARK;
  let title = t("lc.over.nobody");
  if (msg.winnerId) title = dark ? t("lc.over.winnerDark", { name }) : t("lc.over.winner", { name });
  return (
    <div className="lc-tv-column">
      {msg.winnerId && <Faces ids={[msg.winnerId]} view={view} people={people} life="alive" />}
      <h1 className="lc-tv-title" data-won={msg.winnerId !== ""}>
        {title}
      </h1>
      {msg.ending === Ending.EARLY && <p className="lc-tv-sub">{t("lc.over.earlyNote")}</p>}
      {dark && <p className="lc-tv-sub">{t("lc.over.darkNote")}</p>}
      <Standings standings={msg.standings} people={people} correct />
      {children}
    </div>
  );
}
