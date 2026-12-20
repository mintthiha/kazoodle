// The little scenes the cast plays in the background of the hub and the join
// screen: a chase, a snowball fight, a game of volleyball, a jump-off. Each is
// a script: where everyone stands and walks, when they jump, change pose or
// get hit, and what flies through the air. Pure, with no DOM and no timers, so
// every scene can be checked without a browser. keyframes.ts turns a script
// into animations; SkitStage.tsx plays them; director.ts picks the next one.
//
// Times are milliseconds from the scene's start. Across the screen, a place is
// a share of the visible width (0 the left edge, 1 the right), or just off one
// side. Heights are design pixels above the floor.

/** A cast member's picture size, in design pixels. */
export const SIZE = 180;

export type Pose = "offer" | "cheer";
export type Facing = "left" | "right";

/** A place across the screen: a share of the visible width, or just out of
 * sight past one edge. */
export type Spot = number | "offL" | "offR";

/** A place in the air: a spot, nudged sideways by dx design pixels, y design
 * pixels above the floor. */
export interface Point {
  at: Spot;
  dx: number;
  y: number;
}

/** One stretch of an actor's time: standing still (from === to) or hopping
 * from one spot to another. An actor's legs follow on from each other with no
 * gaps, from 0 to the end of the scene. */
export interface Leg {
  t0: number;
  t1: number;
  from: Spot;
  to: Spot;
  hop: boolean;
}

export interface Jump {
  t0: number;
  t1: number;
  height: number;
}

export interface Change<T> {
  t: number;
  value: T;
}

export interface Actor {
  /** An index into the cast. */
  who: number;
  legs: Leg[];
  jumps: Jump[];
  /** Which picture shows, from each time on. The first is at 0. */
  poses: Change<Pose>[];
  /** Which way it looks, from each time on. The first is at 0. */
  facings: Change<Facing>[];
  /** When something hits it. */
  hits: number[];
}

/** Something thrown: it arcs from one point to another, peaking at `apex`. */
export interface Flight {
  t0: number;
  t1: number;
  from: Point;
  to: Point;
  apex: number;
  kind: "snow" | "ball";
  /** Bursts where it lands. */
  splat: boolean;
}

/** A volleyball net, standing at a spot from `up` until `down`. */
export interface Net {
  at: number;
  up: number;
  down: number;
}

export type SkitKind = "chase" | "turnabout" | "conga" | "snowball" | "volleyball" | "jumpoff";

export interface Skit {
  /** Counts up, so a new scene is never mistaken for the last one. */
  key: number;
  kind: SkitKind;
  duration: number;
  actors: Actor[];
  flights: Flight[];
  nets: Net[];
}

// ── timings ────────────────────────────────────────────────────────────────

/** How long a chase takes to cross the screen. */
const CROSS_MS = 4800;
/** How far behind the one in front each chaser starts. */
const LAG_MS = 900;
/** Walking on to a spot, and off again. */
const WALK_MS = 1300;
/** How likely the pair just seen chasing comes back the other way. */
const TURNABOUT_ODDS = 0.4;
/** Where the two in a standing scene stand. Clear of the hub's hero in the
 * middle and of the floating pieces nearest the floor, and inside a phone's
 * narrower view. */
const SPOTS: [number, number] = [0.14, 0.8];
/** How likely a chase has three in it instead of two. */
const CONGA_ODDS = 0.2;
/** How often each scene comes up, relative to the others. */
const WEIGHTS: [SkitKind, number][] = [
  ["chase", 3],
  ["snowball", 2],
  ["volleyball", 2],
  ["jumpoff", 1],
];

const sign = (s: Spot) => (s === "offL" ? -Infinity : s === "offR" ? Infinity : s);

/** Builds one actor's timeline, a step at a time, in order. */
class Part {
  private who: number;
  private legs: Leg[] = [];
  private jumps: Jump[] = [];
  private poses: Change<Pose>[];
  private facings: Change<Facing>[];
  private hits: number[] = [];
  /** Where its timeline has got to, and where it is standing then. */
  private t = 0;
  private at: Spot;

  constructor(who: number, at: Spot, pose: Pose = "offer") {
    this.who = who;
    this.at = at;
    this.poses = [{ t: 0, value: pose }];
    this.facings = [{ t: 0, value: "right" }];
  }

  /** Stands still until t0, then hops to `to`, facing the way it goes. */
  walk(t0: number, t1: number, to: Spot): this {
    if (t0 < this.t) throw new Error(`walk at ${t0} starts before the last step ends at ${this.t}`);
    if (t0 > this.t) this.legs.push({ t0: this.t, t1: t0, from: this.at, to: this.at, hop: false });
    this.face(t0, sign(to) > sign(this.at) ? "right" : "left");
    this.legs.push({ t0, t1, from: this.at, to, hop: true });
    this.t = t1;
    this.at = to;
    return this;
  }

  face(t: number, value: Facing): this {
    this.facings.push({ t, value });
    return this;
  }

  pose(t: number, value: Pose): this {
    this.poses.push({ t, value });
    return this;
  }

  jump(t0: number, ms: number, height: number): this {
    this.jumps.push({ t0, t1: t0 + ms, height });
    return this;
  }

  hit(t: number): this {
    this.hits.push(t);
    return this;
  }

  /** The finished timeline, standing still from its last step to `end`. */
  done(end: number): Actor {
    if (end > this.t) this.legs.push({ t0: this.t, t1: end, from: this.at, to: this.at, hop: false });
    // A change at 0 replaces the starting one rather than stacking on it.
    const settle = <T>(changes: Change<T>[]) =>
      changes.filter((c, i) => !changes.slice(i + 1).some((d) => d.t === c.t)).sort((a, b) => a.t - b.t);
    return {
      who: this.who,
      legs: this.legs,
      jumps: [...this.jumps].sort((a, b) => a.t0 - b.t0),
      poses: settle(this.poses),
      facings: settle(this.facings),
      hits: this.hits,
    };
  }
}

// ── the scenes ─────────────────────────────────────────────────────────────

/** A line of the cast runs across: the leader with its arms in the air, the
 * rest after it, holding their props out. */
export function chase(key: number, kind: SkitKind, who: number[], dir: 1 | -1): Skit {
  const [from, to]: Spot[] = dir === 1 ? ["offL", "offR"] : ["offR", "offL"];
  const duration = CROSS_MS + LAG_MS * (who.length - 1);
  const actors = who.map((w, i) =>
    new Part(w, from, i === 0 ? "cheer" : "offer").walk(i * LAG_MS, i * LAG_MS + CROSS_MS, to).done(duration),
  );
  return { key, kind, duration, actors, flights: [], nets: [] };
}

/** Two walk on from either side and pelt each other with snowballs, ducking
 * some and taking others in the face, then walk off. */
export function snowball(key: number, [a, b]: [number, number], random: () => number): Skit {
  const spots = SPOTS;
  const sides = [new Part(a, "offL").walk(0, WALK_MS, spots[0]), new Part(b, "offR").walk(0, WALK_MS, spots[1])];
  sides[0].face(WALK_MS, "right");
  sides[1].face(WALK_MS, "left");
  const flights: Flight[] = [];

  let t = WALK_MS + 300;
  let thrower = random() < 0.5 ? 0 : 1;
  const throws = 4 + Math.floor(random() * 3);
  for (let k = 0; k < throws; k++) {
    const me = sides[thrower];
    const them = sides[1 - thrower];
    /** Which way across the screen this throw goes. */
    const toward = thrower === 0 ? 1 : -1;
    // Wind up with the snowball held high, then let go.
    me.pose(t, "cheer");
    const release = t + 380;
    me.pose(release, "offer");
    const arrive = release + 700;
    const from = { at: spots[thrower], dx: toward * 55, y: 95 };
    const target = { at: spots[1 - thrower], dx: -toward * 10, y: 95 };
    if (random() < 0.65) {
      flights.push({ t0: release, t1: arrive, from, to: target, apex: 190, kind: "snow", splat: true });
      them
        .hit(arrive)
        .pose(arrive, "cheer")
        .pose(arrive + 450, "offer");
    } else {
      // Ducked: it jumps, the snowball sails under its feet and off the screen.
      them.jump(arrive - 230, 480, 120);
      flights.push({ t0: release, t1: arrive, from, to: target, apex: 190, kind: "snow", splat: false });
      flights.push({
        t0: arrive,
        t1: arrive + 500,
        from: target,
        to: { at: thrower === 0 ? "offR" : "offL", dx: 0, y: 0 },
        apex: 110,
        kind: "snow",
        splat: false,
      });
    }
    t = arrive + 500;
    // Usually it is the other one's turn; now and then the same one goes again.
    if (random() < 0.8) thrower = 1 - thrower;
  }

  const end = t + 300 + WALK_MS;
  sides[0].walk(t + 300, end, "offL");
  sides[1].walk(t + 300, end, "offR");
  return { key, kind: "snowball", duration: end, actors: sides.map((s) => s.done(end)), flights, nets: [] };
}

/** A net comes up and two knock a ball back and forth over it, until one
 * spikes it past the other, who jumps far too late. Then they walk off. */
export function volleyball(key: number, [a, b]: [number, number], random: () => number): Skit {
  const spots = SPOTS;
  const sides = [new Part(a, "offL").walk(0, WALK_MS, spots[0]), new Part(b, "offR").walk(0, WALK_MS, spots[1])];
  sides[0].face(WALK_MS, "right");
  sides[1].face(WALK_MS, "left");
  const flights: Flight[] = [];
  const toward = (side: number) => (side === 0 ? 1 : -1);

  // The serve: tossed straight up, hit on the way down.
  let hitter = random() < 0.5 ? 0 : 1;
  let t = WALK_MS + 400;
  const hand = { at: spots[hitter], dx: toward(hitter) * 40, y: 110 };
  flights.push({ t0: t, t1: t + 600, from: hand, to: { ...hand, y: 190 }, apex: 330, kind: "ball", splat: false });
  t += 600;

  const hits = 4 + Math.floor(random() * 4);
  for (let k = 0; k < hits; k++) {
    const me = sides[hitter];
    const them = sides[1 - hitter];
    me.pose(t - 150, "cheer")
      .pose(t + 250, "offer")
      .jump(t - 200, 400, 55);
    const from = { at: spots[hitter], dx: toward(hitter) * 40, y: 190 };
    if (k < hits - 1) {
      const to = { at: spots[1 - hitter], dx: -toward(hitter) * 40, y: 190 };
      flights.push({ t0: t, t1: t + 1100, from, to, apex: 360, kind: "ball", splat: false });
      t += 1100;
      hitter = 1 - hitter;
      continue;
    }
    // The spike: it lands just behind the other one, who jumps once it has gone.
    const land = t + 800;
    const floor = { at: spots[1 - hitter], dx: toward(hitter) * 80, y: 0 };
    flights.push({ t0: t, t1: land, from, to: floor, apex: 300, kind: "ball", splat: false });
    flights.push({
      t0: land,
      t1: land + 600,
      from: floor,
      to: { at: hitter === 0 ? "offR" : "offL", dx: 0, y: 0 },
      apex: 90,
      kind: "ball",
      splat: false,
    });
    them.jump(land + 60, 380, 45);
    me.jump(land + 200, 400, 70)
      .pose(land + 200, "cheer")
      .jump(land + 700, 400, 70)
      .pose(land + 1150, "offer");
    t = land + 1400;
  }

  const end = t + WALK_MS;
  sides[0].walk(t, end, "offL");
  sides[1].walk(t, end, "offR");
  return {
    key,
    kind: "volleyball",
    duration: end,
    actors: sides.map((s) => s.done(end)),
    flights,
    nets: [{ at: (spots[0] + spots[1]) / 2, up: 300, down: t }],
  };
}

/** Two take turns jumping, each trying to outdo the last, arms in the air. */
export function jumpoff(key: number, [a, b]: [number, number], random: () => number): Skit {
  const spots = SPOTS;
  const sides = [new Part(a, "offL").walk(0, WALK_MS, spots[0]), new Part(b, "offR").walk(0, WALK_MS, spots[1])];
  sides[0].face(WALK_MS, "right");
  sides[1].face(WALK_MS, "left");

  let t = WALK_MS + 400;
  let jumper = random() < 0.5 ? 0 : 1;
  const turns = 4 + Math.floor(random() * 2);
  for (let k = 0; k < turns; k++) {
    const height = 60 + k * 45;
    const ms = 300 + height * 1.6;
    sides[jumper]
      .pose(t, "cheer")
      .jump(t, ms, height)
      .pose(t + ms, "offer");
    t += ms + 350;
    jumper = 1 - jumper;
  }

  const end = t + WALK_MS;
  sides[0].walk(t, end, "offL");
  sides[1].walk(t, end, "offR");
  return { key, kind: "jumpoff", duration: end, actors: sides.map((s) => s.done(end)), flights: [], nets: [] };
}

// ── what comes next ────────────────────────────────────────────────────────

/** `count` different cast members in a random order. */
export function pickDistinct(castSize: number, count: number, random: () => number): number[] {
  const pool = Array.from({ length: castSize }, (_, i) => i);
  const n = Math.min(count, castSize);
  for (let i = 0; i < n; i++) {
    const j = i + Math.floor(random() * (pool.length - i));
    [pool[i], pool[j]] = [pool[j], pool[i]];
  }
  return pool.slice(0, n);
}

/** Picks one of `kinds` by weight. */
function pickKind(kinds: [SkitKind, number][], random: () => number): SkitKind {
  const total = kinds.reduce((sum, [, w]) => sum + w, 0);
  let roll = random() * total;
  for (const [kind, w] of kinds) {
    roll -= w;
    if (roll < 0) return kind;
  }
  return kinds[kinds.length - 1][0];
}

/**
 * The scene after `prev` (null for the first). After a chase of two, the same
 * pair sometimes comes back the other way with the chaser now running away:
 * the old cartoon turnabout, never twice in a row. Otherwise any scene, by
 * weight, but never the same standing scene twice running. `random` is
 * Math.random in the app and a fixed sequence in tests.
 */
export function nextSkit(prev: Skit | null, castSize: number, random: () => number = Math.random): Skit {
  const key = (prev?.key ?? 0) + 1;
  if (prev?.kind === "chase" && prev.actors.length === 2 && random() < TURNABOUT_ODDS) {
    const [leader, chaser] = prev.actors;
    const wentRight = leader.legs.some((l) => l.hop && l.to === "offR");
    return chase(key, "turnabout", [chaser.who, leader.who], wentRight ? -1 : 1);
  }
  const kinds = WEIGHTS.filter(([kind]) => kind === "chase" || kind !== prev?.kind);
  const kind = pickKind(kinds, random);
  if (kind === "chase") {
    const dir = random() < 0.5 ? 1 : -1;
    const conga = castSize >= 3 && random() < CONGA_ODDS;
    return chase(key, conga ? "conga" : "chase", pickDistinct(castSize, conga ? 3 : 2, random), dir);
  }
  const [a, b] = pickDistinct(castSize, 2, random);
  if (kind === "snowball") return snowball(key, [a, b], random);
  if (kind === "volleyball") return volleyball(key, [a, b], random);
  return jumpoff(key, [a, b], random);
}

/** The quiet between one scene and the next, in milliseconds. */
export function gapMs(random: () => number = Math.random): number {
  return 1500 + random() * 3000;
}
