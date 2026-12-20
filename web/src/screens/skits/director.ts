import { type Skit, gapMs, nextSkit } from "./skits";

/** A scene on stage, and when it started on the page's animation clock. Every
 * stage that draws it starts its animations at that time, so a stage that
 * appears halfway through (the join screen, after Play) picks the scene up
 * where it is rather than starting it again. */
export interface Showing {
  skit: Skit;
  start: number;
}

/** The first scene waits for the hub's opening to finish. */
const FIRST_MS = 1600;
/** How long the show keeps going with nobody watching. Going from the hub to
 * the join screen unmounts one stage a moment before the next one mounts. */
const GRACE_MS = 1000;

export interface DirectorDeps {
  castSize: number;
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
 */
export function createDirector({ castSize, now, random = Math.random }: DirectorDeps) {
  let showing: Showing | null = null;
  let prev: Skit | null = null;
  const watchers = new Set<() => void>();
  /** The timer that moves the show on, or 0 when it is stopped. */
  let timer: ReturnType<typeof setTimeout> | 0 = 0;
  /** The timer that stops the show once nobody is watching. */
  let stopping: ReturnType<typeof setTimeout> | 0 = 0;

  const tell = () => watchers.forEach((w) => w());

  const play = () => {
    const skit = nextSkit(prev, castSize, random);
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
  };

  return {
    subscribe(watcher: () => void): () => void {
      watchers.add(watcher);
      if (stopping) clearTimeout(stopping);
      stopping = 0;
      if (!timer) timer = setTimeout(play, FIRST_MS);
      return () => {
        watchers.delete(watcher);
        if (watchers.size === 0) stopping = setTimeout(stop, GRACE_MS);
      };
    },
    getSnapshot(): Showing | null {
      return showing;
    },
  };
}

export type Director = ReturnType<typeof createDirector>;
