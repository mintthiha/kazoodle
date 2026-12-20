// Which scene comes next, and how long to wait for it. Pure, like the scenes:
// director.ts holds the timers.

import { avalanche, banana, leapfrog, potato, tower, trampoline, ufo } from "./antics";
import { type Skit, type SkitKind, chase, jumpoff, pickDistinct, snowball, volleyball } from "./skits";

/** How likely the pair just seen chasing comes back the other way. */
const TURNABOUT_ODDS = 0.4;
/** How likely a chase has three in it instead of two. */
const CONGA_ODDS = 0.2;

/** A scene to draw from the hat: how often it comes up, relative to the others,
 * how many it takes, and who writes it. */
interface Entry {
  kind: SkitKind;
  weight: number;
  needs: number;
  write: (key: number, who: number[], random: () => number) => Skit;
}

/** Writes a chase between whoever is given. */
const anyChase: Entry["write"] = (key, who, random) =>
  chase(key, who.length > 2 ? "conga" : "chase", who, random() < 0.5 ? 1 : -1);

const HAT: Entry[] = [
  { kind: "chase", weight: 3, needs: 2, write: anyChase },
  { kind: "snowball", weight: 2, needs: 2, write: (key, [a, b], random) => snowball(key, [a, b], random) },
  { kind: "volleyball", weight: 2, needs: 2, write: (key, [a, b], random) => volleyball(key, [a, b], random) },
  { kind: "jumpoff", weight: 1, needs: 2, write: (key, [a, b], random) => jumpoff(key, [a, b], random) },
  { kind: "banana", weight: 2, needs: 2, write: banana },
  { kind: "potato", weight: 2, needs: 2, write: potato },
  { kind: "avalanche", weight: 2, needs: 2, write: avalanche },
  { kind: "tower", weight: 2, needs: 3, write: tower },
  { kind: "leapfrog", weight: 2, needs: 2, write: leapfrog },
  { kind: "trampoline", weight: 2, needs: 2, write: trampoline },
  { kind: "ufo", weight: 2, needs: 2, write: ufo },
];

/** Draws one of `entries` by weight. */
function draw(entries: Entry[], random: () => number): Entry {
  let roll = random() * entries.reduce((sum, e) => sum + e.weight, 0);
  for (const e of entries) {
    roll -= e.weight;
    if (roll < 0) return e;
  }
  return entries[entries.length - 1];
}

/**
 * The scene after `prev` (null for the first). After a chase of two, the same
 * pair sometimes comes back the other way with the chaser now running away:
 * the old cartoon turnabout, never twice in a row. Otherwise any scene the cast
 * is big enough for, by weight, but never the same one twice running, chases
 * aside. `random` is Math.random in the app and a fixed sequence in tests.
 */
export function nextSkit(prev: Skit | null, castSize: number, random: () => number = Math.random): Skit {
  const key = (prev?.key ?? 0) + 1;
  if (prev?.kind === "chase" && prev.actors.length === 2 && random() < TURNABOUT_ODDS) {
    const [leader, chaser] = prev.actors;
    const wentRight = leader.legs.some((l) => l.hop && l.to === "offR");
    return chase(key, "turnabout", [chaser.who, leader.who], wentRight ? -1 : 1);
  }
  const entry = draw(
    HAT.filter((e) => e.needs <= castSize && (e.kind === "chase" || e.kind !== prev?.kind)),
    random,
  );
  const extra = entry.kind === "chase" && castSize >= 3 && random() < CONGA_ODDS ? 1 : 0;
  return entry.write(key, pickDistinct(castSize, entry.needs + extra, random), random);
}

/** The quiet between one scene and the next, in milliseconds. */
export function gapMs(random: () => number = Math.random): number {
  return 1500 + random() * 3000;
}
