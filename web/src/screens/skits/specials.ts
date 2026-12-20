// The scenes that belong to one game: a little joke about how that game goes,
// told by the cast with no words. Each plays only on its own game's hub slide
// and join screen (director.ts). They are scripts like the ones in skits.ts,
// and follow the same rules: two who stand use SPOTS, which the hub's hero and
// floating pieces leave clear, and anyone more has to keep moving.

import { type Flight, PRINTS, Part, SPOTS, type Skit, type Spot, WALK_MS, pickDistinct } from "./skits";
import { type Script, celebrate, facingPair, toss, walkOff } from "./staging";

/** What a scene's writer gets: the cast to pick from, and the dice. */
interface Casting {
  /** `n` different cast members, in a random order. */
  pick: (n: number) => number[];
  /** Everyone but the one with this id, and that one. */
  star: (id: string) => { star: number; others: (n: number) => number[] };
  random: () => number;
}

/** Imposter: someone in a fake nose and glasses is stared at until the
 * disguise falls off, and is chased away. */
function imposter({ pick }: Casting): Script {
  const sides = facingPair(pick(2));
  const [friend, sus] = sides;
  sus.wear(0, "disguise");

  const stare = WALK_MS + 300;
  friend.say(stare, 900, { text: "?" });
  // Nothing to see here.
  sus
    .face(stare + 900, "right")
    .say(stare + 900, 900, "note")
    .face(stare + 1800, "left");
  friend.say(stare + 1900, 700, { text: "??" });

  const slip = stare + 2700;
  sus.wear(slip, null);
  const floor = { at: SPOTS[1], dx: 78, y: 8 };
  const flights: Flight[] = [
    {
      t0: slip,
      t1: slip + 450,
      from: { ...floor, dx: 10, y: 105 },
      to: floor,
      apex: 150,
      kind: "disguise",
      splat: false,
    },
    // It lies there while the two of them take it in.
    { t0: slip + 450, t1: slip + 2600, from: floor, to: floor, apex: 8, kind: "disguise", splat: false },
  ];
  const gasp = slip + 550;
  for (const p of sides) p.say(gasp, 700, { text: "!" }).jump(gasp, 320, 45);

  const run = gasp + 750;
  sus.pose(run, "cheer").walk(run, run + 1000, "offR");
  friend.walk(run + 100, run + 2600, "offR");
  const end = run + 2600;
  return { duration: end, actors: sides.map((s) => s.done(end)), flights };
}

/** Wavelength: two guess numbers until they both say the same one. */
function wavelength({ pick, random }: Casting): Script {
  const sides = facingPair(pick(2));
  const n = 3 + Math.floor(random() * 5);
  const rounds = [
    [n - 2, n + 3],
    [n + 1, n - 1],
    [n, n],
  ];
  let t = WALK_MS + 300;
  rounds.forEach((guesses, i) => {
    const last = i === rounds.length - 1;
    sides.forEach((p, k) => p.say(t, last ? 1500 : 950, { text: String(guesses[k]) }));
    t += last ? 350 : 1200;
  });
  sides.forEach((p) => celebrate(p, t));
  return walkOff(sides, t + 1250);
}

/** Fibblash: a comedian dies on stage twice, then lands one. */
function fibblash({ pick }: Casting): Script {
  const sides = facingPair(pick(2));
  const [comic, crowd] = sides;
  const flights: Flight[] = [];
  let t = WALK_MS + 300;
  for (let k = 0; k < 2; k++) {
    comic.say(t, 850, { text: "BLA BLA" });
    // Wind up with the tomato held high, then let go.
    crowd.pose(t + 250, "cheer").pose(t + 600, "offer");
    const tomato = toss(1, t + 600, 700, "tomato", true);
    flights.push(tomato);
    comic
      .hit(tomato.t1)
      .pose(tomato.t1, "cheer")
      .pose(tomato.t1 + 450, "offer");
    t = tomato.t1 + 750;
  }
  comic.say(t, 850, { text: "BLA BLA" });
  t += 1000;
  crowd.say(t, 1300, { text: "HA HA" });
  celebrate(crowd, t);
  celebrate(comic, t + 250);
  return walkOff(sides, t + 1500, flights);
}

/** Shirt Showdown: a fashion show. Three come down the runway in terrible
 * shirts, each stopping twice to pose. */
function shirts({ pick, random }: Casting): Script {
  const right = random() < 0.5;
  const [on, off]: Spot[] = right ? ["offL", "offR"] : ["offR", "offL"];
  const [first, second] = right ? SPOTS : [SPOTS[1], SPOTS[0]];
  const prints = pickDistinct(PRINTS.length, 3, random);
  /** Long enough that each has left a spot before the next reaches it. */
  const gap = 2400;
  const turn = 900;
  const between = 1900;
  const each = WALK_MS + turn + between + turn + WALK_MS;
  const end = each + gap * 2;
  const actors = pick(3).map((who, i) => {
    const t = i * gap;
    const a = t + WALK_MS;
    const b = a + turn + between;
    const model = new Part(who, on).wear(0, `shirt-${PRINTS[prints[i]]}`).walk(t, a, first);
    model
      .pose(a, "cheer")
      .jump(a + 100, 420, 50)
      .pose(a + turn, "offer");
    model.walk(a + turn, b, second);
    model
      .pose(b, "cheer")
      .jump(b + 100, 420, 50)
      .pose(b + turn, "offer");
    return model.walk(b + turn, b + turn + WALK_MS, off).done(end);
  });
  return { duration: end, actors, flights: [] };
}

/** Internet Meltdown: two run about screaming while a third strolls through,
 * having a lovely time online. */
function meltdown({ pick }: Casting): Script {
  const [a, b, calm] = pick(3);
  const run = 2600;
  const end = 7600;
  const actors = [
    new Part(a, "offL", "cheer")
      .walk(0, run, "offR")
      .say(700, 900, { text: "#!?" })
      .walk(3300, 3300 + run, "offL")
      .say(4000, 900, { text: "!!!" })
      .done(end),
    new Part(b, "offR", "cheer")
      .walk(500, 500 + run, "offL")
      .say(1200, 900, { text: "@!#" })
      .walk(3800, 3800 + run, "offR")
      .say(4500, 900, { text: "#@!" })
      .done(end),
    new Part(calm, "offL").walk(900, end, "offR").say(2100, 1100, "heart").say(5400, 1100, "heart").done(end),
  ];
  return { duration: end, actors, flights: [] };
}

/** Friendprint: two throw each other a heart, then leave together. */
function friendprint({ pick }: Casting): Script {
  const sides = facingPair(pick(2));
  const flights: Flight[] = [];
  let t = WALK_MS + 300;
  for (const from of [0, 1] as const) {
    sides[from].pose(t, "cheer").pose(t + 380, "offer");
    const heart = toss(from, t + 380, 900, "heart");
    flights.push(heart);
    const them = sides[1 - from];
    them.say(heart.t1, 900, "heart");
    celebrate(them, heart.t1);
    t = heart.t1 + 1150;
  }
  // The one on the right comes over, and the other falls in behind.
  const [left, right] = sides;
  right.walk(t, t + 2600, "offL");
  left.walk(t + 2250, t + 3100, "offL");
  const end = t + 3100;
  return { duration: end, actors: sides.map((s) => s.done(end)), flights };
}

/** Encore House: voted out, gone, and straight back in as somebody else. */
function encore({ pick }: Casting): Script {
  const sides = facingPair(pick(2));
  const [stays, goes] = sides;
  let t = WALK_MS + 400;
  goes.hit(t).say(t, 1100, "cross");
  t += 1200;
  goes.say(t, 800, { text: "…" });
  t += 800;
  goes.walk(t, t + 1200, "offR");
  stays.say(t + 500, 900, "note");
  t += 1800;
  goes
    .wear(t - 100, "disguise")
    .pose(t, "cheer")
    .walk(t, t + WALK_MS, SPOTS[1])
    .face(t + WALK_MS, "left");
  t += WALK_MS;
  celebrate(goes, t);
  stays.say(t + 200, 900, { text: "??" });
  return walkOff(sides, t + 1400);
}

/** WordWorks: one throws letters, and the other makes a word of them. */
function wordworks({ pick }: Casting): Script {
  const sides = facingPair(pick(2));
  const [thrower, builder] = sides;
  const word = "WOW";
  const flights: Flight[] = [];
  const beat = 1250;
  let t = WALK_MS + 300;
  [...word].forEach((letter, i) => {
    thrower.pose(t, "cheer").pose(t + 350, "offer");
    const tile = { ...toss(0, t + 350, 750, "tile"), letter };
    flights.push(tile);
    builder.jump(tile.t1 - 160, 320, 35);
    // What it has so far, until the next letter lands.
    const last = i === word.length - 1;
    builder.say(tile.t1, last ? 1600 : beat, { text: word.slice(0, i + 1) });
    t += beat;
  });
  t += 250;
  sides.forEach((p) => celebrate(p, t));
  return walkOff(sides, t + 1250, flights);
}

/** Last Call: the ghost chases everyone off, and they chase it back. */
function lastcall({ star }: Casting): Script {
  const { star: ghost, others } = star("ghost");
  const cross = 3400;
  const lag = 600;
  const back = 2100 + cross + 600;
  const end = back + 800 + lag * 2 + cross;
  const living = others(3).map((who, i) =>
    new Part(who, "offL", "cheer")
      .walk(i * lag, i * lag + cross, "offR")
      .say(i * lag + 900, 800, { text: "!" })
      .pose(back, "offer")
      .walk(back + 800 + i * lag, back + 800 + i * lag + cross, "offL")
      .done(end),
  );
  const haunter = new Part(ghost, "offL")
    .walk(2100, 2100 + cross, "offR")
    // It only wanted some company.
    .say(3100, 1100, "heart")
    .pose(back, "cheer")
    .walk(back, back + cross, "offL")
    .say(back + 900, 900, { text: "!!!" })
    .done(end);
  return { duration: end, actors: [...living, haunter], flights: [] };
}

const SCRIPTS: Record<string, (casting: Casting) => Script> = {
  imposter,
  wavelength,
  fibblash,
  shirts,
  meltdown,
  friendprint,
  encore,
  wordworks,
  lastcall,
};

/** The scene that belongs to `game`, or null for a game that has none yet. */
export function specialFor(game: string, key: number, cast: readonly string[], random: () => number): Skit | null {
  const write = SCRIPTS[game];
  if (!write) return null;
  const script = write({
    random,
    pick: (n) => pickDistinct(cast.length, n, random),
    star: (id) => {
      const star = Math.max(0, cast.indexOf(id));
      const rest = cast.map((_, i) => i).filter((i) => i !== star);
      return { star, others: (n) => pickDistinct(rest.length, n, random).map((i) => rest[i]) };
    },
  });
  return { key, kind: "special", game, nets: [], ...script };
}
