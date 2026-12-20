import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createDirector } from "./director";

// The director's timers run on vitest's fake clock, moved by hand, so "wait a
// whole scene" takes no time. Date.now is faked along with them and stands in
// for the page's animation clock.
describe("director", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  const cast = ["duck", "frog", "cactus", "ghost", "toast", "monster", "cat", "penguin"];
  const make = () => createDirector({ cast, now: () => Date.now(), random: () => 0.3 });

  it("starts the first scene a moment after someone starts watching", () => {
    const d = make();
    const seen = vi.fn();
    d.subscribe(seen);
    expect(d.getSnapshot()).toBeNull();
    vi.advanceTimersByTime(1600);
    const showing = d.getSnapshot();
    expect(showing?.skit.key).toBe(1);
    expect(showing?.start).toBe(Date.now());
    expect(seen).toHaveBeenCalledTimes(1);
  });

  it("gives the same snapshot until something changes", () => {
    const d = make();
    d.subscribe(() => {});
    vi.advanceTimersByTime(1600);
    expect(d.getSnapshot()).toBe(d.getSnapshot());
  });

  it("clears the stage when a scene ends, then plays the next after a gap", () => {
    const d = make();
    d.subscribe(() => {});
    vi.advanceTimersByTime(1600);
    const first = d.getSnapshot();
    vi.advanceTimersByTime(first?.skit.duration ?? 0);
    expect(d.getSnapshot()).toBeNull();
    // The gap with random() = 0.3 is 1500 + 0.3 * 3000.
    vi.advanceTimersByTime(2400);
    expect(d.getSnapshot()?.skit.key).toBe(2);
  });

  it("keeps the same scene going when one watcher leaves and another arrives straight after", () => {
    const d = make();
    const leave = d.subscribe(() => {});
    vi.advanceTimersByTime(1600);
    const showing = d.getSnapshot();
    leave();
    vi.advanceTimersByTime(50);
    d.subscribe(() => {});
    expect(d.getSnapshot()).toBe(showing);
  });

  it("stops once nobody has watched for a while, and starts afresh for the next watcher", () => {
    const d = make();
    const leave = d.subscribe(() => {});
    vi.advanceTimersByTime(1600);
    leave();
    vi.advanceTimersByTime(1000);
    expect(d.getSnapshot()).toBeNull();
    // Nothing moves on while nobody watches.
    vi.advanceTimersByTime(60_000);
    expect(d.getSnapshot()).toBeNull();
    const seen = vi.fn();
    d.subscribe(seen);
    vi.advanceTimersByTime(1600);
    expect(d.getSnapshot()?.skit.key).toBe(2);
    expect(seen).toHaveBeenCalledTimes(1);
  });

  it("does not start two shows for two watchers", () => {
    const d = make();
    const seen = vi.fn();
    d.subscribe(seen);
    d.subscribe(() => {});
    vi.advanceTimersByTime(1600);
    expect(seen).toHaveBeenCalledTimes(1);
    expect(d.getSnapshot()?.skit.key).toBe(1);
  });

  describe("a game's own scene", () => {
    it("plays first on a game a person chose", () => {
      const d = make();
      d.subscribe(() => {});
      d.visit("shirts", true);
      vi.advanceTimersByTime(1600);
      expect(d.getSnapshot()?.skit.game).toBe("shirts");
    });

    it("never plays while the hub is moving on by itself", () => {
      const d = make();
      d.subscribe(() => {});
      for (let i = 0; i < 200; i++) {
        d.visit(i % 2 ? "shirts" : "lastcall", false);
        vi.advanceTimersByTime(2600);
        expect(d.getSnapshot()?.skit.game).toBeUndefined();
      }
    });

    it("does not cut short a scene that plays everywhere, and comes next after it", () => {
      const d = make();
      d.subscribe(() => {});
      vi.advanceTimersByTime(1600);
      const showing = d.getSnapshot();
      d.visit("shirts", true);
      vi.advanceTimersByTime((showing?.skit.duration ?? 0) - 1);
      expect(d.getSnapshot()).toBe(showing);
      vi.advanceTimersByTime(1 + 2400);
      expect(d.getSnapshot()?.skit.game).toBe("shirts");
    });

    it("skips the rest of a gap when someone arrives in one", () => {
      const d = createDirector({ cast, now: () => Date.now(), random: () => 0.99 });
      d.subscribe(() => {});
      vi.advanceTimersByTime(1600);
      vi.advanceTimersByTime(d.getSnapshot()?.skit.duration ?? 0);
      expect(d.getSnapshot()).toBeNull();
      d.visit("encore", true);
      vi.advanceTimersByTime(1600);
      expect(d.getSnapshot()?.skit.game).toBe("encore");
    });

    it("leaves with its game, once the wipe has covered it", () => {
      const d = make();
      d.subscribe(() => {});
      d.visit("shirts", true);
      vi.advanceTimersByTime(1600);
      d.visit("lastcall", true);
      vi.advanceTimersByTime(900);
      expect(d.getSnapshot()?.skit.game).toBe("shirts");
      vi.advanceTimersByTime(100);
      expect(d.getSnapshot()).toBeNull();
      vi.advanceTimersByTime(2400);
      expect(d.getSnapshot()?.skit.game).toBe("lastcall");
    });

    it("carries on from the hub to the join screen of the same game", () => {
      const d = make();
      const leave = d.subscribe(() => {});
      d.visit("shirts", true);
      vi.advanceTimersByTime(1600);
      const showing = d.getSnapshot();
      leave();
      d.subscribe(() => {});
      d.visit("shirts", true);
      vi.advanceTimersByTime(2000);
      expect(d.getSnapshot()).toBe(showing);
    });

    it("falls back to the others for a game that has none", () => {
      const d = make();
      d.subscribe(() => {});
      d.visit("chess", true);
      vi.advanceTimersByTime(1600);
      expect(d.getSnapshot()?.skit.key).toBe(1);
      expect(d.getSnapshot()?.skit.game).toBeUndefined();
    });
  });
});
