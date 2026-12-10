import { mkdirSync, writeFileSync } from "node:fs";
import { createHash } from "node:crypto";
import { fileURLToPath } from "node:url";
import { expect, test, type Locator } from "@playwright/test";
import { WEB_URL } from "../e2e/support/stack";
import type { Player } from "../e2e/support/table";
import { buildReplay, type Beat, type Shot } from "./replay";
import { closeAll, openTableWithScreen, settled } from "./windows";

// WordWorks, live on your screen against the real server: a main screen on
// the left hosting the room, five phones beside it, and a narrator along the
// bottom. `npm run sim:wordworks`. Writes sim/output/wordworks-replay.html.
//
// Nobody presses Skip. The match runs on the server's clocks, as it would at
// a party: the run watches the main screen, and whenever a new phase starts
// it photographs every window, narrates, and has the phones do their part.
//
// Each player is a character with their own warm-up answers and their own
// taste in words. When it is time to build an answer, a phone reads the tiles
// it was really dealt, looks each one up in the run's little dictionary (it
// wrote every warm-up, so it knows every word's part of speech), and fills a
// sentence pattern with the words it likes best. Votes go to the answer whose
// words the voter likes most. Every step checks what should now be true, so a
// run that finishes is also a test that passed.
//
// SIM_HEADLESS=1 runs without windows. SIM_HOLD is how long the windows stay
// up at the end, in seconds. SIM_READ is how long, in seconds, the phones wait
// after the narrator explains a step before they act.

test.setTimeout(30 * 60_000);

const HEADLESS = Boolean(process.env.SIM_HEADLESS);
const HOLD = Number(process.env.SIM_HOLD ?? 20);
const TYPING_MS = HEADLESS ? 0 : 35;
const READ_MS = HEADLESS ? 0 : Number(process.env.SIM_READ ?? 3) * 1000;
const OUTPUT = fileURLToPath(new URL("./output/", import.meta.url));

// ─── Words ────────────────────────────────────────────────────────────────────

/** A word's part of speech, as the sentence patterns use them: a noun, a
 * plural noun, an adjective, a verb after "I", a verb after "it", an adverb,
 * a preposition. */
type Pos = "n" | "ns" | "adj" | "v" | "vs" | "adv" | "prep";
type Theme = "mystery" | "food" | "cozy" | "office" | "animal" | "chaos" | "";

/** Every word the characters write, and every house word the server can add,
 * with what it is and what it is about. Words left out (one, the, while) are
 * never picked on purpose. */
const LEXICON: Record<string, [Pos, Theme]> = {
  // Ana
  suspicious: ["adj", "mystery"], footprints: ["ns", "mystery"], cold: ["adj", ""], coffee: ["n", "food"],
  missing: ["adj", "mystery"], lemon: ["n", "food"], total: ["adj", ""], mystery: ["n", "mystery"],
  magnifying: ["adj", "mystery"], glass: ["n", ""], finds: ["vs", "mystery"], secret: ["adj", "mystery"],
  crumbs: ["ns", "food"], everywhere: ["adv", ""], detectives: ["ns", "mystery"], never: ["adv", ""],
  sleep: ["v", "cozy"], investigate: ["v", "mystery"], noises: ["ns", ""], loudly: ["adv", "chaos"],
  shady: ["adj", "mystery"], neighbour: ["n", ""], hides: ["vs", "mystery"], stolen: ["adj", "mystery"],
  garden: ["n", ""], gnomes: ["ns", "chaos"], clues: ["ns", "mystery"], alibis: ["ns", "mystery"],
  fingerprints: ["ns", "mystery"], dramatic: ["adj", "chaos"], gasps: ["ns", "chaos"],
  interrogate: ["v", "mystery"], pigeons: ["ns", "animal"], about: ["prep", ""], socks: ["ns", "cozy"],
  // Ben
  pancakes: ["ns", "food"], butter: ["n", "food"], crispy: ["adj", "food"], bacon: ["n", "food"],
  spicy: ["adj", "food"], syrup: ["n", "food"], leftover: ["adj", "food"], lasagna: ["n", "food"],
  wobbly: ["adj", "chaos"], jelly: ["n", "food"], tragic: ["adj", "chaos"], pickles: ["ns", "food"],
  marinate: ["v", "food"], everything: ["n", ""], breakfast: ["n", "food"], cereal: ["n", "food"],
  garlic: ["n", "food"], bread: ["n", "food"], solves: ["vs", ""], problem: ["n", "office"],
  instantly: ["adv", ""], melted: ["adj", "food"], cheese: ["n", "food"], fondue: ["n", "food"],
  with: ["prep", ""], crunchy: ["adj", "food"], croutons: ["ns", "food"], soup: ["n", "food"],
  tastes: ["vs", "food"], heroic: ["adj", "chaos"], smells: ["vs", ""],
  // Cleo
  fluffy: ["adj", "cozy"], blankets: ["ns", "cozy"], warm: ["adj", "cozy"], endless: ["adj", ""],
  naps: ["ns", "cozy"], hibernate: ["v", "cozy"], quietly: ["adv", "cozy"], under: ["prep", ""],
  pillows: ["ns", "cozy"], rainy: ["adj", "cozy"], windows: ["ns", ""], sleepy: ["adj", "cozy"],
  cats: ["ns", "animal"], gentle: ["adj", "cozy"], candles: ["ns", "cozy"], snoozing: ["n", "cozy"],
  peacefully: ["adv", "cozy"], through: ["prep", ""], important: ["adj", "office"], alarms: ["ns", ""],
  soft: ["adj", "cozy"], pajamas: ["ns", "cozy"], herbal: ["adj", ""], tea: ["n", "food"],
  cozy: ["adj", "cozy"], silence: ["n", "cozy"], yawn: ["v", "cozy"], dramatically: ["adv", "chaos"],
  during: ["prep", ""], exciting: ["adj", ""], meetings: ["ns", "office"],
  // Dev
  quarterly: ["adj", "office"], spreadsheets: ["ns", "office"], urgent: ["adj", "office"],
  emails: ["ns", "office"], aggressive: ["adj", "chaos"], productivity: ["n", "office"],
  synergize: ["v", "office"], deliverables: ["ns", "office"], lunch: ["n", "food"],
  mandatory: ["adj", "office"], unnecessary: ["adj", "office"], laptop: ["n", "office"],
  crashes: ["vs", "chaos"], presentations: ["ns", "office"], leverage: ["v", "office"],
  disruptive: ["adj", "office"], bandwidth: ["n", "office"], circle: ["v", "office"],
  tomorrow: ["adv", ""], ambitious: ["adj", "office"], interns: ["ns", "office"],
  photocopy: ["v", "office"], confidential: ["adj", "mystery"], memos: ["ns", "office"],
  // Eli
  gerald: ["n", "animal"], llama: ["n", "animal"], judges: ["vs", ""], everyone: ["n", ""],
  silently: ["adv", "mystery"], angry: ["adj", "chaos"], geese: ["ns", "animal"], chase: ["v", "animal"],
  innocent: ["adj", ""], joggers: ["ns", ""], majestic: ["adj", "animal"], otters: ["ns", "animal"],
  juggle: ["v", "chaos"], shiny: ["adj", ""], pebbles: ["ns", ""], whisper: ["v", "mystery"],
  secrets: ["ns", "mystery"], curious: ["adj", ""], hamsters: ["ns", "animal"], grumpy: ["adj", "animal"],
  goats: ["ns", "animal"], eat: ["v", "food"], expensive: ["adj", ""], sweaters: ["ns", "cozy"],
  penguins: ["ns", "animal"], waddle: ["v", "animal"], bravely: ["adv", ""], toward: ["prep", ""],
  adventure: ["n", "chaos"],
  // The server's house words, which top up a short pool.
  banana: ["n", "food"], spreadsheet: ["n", "office"], wizard: ["n", "chaos"], sparkly: ["adj", "chaos"],
  tiny: ["adj", ""], enormous: ["adj", "chaos"], potato: ["n", "food"], deadline: ["n", "office"],
  synergy: ["n", "office"], nap: ["n", "cozy"], trampoline: ["n", "chaos"], volcano: ["n", "chaos"],
  gently: ["adv", "cozy"], suddenly: ["adv", "chaos"], legendary: ["adj", "chaos"], soggy: ["adj", "food"],
  boss: ["n", "office"], raccoon: ["n", "animal"], meeting: ["n", "office"], glitter: ["n", "chaos"],
  confidence: ["n", "office"], pickle: ["n", "food"], moonwalk: ["v", "chaos"], fax: ["v", "office"],
  secretly: ["adv", "mystery"], unstoppable: ["adj", "chaos"], chaos: ["n", "chaos"], noodle: ["n", "food"],
  crown: ["n", "chaos"], sock: ["n", "cozy"], delicious: ["adj", "food"], awkward: ["adj", ""],
  dolphin: ["n", "animal"], budget: ["n", "office"], hug: ["v", "cozy"], thunder: ["n", "chaos"],
  polite: ["adj", ""], vibes: ["ns", "cozy"], goblin: ["n", "chaos"], excellent: ["adj", ""],
  sandwich: ["n", "food"], always: ["adv", ""], dance: ["v", "chaos"], feelings: ["ns", "cozy"],
};

/** A sentence pattern. "@the" is that helper tile; anything else is a slot
 * for a word tile of that part of speech. Never more than four helpers, the
 * server's limit. */
type Pattern = string[];
const PATTERNS: Record<string, Pattern> = {
  verbThe: ["@I", "v", "@the", "adj", "n"],
  myIsVery: ["@my", "n", "@is", "@very", "adj", "@!"],
  adverb: ["@I", "adv", "v", "adj", "ns", "@."],
  pairs: ["adj", "ns", "@and", "adj", "ns"],
  theDoes: ["@the", "adj", "n", "vs", "@my", "n"],
  during: ["@I", "v", "ns", "prep", "adj", "ns", "@!"],
  notVery: ["@not", "adj", "@.", "@very", "adj", "@!"],
  question: ["n", "@?", "@I", "v", "ns", "@!"],
  myDoes: ["@my", "adj", "n", "vs", "adj", "ns"],
  isMy: ["ns", "@and", "ns", "@is", "@my", "n"],
};

interface Character {
  /** Two warm-up answers a round, written to fit any icebreaker. */
  warmups: [string, string, string, string, string, string];
  /** What they like to talk about, best first; also what they vote for. */
  loves: Theme[];
  /** Their favourite sentence shapes, in the order they reach for them. */
  patterns: string[];
}

const CHARACTERS: Record<string, Character> = {
  Ana: {
    warmups: [
      "Suspicious footprints, cold coffee, one missing lemon, total mystery",
      "My magnifying glass finds secret crumbs everywhere",
      "Detectives never sleep, they investigate suspicious noises loudly",
      "A shady neighbour hides stolen garden gnomes",
      "Clues, alibis, fingerprints and dramatic gasps",
      "I interrogate pigeons about missing socks",
    ],
    loves: ["mystery", "chaos"],
    patterns: ["theDoes", "verbThe", "during", "myIsVery", "pairs", "adverb", "question", "isMy", "notVery", "myDoes"],
  },
  Ben: {
    warmups: [
      "Pancakes, butter, crispy bacon and spicy maple syrup",
      "Leftover lasagna, wobbly jelly, three tragic pickles",
      "I marinate everything, even breakfast cereal",
      "Garlic bread solves every problem instantly",
      "Melted cheese fondue with crunchy croutons",
      "My soup tastes heroic but smells suspicious",
    ],
    loves: ["food", "cozy"],
    patterns: ["myIsVery", "question", "isMy", "verbThe", "pairs", "theDoes", "adverb", "during", "notVery", "myDoes"],
  },
  Cleo: {
    warmups: [
      "Fluffy blankets, warm socks, endless naps",
      "I hibernate quietly under seven pillows",
      "Rainy windows, sleepy cats, gentle candles",
      "Snoozing peacefully through important alarms",
      "Soft pajamas, herbal tea, cozy silence",
      "I yawn dramatically during exciting meetings",
    ],
    loves: ["cozy", "animal"],
    patterns: ["adverb", "notVery", "pairs", "myIsVery", "during", "verbThe", "theDoes", "question", "isMy", "myDoes"],
  },
  Dev: {
    warmups: [
      "Quarterly spreadsheets, urgent emails, aggressive productivity",
      "I synergize deliverables while optimizing lunch",
      "Mandatory meetings about unnecessary meetings",
      "My laptop crashes during important presentations",
      "Leverage disruptive bandwidth, circle back tomorrow",
      "Ambitious interns photocopy confidential memos",
    ],
    loves: ["office", "food"],
    patterns: ["during", "isMy", "myDoes", "question", "verbThe", "adverb", "theDoes", "pairs", "myIsVery", "notVery"],
  },
  Eli: {
    warmups: [
      "Gerald the llama judges everyone silently",
      "Angry geese chase innocent joggers",
      "Majestic otters juggle shiny pebbles",
      "I whisper secrets to curious hamsters",
      "Grumpy goats eat expensive sweaters",
      "Penguins waddle bravely toward adventure",
    ],
    loves: ["animal", "chaos"],
    patterns: ["pairs", "theDoes", "myDoes", "verbThe", "notVery", "during", "question", "myIsVery", "adverb", "isMy"],
  },
};

const NAMES = Object.keys(CHARACTERS);
const N = NAMES.length;

/** A random number in [0, 1) that is always the same for the same words, so a
 * rerun makes the same choices from the same pool. */
function chance(...parts: (string | number)[]): number {
  const h = createHash("sha1").update(parts.join("|")).digest();
  return h.readUInt32BE(0) / 2 ** 32;
}

/** How much a character likes a word's theme: 2 for their favourite, 1 for
 * their second, 0 otherwise. */
function liking(who: string, theme: Theme): number {
  const i = CHARACTERS[who].loves.indexOf(theme);
  return theme === "" || i < 0 ? 0 : 2 - i;
}

/** A tile on a phone's screen, and where to tap it. */
interface Slip {
  text: string;
  kind: string;
  /** Which row it is in: the pool or the helper words. */
  row: 0 | 1;
  index: number;
}

/** Fills a pattern from what the phone has, or returns null if it can't. Each
 * slot takes the tile the character likes best: their themes first, another
 * player's word over a house word, and a little chance to break ties. */
function fill(who: string, pattern: Pattern, pool: Slip[], helpers: Slip[], seed: string): Slip[] | null {
  const out: Slip[] = [];
  const usedText = new Set<string>();
  for (const [k, slot] of pattern.entries()) {
    if (slot.startsWith("@")) {
      const h = helpers.find((s) => s.text === slot.slice(1));
      if (!h) return null;
      out.push(h);
      continue;
    }
    let best: Slip | null = null;
    let bestScore = -1;
    for (const s of pool) {
      const entry = LEXICON[s.text.toLowerCase()];
      if (!entry || entry[0] !== slot || usedText.has(s.text.toLowerCase())) continue;
      const score = liking(who, entry[1]) + (s.kind === "word" ? 0.6 : 0) + chance(seed, k, s.text) * 1.4;
      if (score > bestScore) {
        best = s;
        bestScore = score;
      }
    }
    if (!best) return null;
    usedText.add(best.text.toLowerCase());
    out.push(best);
  }
  return out;
}

/** How much a voter likes an answer: the themes of its words, a nudge for
 * answers of a satisfying length, and a little chance. */
function appeal(voter: string, words: string[], seed: string): number {
  const themed = words.reduce((sum, w) => sum + liking(voter, LEXICON[w.toLowerCase()]?.[1] ?? ""), 0);
  const length = words.length >= 5 && words.length <= 8 ? 1 : 0;
  return themed + length + chance(voter, seed, words.join(" ")) * 2;
}

// ─── The run ──────────────────────────────────────────────────────────────────

/** "Ana, Ben and Cleo". */
const listNames = (names: string[]) =>
  names.length <= 1 ? (names[0] ?? "") : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;

const beats: Beat[] = [];
const images = new Map<string, string>();

/** A locator's visible text, on one line. */
const text = async (l: Locator) => (await l.innerText()).replace(/\s+/g, " ").trim();
const texts = async (l: Locator) => (await l.allInnerTexts()).map((s) => s.replace(/\s+/g, " ").trim());

test("a main screen and five phones play a whole match of WordWorks", async () => {
  mkdirSync(OUTPUT, { recursive: true });
  const stage = await openTableWithScreen(NAMES, WEB_URL);
  const { screen: tv, phones, narrator } = stage;
  const everyone = [tv, ...phones];
  const tvMain = tv.page.locator("main.ww-tv");
  const phoneMain = (p: Player) => p.page.locator("main.screen.ww");
  const button = (p: Player, name: string | RegExp) => p.page.getByRole("button", { name });
  const ana = phones[0];

  let act = "Setting up";

  /** One window's picture. Phones are photographed whole on the long
   * screens (results, the final board), so nothing is cut off. */
  async function shot(p: Player, whole: boolean): Promise<Shot> {
    await settled(p.page);
    const jpeg = await p.page.screenshot({ type: "jpeg", quality: 70, fullPage: p === tv || whole });
    const id = createHash("sha1").update(jpeg).digest("hex").slice(0, 16);
    images.set(id, jpeg.toString("base64"));
    return p === tv ? { name: p.name, tag: "hosts the room", image: id, wide: true } : { name: p.name, image: id };
  }

  /** Narrates a step and photographs every window. */
  async function capture(title: string, caption: string, whole = false) {
    await narrator?.say(title, caption);
    beats.push({ act, title, caption, shots: await Promise.all(everyone.map((p) => shot(p, whole))) });
  }

  /** A moment to read the narration before the phones act. Only used where
   * the phase waits on the phones, so the server's clock can't run past it. */
  const pause = () => (READ_MS ? tv.page.waitForTimeout(READ_MS) : Promise.resolve());

  /** Every phone has caught up with the main screen's phase. */
  async function inStep(clock: string) {
    for (const p of phones) await expect(phoneMain(p)).toHaveAttribute("data-clock", clock);
  }

  /** The phone shows what it sent was taken, or the phase has moved on. */
  async function taken(p: Player, shown: Locator, clock: string) {
    await expect(shown.or(p.page.locator(`main.screen.ww:not([data-clock="${clock}"])`)).first()).toBeVisible();
  }

  /** The tiles a phone can tap right now. */
  async function slips(p: Player): Promise<{ pool: Slip[]; helpers: Slip[] }> {
    const rows = p.page.locator(".ww-pool .ww-tile-wrap");
    const read = async (row: 0 | 1): Promise<Slip[]> => {
      if ((await rows.count()) <= row) return [];
      const all = await rows.nth(row).locator(".ww-tile-button").evaluateAll((els) =>
        els.map((e) => ({
          text: e.textContent ?? "",
          kind: e.getAttribute("data-kind") ?? "",
          off: (e as HTMLButtonElement).disabled,
        })),
      );
      return all.flatMap((s, index) => (s.off ? [] : [{ text: s.text, kind: s.kind, row, index }]));
    };
    return { pool: await read(0), helpers: await read(1) };
  }

  /** The sentence an answer reads as, from its hidden screen-reader line. */
  const sentence = async (l: Locator) => ((await l.locator(".visually-hidden").first().textContent()) ?? "").trim();

  try {
    // ─── The lobby ───────────────────────────────────────────────────────────
    act = "The lobby";
    await tv.page.goto("/wordworks/screen");
    const code = (await tv.page.locator(".big-code").innerText()).trim();
    await capture(
      "The main screen opens a room",
      `A TV or laptop opens WordWorks with "Host on a big screen". It creates room ${code} and hosts it, but never plays. The match settings live here: clocks, questions per round, and "More settings" for the scoring.`,
    );
    for (const p of phones) {
      await p.page.goto("/wordworks");
      await p.page.getByLabel("Your name (optional)").pressSequentially(p.name, { delay: TYPING_MS });
      await p.page.getByLabel("Room code").pressSequentially(code, { delay: TYPING_MS });
      await button(p, "Join").click();
      await expect(p.page.locator(".room-code-value")).toHaveText(code);
    }
    await expect(tv.page.locator(".big-roster .roster-row")).toHaveCount(N);
    await capture(
      "Five candidates arrive for their interviews",
      `${listNames(NAMES)} type the code on their own phones. Three to ten can play. Only the main screen has the start button.`,
    );
    await button(tv, "Start WordWorks").click();
    await expect(tvMain).toBeVisible();

    // ─── The match, phase by phase, as the server runs it ────────────────────
    let clock = "";
    let round = 0;
    let prompt = 0;
    let results = 0;
    let ledgerShown = false;

    for (let guard = 0; guard < 200; guard++) {
      await expect(tvMain).not.toHaveAttribute("data-clock", clock, { timeout: 120_000 });
      clock = (await tvMain.getAttribute("data-clock")) ?? "";
      const phase = (await tvMain.getAttribute("data-stage")) ?? "";
      if (phase === "final") {
        act = "The verdict";
        break;
      }

      switch (phase) {
        case "intro": {
          round++;
          prompt = 0;
          const name = await text(tv.page.locator(".ww-tv-title"));
          act = `Round ${round}: ${name}`;
          const sub = await text(tv.page.locator(".ww-tv-intro .ww-tv-sub"));
          await capture(
            `Round ${round} of 3: ${name}`,
            `${sub} ${round === 1 ? "Every round has the same shape: a warm-up, then two interview questions, each answered, voted on and scored." : "A fresh warm-up, so fresh words."}`,
          );
          break;
        }

        case "warmup": {
          await inStep(clock);
          const asked = await texts(ana.page.locator(".ww-icebreaker-prompt"));
          expect(asked).toHaveLength(2);
          await capture(
            "Warm-up: two quick icebreakers each",
            `Nothing about jobs yet, and nothing here is judged. Each phone gets two of its own: Ana's are "${asked[0]}" and "${asked[1]}". Five words or more each. Every word typed here becomes a tile someone else will build with.`,
          );
          await pause();
          for (const p of phones) {
            const said = CHARACTERS[p.name].warmups.slice((round - 1) * 2, round * 2);
            for (const line of said) {
              const open = p.page.locator(".ww-icebreaker:not([data-sent])").first();
              await open.locator("textarea").pressSequentially(line, { delay: TYPING_MS });
              await open.getByRole("button", { name: "Send" }).click();
            }
            await taken(p, p.page.getByRole("heading", { name: "Both in. Thank you." }), clock);
            if (p === ana) {
              await capture(
                "Ana is done; the others are still typing",
                `Ana wrote: "${said[0]}" and "${said[1]}". The main screen lights each badge as a player finishes, and shows nothing of what they wrote.`,
              );
            }
          }
          break;
        }

        case "pool": {
          const words = await tv.page.locator(".ww-tv-cloud .ww-tile").count();
          await capture(
            "Everything gets cut into word tiles",
            `The server cuts every warm-up answer into words: ${words} tiles this round, each remembering who wrote it. Punctuation at the edges goes, and so does a sentence's opening capital. Each player is then dealt a pool of 24, mostly other people's words, topped up with a few house words if there aren't enough.`,
          );
          break;
        }

        case "answer": {
          prompt++;
          await inStep(clock);
          const question = await text(tv.page.locator(".ww-tv-prompt"));
          await narrator?.say(`Question ${prompt}: ${question}`, "Everyone answers the same question, using only the tiles on their own phone.");
          await pause();
          const built: string[] = [];
          for (const p of phones) {
            await expect(p.page.locator(".ww-pool")).toBeVisible();
            const { pool, helpers } = await slips(p);
            const c = CHARACTERS[p.name];
            // Each question starts further along their list of favourite shapes.
            const start = ((round - 1) * 2 + prompt - 1) % c.patterns.length;
            let plan: Slip[] | null = null;
            for (let k = 0; k < c.patterns.length && !plan; k++) {
              plan = fill(p.name, PATTERNS[c.patterns[(start + k) % c.patterns.length]], pool, helpers, `${p.name}:${round}:${prompt}`);
            }
            const rows = p.page.locator(".ww-pool .ww-tile-wrap");
            if (plan) {
              for (const s of plan) await rows.nth(s.row).locator(".ww-tile-button").nth(s.index).click();
            } else {
              // Nothing fits: take the Starter's suggestion, as a stuck player would.
              await button(p, "Starter").click();
            }
            await expect(p.page.locator(".ww-preview")).not.toBeEmpty();
            const said = await text(p.page.locator(".ww-preview"));
            built.push(`${p.name}: "${said}"`);
            if (p === ana) {
              await capture(
                `Question ${prompt}: ${question}`,
                `Ana's phone: her answer on top, her pool below, helper words (the, and, ?) under that, drawn as outlines because they belong to nobody, at most 4 per answer. Tap a tile to add it; tap a placed tile to pick it up, then move or remove it. Her pool has ${pool.length} tiles: none of her own warm-up, almost all from the others. She builds: "${said}".`,
              );
            }
            await button(p, "Submit answer").click();
            await taken(p, p.page.getByRole("heading", { name: "Answer in" }), clock);
          }
          await narrator?.say("Everyone's in", built.join(" · "));
          break;
        }

        case "vote": {
          await inStep(clock);
          const shown = await Promise.all(
            (await tv.page.locator(".ww-tv-grid .ww-tv-card").all()).map(async (card) => `${await text(card.locator(".ww-letter"))}. ${await sentence(card)}`),
          );
          expect(shown).toHaveLength(N);
          const board = await text(tv.page.locator(".ww-tv-grid"));
          for (const name of NAMES) expect(board).not.toContain(name);
          await capture(
            "Vote for the best answer",
            `The answers go up lettered, with no names. Each phone votes for one, never its own, which has no vote button. ${shown.join(" · ")}`,
          );
          await pause();
          for (const p of phones) {
            const rows = await p.page.locator(".ww-ballot-row[data-own='false']").all();
            let best = rows[0];
            let bestScore = -1;
            for (const row of rows) {
              const words = (await row.locator(".ww-tile").allTextContents()).filter((w) => !/^[.!?]$/.test(w));
              const score = appeal(p.name, words, `${round}:${prompt}`);
              if (score > bestScore) {
                best = row;
                bestScore = score;
              }
            }
            await best.getByRole("button", { name: /^Vote for/ }).click();
            await taken(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
          }
          break;
        }

        case "results": {
          results++;
          const reveals = await tv.page.locator(".ww-tv-reveals .ww-reveal").all();
          expect(reveals).toHaveLength(N);
          const lines: string[] = [];
          for (const r of reveals) {
            const who = await text(r.locator(".ww-reveal-name"));
            const votes = await text(r.locator(".ww-reveal-votes"));
            const pts = await text(r.locator(".ww-reveal-author .ww-points"));
            const won = (await r.getAttribute("data-winner")) === "true";
            const from = await texts(r.locator(".ww-contribs dd"));
            lines.push(`${won ? "WINNER " : ""}${who}, "${await sentence(r)}": ${votes}, ${pts}${from.length ? `; words by ${from.join(", ")}` : ""}`);
          }
          await capture(
            "The results, building up to the winner",
            `Names come off, fewest votes first. Every vote pays its author 1 point and pays 1 point to every other player whose words are in the answer; the top answer earns 3 more, and using three or more players' words earns a team bonus if it got a vote. Tiles keep their writer's colour. ${lines.join(" · ")}`,
          );
          if (!ledgerShown) {
            ledgerShown = true;
            const ledger = ana.page.locator("details.ww-ledger");
            await ledger.locator("summary").click();
            await ledger.scrollIntoViewIfNeeded();
            const first = await texts(ledger.locator("li"));
            expect(first.length).toBeGreaterThan(0);
            await capture(
              "Every point has a receipt",
              `Each phone can open the score ledger: one line per point paid, and why. Every score on screen is a sum of these lines, which is also how "Restart round" can take back exactly one round's points. First lines here: ${first.slice(0, 4).join(" · ")}`,
              true,
            );
          }
          break;
        }

        case "standings": {
          const rows = await tv.page.locator(".ww-tv .ww-standing").all();
          expect(rows).toHaveLength(N);
          const table: string[] = [];
          for (const r of rows) {
            const delta = (await r.locator(".ww-delta").count()) ? ` (${await text(r.locator(".ww-delta"))})` : "";
            table.push(`${await text(r.locator(".ww-rank"))}. ${await text(r.locator(".ww-standing-name"))} ${await text(r.locator(".ww-score"))}${delta}`);
          }
          // Every phone's own bar agrees with the board.
          for (const p of phones) await expect(p.page.locator(".ww-bar")).toContainText("rank");
          await capture(`Standings after round ${round}`, `Ties share a rank. The number in brackets is this round's gain. ${table.join(" · ")}`);
          break;
        }
      }
    }

    // ─── The verdict ─────────────────────────────────────────────────────────
    expect(round).toBe(3);
    expect(results).toBe(6);
    const headline = await text(tv.page.locator(".ww-final-title"));
    expect(headline).toMatch(/gets the job!|tie/);
    const rows = await tv.page.locator(".ww-final .ww-standing").all();
    expect(rows).toHaveLength(N);
    const table: string[] = [];
    for (const r of rows) {
      table.push(`${await text(r.locator(".ww-rank"))}. ${await text(r.locator(".ww-standing-name"))}: ${await text(r.locator(".ww-score"))}`);
    }
    for (const p of phones) await expect(phoneMain(p)).toHaveAttribute("data-stage", "final");
    await capture(
      headline,
      `Final standings, each score broken into votes, wins, words and team bonuses: ${table.join(" · ")}. Below them, the best answers of the match.`,
      true,
    );

    await button(tv, "Back to the lobby").click();
    await expect(tv.page.locator(".big-code")).toHaveText(code);
    for (const p of phones) await expect(p.page.locator(".room-code-value")).toHaveText(code);
    await capture("Back to the lobby", "Same room, same code, same players: ready for another round of interviews.");

    if (!HEADLESS) {
      await narrator?.say("That's the whole match", `Every step was checked as it happened. These windows close in ${HOLD} seconds.`);
      await tv.page.waitForTimeout(HOLD * 1000);
    }
  } finally {
    await closeAll();
  }

  const html = buildReplay(beats, images, new Date(), {
    title: "WordWorks Replay",
    source: "A main screen and five phones against the real server",
  });
  writeFileSync(`${OUTPUT}wordworks-replay.html`, html);
  console.log(`\nReplay: ${OUTPUT}wordworks-replay.html (${beats.length} steps)\n`);
});
