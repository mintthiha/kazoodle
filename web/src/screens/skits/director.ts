import { WIPE_MS } from "../home/slideMath";
import { gapMs, nextSkit } from "./next";
import type { Skit } from "./skits";
import { specialFor } from "./specials";

/** A scene on stage, and when it started on the page's animation clock. Every
 * stage that draws it starts its animations at that time, so a stage that
 * appears halfway through (the join screen, after Play) picks the scene up
 * where it is rather than starting it again. */
export interface Showing {
  skit: Skit;
  start: number;
}

/** A scene waits this long after someone arrives, for the hub's opening or a
 * change of slide to finish first. */
const ARRIVE_MS = 1600;
/** Once a game's own scene has played, how often it comes up again rather than
 * one of the scenes that play everywhere. */
const SPECIAL_ODDS = 0.5;
/** How long the show keeps going with nobody watching. Going from the hub to
 * the join screen unmounts one stage a moment before the next one mounts. */
const GRACE_MS = 1000;

export interface DirectorDeps {
  /** The cast members' ids, in order. */
  cast: readonly string[];
  /** The animation clock: document.timeline.currentTime in the page. */
  now: () => number;
  random?: () => number;
}

/**
 * Runs the show: a scene, a quiet gap, the next scene, for as long as at
 * least one stage is watching. It is a small store in the shape React's
 * useSyncExternalStore wants (subscribe and getSnapshot), so that the hub and
 * the join screen, which never share a parent, share one show.
 *
 * Its only timer is either the end of the current scene or the end of the
 * gap. Nothing runs once the last watcher has been gone for GRACE_MS.
 *
 * Most scenes play on any game's screen and carry on through a change of
 * slide. Each game also has one of its own (specials.ts), which plays only
 * there, so the show has to be told which game is on screen: see visit.
 */
export function createDirector({ cast, now, random = Math.random }: DirectorDeps) {
  let showing: Showing | null = null;
  let prev: Skit | null = null;
  const watchers = new Set<() => void>();
  /** The timer that moves the show on, or 0 when it is stopped. */
  let timer: ReturnType<typeof setTimeout> | 0 = 0;
  /** The timer that stops the show once nobody is watching. */
  let stopping: ReturnType<typeof setTimeout> | 0 = 0;

  /** The game on screen, and whether a person chose to be there. */
  let game: string | null = null;
  let chosen = false;
  /** Whether this visit to the game has yet to see the game's own scene. */
  let owed = false;

  const tell = () => watchers.forEach((w) => w());

  const play = () => {
    const own = chosen && (owed || (!prev?.game && random() < SPECIAL_ODDS));
    const key = (prev?.key ?? 0) + 1;
    const skit = (own && game && specialFor(game, key, cast, random)) || nextSkit(prev, cast.length, random);
    owed = false;
    prev = skit;
    showing = { skit, start: now() };
    tell();
    timer = setTimeout(rest, skit.duration);
  };

  const rest = () => {
    showing = null;
    tell();
    timer = setTimeout(play, gapMs(random));
  };

  const stop = () => {
    stopping = 0;
    if (timer) clearTimeout(timer);
    timer = 0;
    showing = null;
    // Coming back later counts as a new visit, even to the same game.
    game = null;
  };

  return {
    subscribe(watcher: () => void): () => void {
      watchers.add(watcher);
      if (stopping) clearTimeout(stopping);
      stopping = 0;
      if (!timer) timer = setTimeout(play, ARRIVE_MS);
      return () => {
        watchers.delete(watcher);
        if (watchers.size === 0) stopping = setTimeout(stop, GRACE_MS);
      };
    },
    /**
     * Says which game is on screen, and whether a person chose it. A game's
     * own scene only plays when someone did: the hub moves on by itself every
     * couple of seconds, which would cut every one of them short.
     */
    visit(nextGame: string, nextChosen: boolean) {
      const moved = nextGame !== game;
      if (!moved && nextChosen === chosen) return;
      game = nextGame;
      chosen = nextChosen;
      if (moved) owed = true;
      if (!timer) return;
      if (showing) {
        // Another game's own scene leaves with its slide. It is cleared once
        // the wipe has covered it, not before.
        if (showing.skit.game && showing.skit.game !== game) {
          clearTimeout(timer);
          timer = setTimeout(rest, WIPE_MS);
        }
        return;
      }
      // Between scenes: no need to sit out the rest of the gap.
      if (chosen && owed) {
        clearTimeout(timer);
        timer = setTimeout(play, ARRIVE_MS);
      }
    },
    getSnapshot(): Showing | null {
      return showing;
    },
  };
}

export type Director = ReturnType<typeof createDirector>;
