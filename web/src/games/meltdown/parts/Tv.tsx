import { useEffect, useRef, useState, type CSSProperties } from "react";
import { useCountdown } from "../../../clock/useCountdown";
import { useT } from "../../../i18n";
import { Avatar } from "../../../players/Avatar";
import { RoundKind } from "../gen/meltdown_pb";
import { isDone, roundName, type View } from "../view";
import { columnsFor } from "./layout";
import type { People } from "./people";
import { PostCard } from "./PostCard";
import { RevealedPost } from "./Reveal";
import { Standings } from "./Standings";

// The main screen's stages. The TV is a desktop from about 2003 with one big
// browser window on it; every stage is a page in that window. See the "Main
// screen" section of meltdown.css.

/** The clock as a file-copy progress bar: twenty blocks, emptying. */
export function BlockClock({ view }: { view: View }) {
  const { t } = useT();
  const left = useCountdown(view.seconds, view.clockKey);
  if (left === null || view.stage === "final") return null;
  const blocks = 20;
  const lit = view.seconds > 0 ? Math.ceil((left / view.seconds) * blocks) : 0;
  return (
    <div className="md-blocks" role="timer" data-low={left <= 5 && view.seconds > 5}>
      <span className="md-blocks-track" aria-hidden="true">
        {Array.from({ length: blocks }, (_, i) => (
          <span key={i} className="md-block" data-on={i < lit} />
        ))}
      </span>
      <span className="md-blocks-label num">{t("md.secondsLeft", { n: left })}</span>
    </div>
  );
}

export function TvIntro({ view }: { view: View }) {
  const { t } = useT();
  const picture = view.intro.kind === RoundKind.PICTURE;
  return (
    <div className="md-tv-intro">
      <p className="md-tv-kicker num">{t("md.bar.round", { n: view.intro.round, total: view.intro.rounds })}</p>
      <h1 className="md-tv-title md-glitch" data-text={t(`md.round.${roundName(view.intro, picture)}`)}>
        {t(`md.round.${roundName(view.intro, picture)}`)}
      </h1>
      <p className="md-tv-sub">{picture ? t("md.intro.picture") : t("md.intro.text")}</p>
      {view.intro.doubled && <p className="md-tv-double">{t("md.doubled")}</p>}
    </div>
  );
}

/** Who is still typing: an instant-messenger buddy list. Who, never what. */
export function TvBuddies({ view, people, call }: { view: View; people: People; call: string }) {
  const { t } = useT();
  const done = view.intro.playerIds.filter((id) => isDone(view, id)).length;
  return (
    <div className="md-tv-wait">
      <div className="md-tv-call">
        <h1 className="md-tv-title">{call}</h1>
        <p className="md-tv-sub num">{t("md.tv.doneCount", { n: done, total: view.intro.playerIds.length })}</p>
      </div>
      <section className="md-buddies" aria-label={t("md.tv.buddies")}>
        <h2 className="md-buddies-head">{t("md.tv.buddies")}</h2>
        <ul role="list">
          {view.intro.playerIds.map((id) => {
            const finished = isDone(view, id);
            return (
              <li key={id} className="md-buddy" data-done={finished} style={{ "--hue": people.hueFor(id) } as CSSProperties}>
                <span className="md-buddy-light" aria-hidden="true" />
                <Avatar name={people.nameFor(id)} hue={people.hueFor(id)} />
                <span className="md-buddy-name">{people.nameFor(id)}</span>
                <span className="md-buddy-state">{finished ? t("md.seat.done") : t("md.seat.typing")}</span>
              </li>
            );
          })}
        </ul>
      </section>
    </div>
  );
}

/** The shuffle: a copy dialog sending everyone's words to the wrong people. */
export function TvShuffle({ view }: { view: View }) {
  const { t } = useT();
  const picture = view.intro.kind === RoundKind.PICTURE;
  const lines = ["md.loading.1", "md.loading.2", "md.loading.3", "md.loading.4", "md.loading.5", "md.loading.6"] as const;
  return (
    <div className="md-tv-shuffle">
      <section className="md-dialog" role="status">
        <h2 className="md-dialog-title">{picture ? t("md.shuffle.pictures") : t("md.shuffle.answers")}</h2>
        <div className="md-dialog-body">
          <span className="md-dialog-files" aria-hidden="true">
            <span>📄</span>
            <span className="md-flying">📄</span>
            <span>📁</span>
          </span>
          <p>{t(lines[(view.intro.round - 1) % lines.length])}</p>
          <span className="md-dialog-bar" aria-hidden="true">
            <span />
          </span>
        </div>
      </section>
    </div>
  );
}

export function TvVote({ view }: { view: View }) {
  const { t } = useT();
  return (
    <div className="md-tv-board">
      <h1 className="md-tv-heading">{t("md.tv.vote")}</h1>
      <div className="md-tv-grid" style={{ "--cols": columnsFor(view.posts.length) } as CSSProperties}>
        {view.posts.map((p) => (
          <PostCard key={p.id} scenario={p.scenario!} answer={p.answer} picture={p.picture} twist={p.twist} letter={p.id} />
        ))}
      </div>
    </div>
  );
}

/** The reveal: posts turn over one at a time, fewest votes first, so the room
 * builds up to the Best Burn. */
export function TvResults({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const results = view.results?.results ?? [];
  const grid = useRef<HTMLDivElement>(null);

  // A big table's reveal is taller than the TV. The posts turn over one at a
  // time (every 3s, matching the CSS delays and the server's clock), and the
  // page scrolls to each as it does, so the Best Burn, which is last, is on
  // screen when it lands.
  useEffect(() => {
    const cards = grid.current?.querySelectorAll<HTMLElement>(".md-reveal");
    if (!cards || cards.length === 0) return;
    const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
    const timers = [...cards].map((card, i) =>
      setTimeout(() => card.scrollIntoView({ block: "nearest", behavior: still ? "auto" : "smooth" }), i * 3000 + 500),
    );
    return () => timers.forEach(clearTimeout);
  }, [results.length]);

  return (
    <div className="md-tv-board">
      <h1 className="md-tv-heading">
        {t("md.results.title")}
        {view.results?.multiplier === 2 && <span className="md-tv-double">{t("md.doubled")}</span>}
      </h1>
      {results.length === 0 && <p className="md-tv-sub">{t("md.results.empty")}</p>}
      <div ref={grid} className="md-tv-grid md-tv-reveals" style={{ "--cols": columnsFor(results.length) } as CSSProperties}>
        {results.map((r, i) => (
          <RevealedPost key={r.post?.id ?? i} result={r} people={people} index={i} />
        ))}
      </div>
    </div>
  );
}

export function TvStandings({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  return (
    <div className="md-tv-scores">
      <h1 className="md-tv-heading">{t("md.standings.title")}</h1>
      <Standings standings={view.leaderboard?.standings ?? []} people={people} animate />
    </div>
  );
}

/** System notifications in the corner as players finish: "Ana is done". Only
 * ever who, never what. Each lasts a few seconds. */
export function TvPopups({ view, people }: { view: View; people: People }) {
  const { t } = useT();
  const [popups, setPopups] = useState<{ key: string; id: string }[]>([]);
  const seen = useRef(new Set<string>());

  useEffect(() => {
    const fresh = view.progress
      .filter((p) => p.done && !seen.current.has(`${view.clockKey}:${p.playerId}`))
      .map((p) => ({ key: `${view.clockKey}:${p.playerId}`, id: p.playerId }));
    if (fresh.length === 0) return;
    for (const f of fresh) seen.current.add(f.key);
    // The newest four are kept; each fades itself out in CSS (md-popup), so
    // there are no timers to keep track of.
    setPopups((list) => [...list, ...fresh].slice(-4));
  }, [view.progress, view.clockKey]);

  return (
    <div className="md-popups" aria-live="polite">
      {popups.map((p) => (
        <p key={p.key} className="md-popup">
          <span className="md-popup-icon" aria-hidden="true">
            ✔
          </span>
          {view.stage === "twist" ? t("md.popup.posted", { name: people.nameFor(p.id) }) : t("md.popup.done", { name: people.nameFor(p.id) })}
        </p>
      ))}
    </div>
  );
}
