// The sillier scenes that play on any game's screen: slapstick with a banana
// peel, a bomb, a giant snowball, a human tower, a trampoline and a UFO. They
// are scripts like the ones in skits.ts, and follow the same rules: whoever
// stands still uses SPOTS, which the hub's hero and floating pieces leave
// clear. The one exception is leapfrog, which never stays anywhere for long.
//
// Each is written to happen from left to right, and half the time it is
// turned round (see mirror), so no scene always comes from the same side.

import {
  type Actor,
  type Facing,
  type Flight,
  Part,
  type Point,
  SPOTS,
  type Skit,
  type SkitKind,
  type Spot,
  WALK_MS,
} from "./skits";
import { type Script, carry, celebrate, facingPair, rest, walkOff } from "./staging";

type Writer = (key: number, who: number[], random: () => number) => Skit;

const [LEFT, RIGHT] = SPOTS;

// ── turning a scene round ──────────────────────────────────────────────────

/** The place a spot changes with. The two standing spots swap, and everything
 * else turns about the point halfway between them. */
function across(at: Spot): Spot {
  if (at === "offL") return "offR";
  if (at === "offR") return "offL";
  // Rounded, so that a standing spot lands exactly on the other one.
  return Math.round((LEFT + RIGHT - at) * 1000) / 1000;
}

/** The same scene seen in a mirror: everyone and everything goes the other way. */
export function mirror(script: Script): Script {
  const point = (p: Point): Point => ({ at: across(p.at), dx: -p.dx, y: p.y });
  const other: Record<Facing, Facing> = { left: "right", right: "left" };
  return {
    duration: script.duration,
    actors: script.actors.map((a): Actor => ({
      ...a,
      legs: a.legs.map((l) => ({ ...l, from: across(l.from), to: across(l.to) })),
      facings: a.facings.map((f) => ({ ...f, value: other[f.value] })),
      moves: a.moves.map((m) => ({ ...m, dir: m.dir === 1 ? -1 : 1 })),
    })),
    flights: script.flights.map((f) => ({ ...f, from: point(f.from), to: point(f.to) })),
  };
}

/** Makes a scene out of a left-to-right script, turned round half the time. */
function either(kind: SkitKind, write: (who: number[]) => Script): Writer {
  return (key, who, random) => {
    const script = write(who);
    return { key, kind, nets: [], ...(random() < 0.5 ? mirror(script) : script) };
  };
}

// ── the scenes ─────────────────────────────────────────────────────────────

/** One drops a banana peel and leaves. Another strolls along and slips on it,
 * which sends the peel on ahead, and slips on it again. */
export const banana = either("banana", ([victim, litterer]) => {
  const hand = { dx: -55, y: 105 };
  const drop = WALK_MS + 800;
  const lands = drop + 900;
  const eater = new Part(litterer, "offR")
    .walk(0, WALK_MS, RIGHT)
    .say(WALK_MS, 700, "heart")
    .pose(drop - 250, "cheer")
    .pose(drop + 200, "offer")
    .walk(drop + 100, drop + 100 + WALK_MS, "offR");

  const first = lands + 1300;
  const second = first + 4600;
  const end = second + 1750 + 1000;
  const walker = new Part(victim, "offL")
    .walk(first - 2800, first, RIGHT)
    .say(first - 1900, 1000, "note")
    .move("slip", first, 1700, 1)
    .say(first + 1750, 750, { text: "#!?" })
    .walk(first + 2300, second, LEFT)
    .move("slip", second, 1700, -1)
    .say(second + 700, 900, { text: "…" })
    .walk(second + 1750, end, "offL");

  const floor = (at: Spot): Point => ({ at, dx: 0, y: 12 });
  const peel = (t0: number, t1: number, from: Point, to: Point, apex: number): Flight => ({
    t0,
    t1,
    from,
    to,
    apex,
    kind: "banana",
    splat: false,
  });
  return {
    duration: end,
    actors: [eater.done(end), walker.done(end)],
    flights: [
      carry("banana", [0, WALK_MS], ["offR", RIGHT], hand),
      rest("banana", WALK_MS, drop, { at: RIGHT, ...hand }),
      peel(drop, lands, { at: RIGHT, ...hand }, floor(RIGHT), 330),
      rest("banana", lands, first, floor(RIGHT)),
      peel(first, first + 1200, floor(RIGHT), floor(LEFT), 420),
      rest("banana", first + 1200, second, floor(LEFT)),
      peel(second, second + 800, floor(LEFT), floor("offL"), 300),
    ],
  };
});

/** Two throw a lit bomb at each other, counting down, faster and faster, until
 * it goes off in somebody's hands. */
export const potato = either("potato", (who) => {
  const sides = facingPair(who);
  const hold = (side: number): Point => ({ at: SPOTS[side], dx: side === 0 ? 60 : -60, y: 105 });
  const flights: Flight[] = [carry("bomb", [0, WALK_MS], ["offL", LEFT], hold(0))];
  const throwMs = 620;

  let t = WALK_MS;
  let side = 0;
  for (let count = 5; count >= 1; count--) {
    const wait = 260 + count * 90;
    sides[side].say(t, wait + 150, { text: String(count) });
    flights.push(rest("bomb", t, t + wait, hold(side)));
    t += wait;
    if (count === 1) break;
    sides[side].pose(t - 160, "cheer").pose(t + 160, "offer");
    sides[1 - side].jump(t + throwMs - 170, 320, 35);
    flights.push({
      t0: t,
      t1: t + throwMs,
      from: hold(side),
      to: hold(1 - side),
      apex: 260,
      kind: "bomb",
      splat: false,
    });
    t += throwMs;
    side = 1 - side;
  }

  const burst = { at: SPOTS[side], dx: 0, y: 75 };
  flights.push({ ...rest("boom", t, t + 450, burst), scale: [0.5, 1.35], splat: true });
  sides[side]
    .move("charred", t, 2400)
    .pose(t, "cheer")
    .pose(t + 900, "offer")
    .say(t + 900, 900, { text: "…" })
    // Shakes the soot off.
    .hit(t + 1950);
  sides[1 - side].say(t + 1000, 1300, { text: "HA HA" });
  celebrate(sides[1 - side], t + 1000);
  return walkOff(sides, t + 2700, flights);
});

/** One runs for it, with a snowball that grows as it rolls right behind. The
 * other, standing about, does not get out of the way. */
export const avalanche = either("avalanche", ([runs, stands]) => {
  const roll = 1900;
  const over = roll + 3500;
  const gone = over + 1300;
  const up = over + 2300;
  const end = up + 700 + WALK_MS;
  const runner = new Part(runs, "offL", "cheer").walk(900, 5100, "offR").say(1700, 1000, { text: "!!!" });
  const bystander = new Part(stands, "offR")
    .walk(0, WALK_MS, RIGHT)
    .face(WALK_MS, "right")
    .say(WALK_MS + 300, 1300, "note")
    .face(over - 1500, "left")
    .say(over - 1400, 600, { text: "?" })
    .say(over - 700, 600, { text: "!" })
    .pose(over - 700, "cheer")
    .jump(over - 700, 320, 45)
    .move("flat", over - 40, 2300)
    .pose(up, "offer")
    .say(up, 800, { text: "…" })
    .walk(up + 700, end, "offR");
  const ball = (t0: number, t1: number, from: Spot, to: Spot, scale: [number, number]): Flight => ({
    t0,
    t1,
    from: { at: from, dx: 0, y: 66 },
    to: { at: to, dx: 0, y: 66 },
    apex: 66,
    kind: "boulder",
    splat: false,
    scale,
  });
  return {
    duration: end,
    actors: [runner.done(end), bystander.done(end)],
    // In two parts, so that it is on top of the bystander at the same moment
    // however wide the screen is.
    flights: [ball(roll, over, "offL", RIGHT, [0.45, 1.35]), ball(over, gone, RIGHT, "offR", [1.35, 1.65])],
  };
});

/** How far up standing on someone's shoulders is. */
const STOREY = 115;

/** Three climb on each other's shoulders, very pleased with themselves. Then
 * the one at the bottom wanders off, and it takes the others a moment. */
export const tower = either("tower", ([bottom, middle, top]) => {
  const bounce = 4150;
  const leaves = 5500;
  const drop = 7450;
  const end = 11_300;

  const base = new Part(bottom, "offL").walk(0, WALK_MS, LEFT);
  const second = new Part(middle, "offL").leap(1700, 800, LEFT, 270, STOREY);
  const third = new Part(top, "offL").leap(2950, 900, LEFT, 400, STOREY * 2);
  // All three bounce as one: the same jump, each from its own level.
  [base, second, third].forEach((p, i) => {
    const level = i * STOREY;
    p.pose(bounce, "cheer")
      .jump(bounce, 420, level + 55, level)
      .jump(bounce + 460, 420, level + 55, level)
      .pose(bounce + 1000, "offer");
  });

  base.say(leaves - 100, 900, "note").walk(leaves, leaves + WALK_MS, "offL");
  third.say(leaves + 800, 500, { text: "?" }).say(leaves + 1400, 600, { text: "!" });
  for (const p of [second, third]) p.pose(leaves + 1400, "cheer").pose(drop + 1000, "offer");
  second
    .jump(drop, 360, STOREY)
    .move("flat", drop + 360, 2300)
    .say(drop + 2700, 900, { text: "#!?" })
    .walk(drop + 2750, end, "offL");
  // Lands on the other one, who is already flat.
  third
    .jump(drop + 250, 520, STOREY * 2, 24)
    .move("flat", drop + 770, 1100)
    .leap(drop + 1900, 700, "offL", 170);
  // Drawn from the top down, so that each stands behind the shoulders it is on.
  return { duration: end, actors: [third, second, base].map((p) => p.done(end)), flights: [] };
});

/** Two cross the screen by jumping over each other, turn and turn about. */
export const leapfrog = either("leapfrog", ([a, b]) => {
  const stops = [0.1, 0.26, 0.42, 0.58, 0.74, 0.9];
  const leapMs = 620;
  const beat = 780;
  let back = new Part(a, "offL").walk(300, 1200, stops[0]);
  let front = new Part(b, "offL").walk(0, 1100, stops[1]);
  const actors = [back, front];
  let t = 1400;
  for (let i = 0; i < stops.length - 1; i++) {
    front.move("duck", t - 60, leapMs + 80);
    back.pose(t, "cheer").pose(t + leapMs, "offer");
    back.leap(t, leapMs, stops[i + 2] ?? "offR", 175);
    // A somersault every other time, for showing off.
    if (i % 2 === 1) back.move("flip", t, leapMs);
    [back, front] = [front, back];
    t += beat;
  }
  const end = t + 900;
  back.walk(t, end, "offR");
  return { duration: end, actors: actors.map((p) => p.done(end)), flights: [] };
});

/** How far up a trampoline's bed is. */
const BED = 58;

/** One bounces higher and higher on a trampoline until it is out of sight, and
 * is gone for rather a long time. */
export const trampoline = either("trampoline", ([watches, bounces]) => {
  const mat = { at: RIGHT, dx: 0, y: 30 };
  const watcher = new Part(watches, "offL").walk(0, WALK_MS, LEFT);
  const on = WALK_MS + 100;
  const bouncer = new Part(bounces, "offR").leap(on, 700, RIGHT, 210, BED).face(on + 700, "left");

  let t = on + 700;
  bouncer.pose(t, "cheer");
  bouncer.jump(t, 720, 210, BED);
  t += 720;
  bouncer.jump(t, 940, 330, BED).move("flip", t, 940, -1);
  t += 940;
  watcher.pose(t - 900, "cheer").pose(t - 100, "offer");
  const high = 2500;
  bouncer.jump(t, high, 1250, BED);
  watcher.say(t + 750, 800, { text: "?" }).say(t + high - 500, 450, { text: "!" });
  t += high;

  bouncer
    .pose(t, "offer")
    .move("flat", t, 1900)
    .say(t + 500, 900, { text: "…" });
  watcher.say(t + 450, 1300, { text: "HA HA" });
  celebrate(watcher, t + 450);
  t += 2000;
  bouncer.leap(t, 750, "offR", 230);
  watcher.walk(t, t + WALK_MS, "offL");
  const end = t + WALK_MS;
  return {
    duration: end,
    actors: [watcher.done(end), bouncer.done(end)],
    flights: [
      // Dropped in from above, and knocked away by the last jump off it.
      { t0: 200, t1: 900, from: { ...mat, y: 950 }, to: mat, apex: 950, kind: "trampoline", splat: false },
      rest("trampoline", 900, t, mat),
      { t0: t, t1: t + 1000, from: mat, to: { ...mat, at: "offR" }, apex: 130, kind: "trampoline", splat: false },
    ],
  };
});

/** A UFO comes for one of them, and the other sees it off with a snowball. */
export const ufo = either("ufo", (who) => {
  const sides = facingPair(who);
  const [taken, friend] = sides;
  const there = WALK_MS + 1500;
  const ship = { at: LEFT, dx: 0, y: 410 };
  taken.say(WALK_MS + 200, 1000, "note");
  friend.say(WALK_MS + 700, 700, { text: "?" });

  const lift = there + 300;
  const held = 170;
  const release = lift + 1900;
  const hit = release + 750;
  taken
    .pose(lift, "cheer")
    .jump(lift, 1200, held, held)
    .move("dangle", lift, hit - lift)
    .say(lift + 250, 1300, { text: "!!!" });
  friend
    .say(lift + 500, 700, { text: "!" })
    .jump(lift + 500, 320, 45)
    .pose(release - 400, "cheer")
    .pose(release, "offer");

  const land = hit + 360;
  taken.jump(hit, 360, held).move("flat", land, 1100);
  const cheer = land + 1150;
  for (const p of sides) celebrate(p, cheer);
  taken.say(cheer, 1100, "heart");

  return walkOff(sides, cheer + 1250, [
    rest("beam", there + 150, hit, { at: LEFT, dx: 0, y: 190 }),
    {
      t0: WALK_MS + 400,
      t1: there,
      from: { at: "offR", dx: 0, y: 500 },
      to: ship,
      apex: 500,
      kind: "ufo",
      splat: false,
    },
    rest("ufo", there, hit, ship),
    { t0: hit, t1: hit + 900, from: ship, to: { at: "offL", dx: -60, y: 640 }, apex: 640, kind: "ufo", splat: false },
    {
      t0: release,
      t1: hit,
      from: { at: RIGHT, dx: -55, y: 95 },
      to: { ...ship, dx: 60 },
      apex: 470,
      kind: "snow",
      splat: true,
    },
  ]);
});
