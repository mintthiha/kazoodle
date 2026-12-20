// Shared by the scene tests: the rules every scene must keep, and dice that
// roll the same way every time.

import { expect } from "vitest";
import { NET_MS } from "./keyframes";
import type { Skit } from "./skits";

/** A repeatable stand-in for Math.random. */
export function seeded(seed: number): () => number {
  let a = seed;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

export const offScreen = (s: unknown) => s === "offL" || s === "offR";

/** Every rule a scene must keep for SkitStage to play it without a glitch. */
export function expectPlayable(skit: Skit) {
  expect(skit.duration).toBeGreaterThan(0);
  const who = skit.actors.map((a) => a.who);
  expect(new Set(who).size).toBe(who.length);

  for (const a of skit.actors) {
    // Legs run from 0 to the end with no gaps or overlaps.
    expect(a.legs[0].t0).toBe(0);
    expect(a.legs.at(-1)?.t1).toBe(skit.duration);
    a.legs.forEach((l, i) => {
      expect(l.t1).toBeGreaterThanOrEqual(l.t0);
      if (i > 0) {
        expect(l.t0).toBe(a.legs[i - 1].t1);
        expect(l.from).toBe(a.legs[i - 1].to);
      }
      // Nobody slides along the floor: without a hop, only a jump moves them.
      if (!l.hop && l.to !== l.from) expect(a.jumps.some((j) => j.t0 <= l.t0 && l.t1 <= j.t1)).toBe(true);
    });
    // Nobody pops in or out: everyone starts and ends out of sight.
    expect(offScreen(a.legs[0].from)).toBe(true);
    expect(offScreen(a.legs.at(-1)?.to)).toBe(true);

    a.jumps.forEach((j, i) => {
      expect(j.t1).toBeGreaterThan(j.t0);
      expect(j.height).toBeGreaterThan(0);
      expect(j.height).toBeGreaterThanOrEqual(Math.max(j.to, a.jumps[i - 1]?.to ?? 0));
      expect(j.t1).toBeLessThanOrEqual(skit.duration);
      if (i > 0) expect(j.t0).toBeGreaterThanOrEqual(a.jumps[i - 1].t1);
    });
    // Back on the floor by the end, and never hopping along in mid-air.
    expect(a.jumps.at(-1)?.to ?? 0).toBe(0);
    for (const l of a.legs.filter((l) => l.hop)) {
      expect(a.jumps.filter((j) => j.t1 <= l.t0).at(-1)?.to ?? 0).toBe(0);
    }
    a.moves.forEach((m, i) => {
      expect(m.t1).toBeGreaterThan(m.t0);
      expect(m.t1).toBeLessThanOrEqual(skit.duration);
      if (i > 0) expect(m.t0).toBeGreaterThanOrEqual(a.moves[i - 1].t1);
    });
    for (const track of [a.poses, a.facings]) {
      expect(track[0].t).toBe(0);
      const times = track.map((c) => c.t);
      expect(times).toEqual([...times].sort((x, y) => x - y));
      expect(new Set(times).size).toBe(times.length);
      expect(times.at(-1)).toBeLessThan(skit.duration);
    }
    for (const t of a.hits) expect(t).toBeLessThan(skit.duration);
    expect(a.wears[0].t).toBe(0);
    // One bubble at a time, or they would sit on top of each other.
    a.says.forEach((s, i) => {
      expect(s.t1).toBeGreaterThan(s.t0);
      expect(s.t1).toBeLessThanOrEqual(skit.duration);
      if (i > 0) expect(s.t0).toBeGreaterThanOrEqual(a.says[i - 1].t1);
    });
  }

  for (const f of skit.flights) {
    expect(f.t1).toBeGreaterThan(f.t0);
    expect(f.t0).toBeGreaterThanOrEqual(0);
    expect(f.t1).toBeLessThanOrEqual(skit.duration);
    expect(f.apex).toBeGreaterThanOrEqual(Math.max(f.from.y, f.to.y));
  }
  for (const n of skit.nets) {
    expect(n.down).toBeGreaterThan(n.up + NET_MS);
    expect(n.down + NET_MS).toBeLessThanOrEqual(skit.duration);
  }
}
