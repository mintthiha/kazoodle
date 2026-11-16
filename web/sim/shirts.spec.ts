import { mkdirSync, writeFileSync } from "node:fs";
import { createHash } from "node:crypto";
import { fileURLToPath } from "node:url";
import { expect, test, type Locator, type Page } from "@playwright/test";
import { WEB_URL } from "../e2e/support/stack";
import type { Player } from "../e2e/support/table";
import { buildReplay, type Beat, type Shot } from "./replay";
import { closeAll, openTableWithScreen, settled } from "./windows";

// Shirt Showdown, live on your screen against the real server: a main screen on
// the left hosting the room, phones beside it, and a narrator along the bottom
// saying what is going on. `npm run sim:shirts`. Writes
// sim/output/shirts-replay.html.
//
// Like the Fibblash simulation, the server sets the pace: creation phases end
// as soon as every phone is done, and the showdown runs on its own clocks. The
// run watches the main screen, and whenever a new phase starts it photographs
// every window, narrates, and has the phones do their part. The phones draw
// real pictures stroke by stroke with the pointer, so what ends up on the
// shirts is what a person would have drawn. Every step checks what should now
// be true, so a run that finishes is also a test that passed.
//
// SIM_HEADLESS=1 runs without windows. SIM_HOLD is how long the windows stay up
// at the end, in seconds. SIM_PLAYERS is how many phones play, 3 to 6
// (default 4). SIM_ROUNDS=1 plays the short game.

const HEADLESS = Boolean(process.env.SIM_HEADLESS);
const HOLD = Number(process.env.SIM_HOLD ?? 20);
const TYPING_MS = HEADLESS ? 0 : 45;
const ROUNDS = process.env.SIM_ROUNDS === "1" ? 1 : 2;
const OUTPUT = fileURLToPath(new URL("./output/", import.meta.url));

const CAST = ["Ana", "Ben", "Cleo", "Dev", "Eli", "Fay"];
const NAMES = CAST.slice(0, Math.min(CAST.length, Math.max(3, Number(process.env.SIM_PLAYERS ?? 4))));
const COUNT = ["", "one", "two", "three", "four", "five", "six"][NAMES.length];

const listNames = (names: string[]) => `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;

// ── Pictures ─────────────────────────────────────────────────────────────────
//
// Each picture is a list of strokes on the pad, in fractions of its size. A
// stroke names a palette colour and a brush (1 fine .. 4 huge) the way a player
// picks them, by tapping the swatch and the size.

type Pt = [number, number];
interface PadStroke {
  colour: string;
  size: 1 | 2 | 3 | 4;
  points: Pt[];
}
interface Picture {
  name: string;
  strokes: PadStroke[];
}

const ring = (cx: number, cy: number, r: number, from = 0, to = 360, n = 14): Pt[] => {
  const out: Pt[] = [];
  for (let i = 0; i <= n; i++) {
    const a = ((from + ((to - from) * i) / n) * Math.PI) / 180;
    out.push([cx + r * Math.cos(a), cy + r * Math.sin(a)]);
  }
  return out;
};
const oval = (cx: number, cy: number, rx: number, ry: number, n = 14): Pt[] =>
  ring(0, 0, 1, 0, 360, n).map(([x, y]) => [cx + rx * x, cy + ry * y]);
const dot = (x: number, y: number): Pt[] => [[x, y]];

const PICTURES: Picture[] = [
  {
    name: "a sun",
    strokes: [
      { colour: "Yellow", size: 4, points: ring(0.5, 0.5, 0.16) },
      { colour: "Yellow", size: 4, points: ring(0.5, 0.5, 0.08) },
      ...[0, 45, 90, 135, 180, 225, 270, 315].map((deg) => {
        const a = (deg * Math.PI) / 180;
        return {
          colour: "Orange",
          size: 3 as const,
          points: [
            [0.5 + 0.24 * Math.cos(a), 0.5 + 0.24 * Math.sin(a)],
            [0.5 + 0.36 * Math.cos(a), 0.5 + 0.36 * Math.sin(a)],
          ] as Pt[],
        };
      }),
    ],
  },
  {
    name: "a smiley",
    strokes: [
      { colour: "Black", size: 3, points: ring(0.5, 0.5, 0.32) },
      { colour: "Black", size: 4, points: dot(0.39, 0.42) },
      { colour: "Black", size: 4, points: dot(0.61, 0.42) },
      { colour: "Red", size: 3, points: ring(0.5, 0.5, 0.18, 20, 160, 10) },
    ],
  },
  {
    name: "a house",
    strokes: [
      { colour: "Brown", size: 3, points: [[0.28, 0.46], [0.28, 0.82], [0.72, 0.82], [0.72, 0.46]] },
      { colour: "Red", size: 3, points: [[0.22, 0.48], [0.5, 0.2], [0.78, 0.48], [0.22, 0.48]] },
      { colour: "Blue", size: 2, points: [[0.45, 0.82], [0.45, 0.64], [0.56, 0.64], [0.56, 0.82]] },
      { colour: "Yellow", size: 3, points: ring(0.36, 0.58, 0.035, 0, 360, 8) },
    ],
  },
  {
    name: "a fish",
    strokes: [
      { colour: "Orange", size: 3, points: oval(0.44, 0.5, 0.24, 0.14) },
      { colour: "Orange", size: 3, points: [[0.67, 0.5], [0.84, 0.36], [0.84, 0.64], [0.67, 0.5]] },
      { colour: "Black", size: 3, points: dot(0.31, 0.46) },
      { colour: "Blue", size: 2, points: [[0.2, 0.2], [0.24, 0.16]] },
      { colour: "Blue", size: 2, points: ring(0.24, 0.12, 0.03, 0, 360, 8) },
    ],
  },
  {
    name: "a tree",
    strokes: [
      { colour: "Brown", size: 4, points: [[0.5, 0.88], [0.5, 0.52]] },
      { colour: "Green", size: 4, points: ring(0.5, 0.38, 0.2) },
      { colour: "Green", size: 4, points: ring(0.5, 0.38, 0.12) },
      { colour: "Green", size: 4, points: ring(0.5, 0.38, 0.04, 0, 360, 6) },
      { colour: "Red", size: 4, points: dot(0.42, 0.33) },
      { colour: "Red", size: 4, points: dot(0.6, 0.44) },
    ],
  },
  {
    name: "a cat",
    strokes: [
      { colour: "Black", size: 3, points: ring(0.5, 0.56, 0.25) },
      { colour: "Black", size: 3, points: [[0.31, 0.42], [0.33, 0.2], [0.46, 0.32]] },
      { colour: "Black", size: 3, points: [[0.54, 0.32], [0.67, 0.2], [0.69, 0.42]] },
      { colour: "Green", size: 4, points: dot(0.41, 0.52) },
      { colour: "Green", size: 4, points: dot(0.59, 0.52) },
      { colour: "Pink", size: 3, points: dot(0.5, 0.62) },
      { colour: "Black", size: 1, points: [[0.2, 0.6], [0.4, 0.64]] },
      { colour: "Black", size: 1, points: [[0.8, 0.6], [0.6, 0.64]] },
    ],
  },
  {
    name: "a flower",
    strokes: [
      { colour: "Green", size: 3, points: [[0.5, 0.92], [0.5, 0.5]] },
      { colour: "Green", size: 3, points: [[0.5, 0.75], [0.62, 0.66]] },
      ...[0, 60, 120, 180, 240, 300].map((deg) => {
        const a = (deg * Math.PI) / 180;
        return { colour: "Pink", size: 3 as const, points: ring(0.5 + 0.12 * Math.cos(a), 0.36 + 0.12 * Math.sin(a), 0.07, 0, 360, 8) };
      }),
      { colour: "Yellow", size: 4, points: ring(0.5, 0.36, 0.03, 0, 360, 6) },
    ],
  },
  {
    name: "a rocket",
    strokes: [
      { colour: "Purple", size: 3, points: [[0.43, 0.74], [0.43, 0.36], [0.5, 0.16], [0.57, 0.36], [0.57, 0.74], [0.43, 0.74]] },
      { colour: "Purple", size: 3, points: [[0.43, 0.6], [0.33, 0.76], [0.43, 0.72]] },
      { colour: "Purple", size: 3, points: [[0.57, 0.6], [0.67, 0.76], [0.57, 0.72]] },
      { colour: "Blue", size: 3, points: ring(0.5, 0.44, 0.04, 0, 360, 8) },
      { colour: "Orange", size: 4, points: [[0.46, 0.78], [0.5, 0.92], [0.54, 0.78]] },
      { colour: "Red", size: 2, points: [[0.48, 0.79], [0.5, 0.86], [0.52, 0.79]] },
    ],
  },
  {
    name: "a pizza slice",
    strokes: [
      { colour: "Orange", size: 3, points: [[0.28, 0.26], [0.72, 0.26], [0.5, 0.82], [0.28, 0.26]] },
      { colour: "Brown", size: 4, points: [[0.26, 0.24], [0.74, 0.24]] },
      { colour: "Red", size: 4, points: dot(0.44, 0.36) },
      { colour: "Red", size: 4, points: dot(0.57, 0.42) },
      { colour: "Red", size: 4, points: dot(0.49, 0.56) },
    ],
  },
  {
    name: "a ghost",
    strokes: [
      {
        colour: "Purple",
        size: 3,
        points: [
          ...ring(0.5, 0.42, 0.2, 180, 360, 10),
          [0.7, 0.78],
          [0.63, 0.7],
          [0.57, 0.78],
          [0.5, 0.7],
          [0.43, 0.78],
          [0.37, 0.7],
          [0.3, 0.78],
          [0.3, 0.42],
        ],
      },
      { colour: "Black", size: 4, points: dot(0.43, 0.42) },
      { colour: "Black", size: 4, points: dot(0.57, 0.42) },
      { colour: "Black", size: 2, points: ring(0.5, 0.56, 0.04, 0, 360, 8) },
    ],
  },
];

/** Which pictures each player draws, in order across the match. */
const pictureFor = (player: number, nth: number): Picture => PICTURES[(player * 3 + nth) % PICTURES.length];

/** What each player writes. Round 1 takes four, round 2 two more. */
const SLOGANS: Record<string, string[]> = {
  Ana: ["I paused my game to be here", "Powered by snacks", "Certified couch expert", "Not a morning person", "Probably napping", "Ask me about my cat"],
  Ben: ["Sponsored by naps", "Will work for tacos", "Hydrated and confused", "Plot twist: I'm fine", "Running on vibes", "Professional overthinker"],
  Cleo: ["World's okayest human", "Born to nap, forced to work", "Introverted but willing", "My other shirt is clean", "Low battery", "Main character energy"],
  Dev: ["Error 404: motivation", "I came, I saw, I left", "Too cool for school", "Five more minutes", "Emotionally attached to pizza", "Built different"],
  Eli: ["Here for the snacks", "Kindly go away", "Chaos coordinator", "Professional snack taster", "Allergic to Mondays", "Do not disturb"],
  Fay: ["Living my best life", "Brb, saving the world", "Running late is my cardio", "Coffee first", "100% that cat", "Fueled by spite"],
};

const LAYOUTS = ["Classic", "Headline", "Overlay", "Pocket"];
const SHIRT_COLOURS = ["Navy", "Gold", "Sky blue", "Red", "Black", "Pink"];

const beats: Beat[] = [];
const images = new Map<string, string>();

test(`a main screen and ${COUNT} phones play a whole game of Shirt Showdown`, async () => {
  test.setTimeout(30 * 60_000);
  mkdirSync(OUTPUT, { recursive: true });
  const stage = await openTableWithScreen(NAMES, WEB_URL);
  const { screen: tv, phones, narrator } = stage;
  const everyone = [tv, ...phones];
  const tvMain = tv.page.locator("main.ss-tv");
  const button = (p: Player, name: string | RegExp) => p.page.getByRole("button", { name });
  const drawn = new Map(NAMES.map((n) => [n, 0]));

  let act = "Setting up";
  let battles = 0;

  async function shot(p: Player): Promise<Shot> {
    await settled(p.page);
    const jpeg = await p.page.screenshot({ type: "jpeg", quality: 72, fullPage: p === tv });
    const id = createHash("sha1").update(jpeg).digest("hex").slice(0, 16);
    images.set(id, jpeg.toString("base64"));
    return p === tv ? { name: p.name, tag: "hosts the room", image: id, wide: true } : { name: p.name, image: id };
  }

  async function capture(title: string, caption: string) {
    await narrator?.say(title, caption);
    beats.push({ act, title, caption, shots: await Promise.all(everyone.map(shot)) });
  }

  try {
    // ─── The lobby ─────────────────────────────────────────────────────────
    act = "The lobby";
    await tv.page.goto("/shirts/screen");
    const code = (await tv.page.locator(".big-code").innerText()).trim();
    await capture(
      "The main screen opens a room",
      `A TV or laptop opens Shirt Showdown with "Host on a big screen". It creates room ${code} and hosts it, but never plays: it's the show everyone watches.`,
    );

    for (const p of phones) {
      await p.page.goto("/shirts");
      await p.page.getByLabel("Your name (optional)").pressSequentially(p.name, { delay: TYPING_MS });
      await p.page.getByLabel("Room code").pressSequentially(code, { delay: TYPING_MS });
      await button(p, "Join").click();
      await expect(p.page.locator(".room-code-value")).toHaveText(code);
    }
    await expect(tv.page.locator(".big-roster .roster-row")).toHaveCount(NAMES.length);

    const length = ROUNDS === 1 ? "Quick (1 round)" : "Full (2 rounds + final)";
    await tv.page.locator(".choice", { hasText: "Match length" }).locator(".choice-option", { hasText: length }).click();
    await expect(phones[0].page.locator(".setup-readout")).toContainText(length);
    await capture(
      `${COUNT[0].toUpperCase()}${COUNT.slice(1)} phones join`,
      `${listNames(NAMES)} type the code on their phones. The host picks "${length}"; everyone else sees the pick but can't change it.`,
    );
    await button(tv, "Start Shirt Showdown").click();
    await expect(tvMain).toBeVisible();

    // ─── The match, phase by phase, as the server runs it ──────────────────
    let clock = "";

    let sawTie = false;

    for (let guard = 0; guard < 300; guard++) {
      await expect(tvMain).not.toHaveAttribute("data-clock", clock, { timeout: 4 * 60_000 });
      clock = (await tvMain.getAttribute("data-clock")) ?? "";
      const phase = (await tvMain.getAttribute("data-stage")) ?? "";
      for (const p of phones) await expect(p.page.locator("main.ss")).toHaveAttribute("data-clock", clock);

      if (phase === "final") {
        act = "The end";
        break;
      }

      if (phase === "intro") {
        const heading = (await tv.page.locator(".ss-tv-intro h1").innerText()).trim();
        const final = heading === "The final";
        act = final ? "The final" : heading;
        await capture(
          heading,
          final
            ? "Only the round winners come back. They meet head to head, and the winner is the champion."
            : heading === "Round 1"
              ? "Three steps before any voting: everyone draws, everyone writes slogans, then everyone builds a shirt out of what they're dealt."
              : "Round 2 asks for less: one more drawing and two more slogans each. Round 1's leftovers go back in the pool.",
        );
      } else if (phase === "draw") {
        await drawPhase();
      } else if (phase === "slogans") {
        await sloganPhase();
      } else if (phase === "design") {
        await designPhase();
      } else if (phase === "gallery") {
        const n = await tv.page.locator(".ss-tv-shirts .ss-shirt").count();
        await capture(
          act === "The final" ? "The finalists" : "Tonight's lineup",
          `${n} shirts, in a random order, still with no names. The first one starts on stage; each battle, the next one challenges it, and the winner stays on.`,
        );
      } else if (phase === "battle") {
        battles++;
        const rematch = (await tv.page.getByRole("heading", { name: "Tied! Rematch" }).count()) > 0;
        const tag = (await text(tv.page.locator(".ss-tv-contender").first().locator(".ss-tv-badge"))).toLowerCase();
        await capture(
          rematch ? "A rematch" : `${(await tv.page.locator(".ss-tv-arena-head .ss-tv-kicker").textContent()) ?? ""}`,
          rematch
            ? "The last vote tied, so the same two shirts go again. Another tie and the shirt on stage keeps its place."
            : `The shirt on stage (${tag}) against the next challenger. Everyone votes on their own phone, their own shirt included; nobody knows whose is whose.`,
        );
        await Promise.all(phones.map((p, i) => vote(p, i)));
      } else if (phase === "battleResult") {
        const headline = await text(tv.page.locator(".ss-tv-stage h1"));
        if (headline.startsWith("It’s a tie")) sawTie = true;
        const credits = await tv.page.locator('.ss-tv-contender[data-result="lost"] .ss-credits').allInnerTexts();
        await capture(
          headline,
          credits.length
            ? `The votes, and the knocked-out shirt's makers, now that it's out: ${credits[0].replace(/\s+/g, " ")}.`
            : "Nobody is out yet, so no names are shown.",
        );
      } else if (phase === "roundWinner") {
        const title = await text(tv.page.locator(".ss-tv-crown h1"));
        const slogan = (await tv.page.locator(".ss-tv-crown .ss-slogan").textContent()) ?? "";
        const credits = (await tv.page.locator(".ss-tv-crown .ss-credits").innerText()).replace(/\s+/g, " ");
        await capture(title, `"${slogan}" is the last shirt standing. Now its makers can be named: ${credits}.`);
      }
    }

    // ─── The end ───────────────────────────────────────────────────────────
    expect(battles).toBeGreaterThan(0);
    const champion = (await tv.page.locator(".ss-tv-finale-champ .ss-slogan").textContent()) ?? "";
    for (const p of phones) await expect(p.page.locator(".ss-champion .ss-slogan")).toHaveText(champion);
    const shirts = await tv.page.locator(".ss-tv-finale .ss-shirt").count();
    expect(shirts).toBe(NAMES.length * ROUNDS);
    await capture(
      `Champion: "${champion}"`,
      `Every shirt from the match, with who designed it, who drew the picture and who wrote the words. ${sawTie ? "There was even a tie along the way. " : ""}Only the host can close the results.`,
    );

    await button(tv, "Back to the lobby").click();
    await expect(tv.page.locator(".big-code")).toHaveText(code);
    for (const p of phones) await expect(p.page.locator(".room-code-value")).toHaveText(code);
    await capture("Back to the lobby", "Same room, same code, same players: ready for another game.");

    if (!HEADLESS) {
      await narrator?.say("That's the whole game", `Every step was checked as it happened. These windows close in ${HOLD} seconds.`);
      await tv.page.waitForTimeout(HOLD * 1000);
    }
  } finally {
    await closeAll();
  }

  const html = buildReplay(beats, images, new Date(), {
    title: "Shirt Showdown Replay",
    source: `A main screen and ${COUNT} phones against the real server`,
  });
  writeFileSync(`${OUTPUT}shirts-replay.html`, html);
  console.log(`\nReplay: ${OUTPUT}shirts-replay.html (${beats.length} steps)\n`);

  // ── The phones' parts ────────────────────────────────────────────────────

  async function drawPhase() {
    const ofN = await text(phones[0].page.getByText(/^Drawing \d of \d$/));
    const count = Number(ofN.split(" of ")[1]);
    await capture(
      count > 1 ? `Draw ${count} pictures` : "Draw one more picture",
      `Each phone gets a pad: ten colours, four brush sizes, an eraser, undo, redo and clear, plus an idea if you're stuck. The clock is ${count} minute${count > 1 ? "s" : ""} for the lot, and ends early once everyone is done.`,
    );

    // The first picture, everyone at once.
    await Promise.all(phones.map((p, i) => drawOne(p, i, p === phones[0] && count > 1)));
    await capture(
      "Everyone is drawing",
      "Strokes are drawn straight onto the canvas as the finger moves. Nothing is sent until the player taps Done, and then it goes as strokes, not an image.",
    );
    await Promise.all(phones.map((p) => submitDrawing(p)));
    await capture(
      "The main screen keeps count",
      "The main screen shows how far each player has got, never what they drew. Drawings stay secret until they turn up on a shirt.",
    );

    // The rest.
    for (let k = 1; k < count; k++) {
      await Promise.all(
        phones.map(async (p, i) => {
          await drawOne(p, i, false);
          await submitDrawing(p);
        }),
      );
    }
    await expect(phones[0].page.getByRole("heading", { name: "Drawings in!" })).toBeVisible();
  }

  /** Draws this player's next picture on the pad. With `fumble`, a stray line
   * goes in first and is undone, the way a real player would. */
  async function drawOne(p: Player, i: number, fumble: boolean) {
    const picture = pictureFor(i, drawn.get(p.name)!);

    if (fumble) {
      await stroke(p.page, { colour: "Black", size: 4, points: [[0.1, 0.9], [0.9, 0.1]] });
      await button(p, "Undo").click();
      await expect(p.page.getByTestId("pad-points")).toHaveText("0");
    }
    let colour = "";
    let size = 0;
    for (const s of picture.strokes) {
      if (s.colour !== colour) {
        await p.page.getByRole("radio", { name: s.colour, exact: true }).click();
        colour = s.colour;
      }
      if (s.size !== size) {
        await p.page.getByRole("radio", { name: `Size ${s.size}` }).click();
        size = s.size;
      }
      await stroke(p.page, s);
    }
  }

  /** One stroke on the pad. The pad is measured afresh each time: on a short
   * screen, tapping a colour under it scrolls the page, and a stale position
   * would draw off the pad. */
  async function stroke(page: Page, s: PadStroke) {
    const pad = page.locator(".ss-pad-canvas");
    await pad.scrollIntoViewIfNeeded();
    const box = (await pad.boundingBox())!;
    const at = ([x, y]: Pt): [number, number] => [box.x + box.width * x, box.y + box.height * y];
    const [first, ...rest] = s.points;
    await page.mouse.move(...at(first));
    await page.mouse.down();
    for (const pt of rest) await page.mouse.move(...at(pt), { steps: 2 });
    await page.mouse.up();
  }

  /** Taps Done and waits for the server to take it: the pad comes back empty
   * for the next drawing, or the phone says they're all in. */
  async function submitDrawing(p: Player) {
    const progress = await text(p.page.getByText(/^Drawing \d of \d$/));
    await p.page.getByRole("button", { name: /^Done/ }).click();
    await expect(p.page.getByText(progress, { exact: true })).toBeHidden();
    drawn.set(p.name, drawn.get(p.name)! + 1);
  }

  async function sloganPhase() {
    const need = await text(phones[0].page.getByText(/at least \d+ needed/));
    const min = Number(/at least (\d+)/.exec(need)![1]);
    const offset = min === 4 ? 0 : 4;
    await capture(
      `Write ${min} slogans`,
      `At least ${min} each, up to 50 characters. "I'm done" appears once you have enough. Someone else will end up putting these on a shirt.`,
    );
    await Promise.all(
      phones.map(async (p) => {
        for (let k = 0; k < min; k++) {
          const line = SLOGANS[p.name][offset + k];
          await p.page.getByLabel(`Slogan ${k + 1}`).pressSequentially(line, { delay: TYPING_MS });
          await button(p, "Add slogan").click();
          await expect(p.page.locator(".ss-slogan-list li")).toHaveCount(k + 1);
        }
      }),
    );
    await capture(
      "Slogans written",
      "Each phone keeps its own list. The main screen only shows how many each player has written.",
    );
    await Promise.all(phones.map((p) => button(p, "I’m done").click()));
  }

  async function designPhase() {
    await Promise.all(phones.map((p) => expect(p.page.getByRole("heading", { name: "Design your shirt" })).toBeVisible()));
    await capture(
      "The deal",
      "The server pooled every drawing and slogan not yet on a shirt, shuffled them, and dealt each player 2 drawings and 4 slogans, avoiding their own work. Here's what each phone got.",
    );
    await Promise.all(
      phones.map(async (p, i) => {
        await button(p, LAYOUTS[(i + drawn.get(p.name)!) % LAYOUTS.length]).click();
        await p.page.getByRole("radio", { name: SHIRT_COLOURS[(i + drawn.get(p.name)!) % SHIRT_COLOURS.length], exact: true }).first().click();
        const slogans = p.page.locator(".ss-slogan-pick");
        const n = await slogans.count();
        if (n > 1) await slogans.nth((i * 3 + 1) % n).click();
        const drawings = p.page.locator(".ss-pick-card");
        if ((await drawings.count()) > 1 && i % 2 === 1) await drawings.nth(1).click();
      }),
    );
    await capture(
      "Designing",
      "Each player picks a drawing and a slogan from their hand, a layout, a shirt colour, where the slogan sits and how big the drawing is, with a live preview. Tapping the shirt moves the drawing.",
    );
    await Promise.all(
      phones.map(async (p) => {
        await button(p, "Print it").click();
        await expect(p.page.getByRole("heading", { name: "Printed!" })).toBeVisible();
      }),
    );
  }

  /** A vote. Mostly for the shirt on stage, with some taste thrown in, so
   * upsets happen and, now and then, a tie. */
  async function vote(p: Player, i: number) {
    const side = (battles + i) % 3 === 0 ? 1 : Math.random() < 0.45 ? 1 : 0;
    await p.page.locator(".ss-side").nth(side).getByRole("button", { name: "Vote for this one" }).click();
    await expect(p.page.getByText("Your vote")).toBeVisible();
  }
});

/** A locator's visible text, on one line. */
async function text(l: Locator): Promise<string> {
  return (await l.innerText()).replace(/\s+/g, " ").trim();
}
