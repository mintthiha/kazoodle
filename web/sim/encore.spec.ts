import { mkdirSync, writeFileSync } from "node:fs";
import { createHash } from "node:crypto";
import { fileURLToPath } from "node:url";
import { expect, test, type Locator } from "@playwright/test";
import { WEB_URL } from "../e2e/support/stack";
import type { Player } from "../e2e/support/table";
import { buildReplay, type Beat, type Shot } from "./replay";
import { closeAll, openTableWithScreen, settled } from "./windows";

// Encore House, live on your screen against the real server: a main screen on
// the left hosting the room, five phones beside it, and a narrator along the
// bottom. `npm run sim:encore`. Writes sim/output/encore-replay.html.
//
// Nobody presses Next. The season runs on the server's clocks, exactly as it
// would at a party: the run watches the main screen, and whenever a new phase
// starts it photographs every window, narrates, and has the phones do their
// part. Each player is a character with their own answers, taste in jokes,
// one ally and a list of grudges, so the votes go the way people's would.
// Every step checks what should now be true, so a run that finishes is also a
// test that passed.
//
// SIM_HEADLESS=1 runs without windows. SIM_HOLD is how long the windows stay
// up at the end, in seconds. SIM_READ is how long, in seconds, the phones wait
// after the narrator explains a step before they act, so a watcher can read
// it; it only applies to steps that wait on the phones, since everything else
// runs on the server's clock.

const HEADLESS = Boolean(process.env.SIM_HEADLESS);
const HOLD = Number(process.env.SIM_HOLD ?? 20);
const TYPING_MS = HEADLESS ? 0 : 70;
const READ_MS = HEADLESS ? 0 : Number(process.env.SIM_READ ?? 4) * 1000;
const OUTPUT = fileURLToPath(new URL("./output/", import.meta.url));

interface Character {
  /** Their defining detail, typed by hand; or an index into the offered list. */
  tag: string | number;
  look: number;
  /** One answer per round, in their voice. Written to fit any prompt of that
   * round's kind, since the server draws the prompt. Round four's is an
   * accusation, aimed at their first grudge. */
  answers: [string, string, string, string, string];
  goodbye: string;
  /** Whose jokes they like, best first. */
  taste: string[];
  ally: string;
  /** Who they would rather see gone, worst first. */
  grudges: string[];
}

const CHARACTERS: Record<string, Character> = {
  Ana: {
    tag: "Amateur Detective",
    look: 1,
    answers: [
      "A magnifying glass and a list of everyone’s secrets, alphabetised",
      "We’d open a detective agency and solve exactly zero cases",
      "Whoever ate my yogurt: I know. I always know.",
      "Silent, sneaky, and the only one with no alibi for the yogurt",
      "I didn’t come here to make friends. I came to make spreadsheets.",
    ],
    goodbye: "I’ve left a dossier on each of you. Sleep well.",
    taste: ["Dev", "Eli", "Cleo", "Ben"],
    ally: "Ben",
    grudges: ["Dev", "Cleo", "Eli", "Ben"],
  },
  Ben: {
    tag: 1,
    look: 3,
    answers: [
      "A karaoke machine and absolutely no apologies",
      "A duet so bad the neighbours file a formal complaint",
      "Sing it, don’t say it",
      "Mimes eating my sandwich, then actually eats it",
      "Vote for me or I sing again. Your choice.",
    ],
    goodbye: "This isn’t goodbye. This is an intermission.",
    taste: ["Ana", "Eli", "Dev", "Cleo"],
    ally: "Ana",
    grudges: ["Dev", "Eli", "Cleo", "Ana"],
  },
  Cleo: {
    tag: "Professional Napper",
    look: 7,
    answers: [
      "A pillow. Two pillows. Fine, seven pillows.",
      "A nap-pod franchise called Snooze Control",
      "Do not wake me for the twist",
      "Brought a llama. The llama snores. Guilty.",
      "I won this season in my sleep, literally",
    ],
    goodbye: "Wake me when it’s my turn to come back.",
    taste: ["Eli", "Dev", "Ben", "Ana"],
    ally: "Dev",
    grudges: ["Eli", "Ben", "Ana", "Dev"],
  },
  Dev: {
    tag: "Part-Time Mime",
    look: 16,
    answers: [
      "*silently unpacks an invisible suitcase*",
      "We communicate only through interpretive dance",
      "Mime’s the word",
      "*points, then mimes sleeping straight through a fire drill*",
      "*mimes lifting a trophy, then mimes dropping it*",
    ],
    goodbye: "*waves sadly, walks into an invisible wall*",
    taste: ["Cleo", "Eli", "Ana", "Ben"],
    ally: "Cleo",
    grudges: ["Cleo", "Ana", "Ben", "Eli"],
  },
  Eli: {
    tag: "Llama Whisperer",
    look: 12,
    answers: [
      "A llama named Gerald. He has a contract.",
      "We adopt a llama and fight over custody",
      "The llama did it",
      "Gerald saw everything, and Gerald does not lie",
      "Gerald and I would like to thank the academy",
    ],
    goodbye: "Gerald will avenge me.",
    taste: ["Ben", "Ana", "Cleo", "Dev"],
    ally: "Ana",
    grudges: ["Dev", "Ana", "Ben", "Cleo"],
  },
};

/** Who each player means to vote out, round by round. Round two splits the
 * house down the middle so the runoff gets its moment; the runoff then goes
 * the way of the RUNOFF line. Anyone whose pick is protected, blocked or not
 * on the ballot falls back to their grudges. */
const TARGETS: Record<string, string>[] = [
  { Ana: "Dev", Ben: "Dev", Cleo: "Eli", Dev: "Cleo", Eli: "Dev" },
  { Ana: "Cleo", Ben: "Eli", Cleo: "Ben", Dev: "Cleo", Eli: "Ben" },
  { Ana: "Eli", Ben: "Eli", Cleo: "Ana", Dev: "Ana", Eli: "Ana" },
  { Ana: "Cleo", Ben: "Cleo", Cleo: "Ben", Dev: "Ben", Eli: "Ben" },
  { Ana: "Eli", Ben: "Eli", Cleo: "Dev", Dev: "Eli", Eli: "Dev" },
];
/** How funny the room finds each character's answer, round by round. A vote
 * goes to the best of what's on offer, nudged up for a friend and for the
 * voter's own taste, so the house mostly agrees but not always. */
const FUNNY: Record<string, number>[] = [
  { Ana: 2, Ben: 3, Cleo: 2, Dev: 1, Eli: 4 },
  { Ana: 2, Ben: 2, Cleo: 4, Dev: 3, Eli: 2 },
  { Ana: 4, Ben: 1, Cleo: 2, Dev: 3, Eli: 3 },
  { Ana: 2, Ben: 3, Cleo: 1, Dev: 4, Eli: 3 },
  { Ana: 3, Ben: 2, Cleo: 4, Dev: 3, Eli: 2 },
];

/** How much a voter likes an answer by this author this round. */
function liking(voter: string, author: string, round: number): number {
  const c = CHARACTERS[voter];
  const taste = c.taste.indexOf(author);
  return FUNNY[round - 1][author] + (author === c.ally ? 1.2 : 0) + (taste < 0 ? 0 : (3 - taste) * 0.3);
}

const RUNOFF: Record<string, string> = { Ana: "Cleo", Ben: "Cleo", Cleo: "Ben", Dev: "Cleo", Eli: "Cleo" };

const NAMES = Object.keys(CHARACTERS);
const N = NAMES.length;

/** "Ana, Ben and Cleo". */
const listNames = (names: string[]) =>
  names.length <= 1 ? (names[0] ?? "") : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;

/** Every stage name a player has gone by, and whose it is: their own name to
 * begin with, then each one a recast gives them. A recast changes a vowel
 * ("Ana" comes back as "Ena"), so the name can't simply be searched for. */
const aliases = new Map<string, string>(NAMES.map((n) => [n, n]));

/** A name as a regular expression that matches it literally ("Bryn 2.0"). */
const escapeRegExp = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

/** Which player a piece of text names, by any stage name they have had. The
 * longest name that fits wins, and only as a whole word. */
function whoIs(stage: string): string {
  let who = "";
  let longest = 0;
  for (const [alias, player] of aliases) {
    const whole = new RegExp(`(^|[^\\p{L}])${escapeRegExp(alias)}($|[^\\p{L}])`, "u");
    if (alias.length > longest && whole.test(stage)) {
      who = player;
      longest = alias.length;
    }
  }
  return who;
}

const beats: Beat[] = [];
const images = new Map<string, string>();

/** A locator's visible text, on one line. */
const text = async (l: Locator) => (await l.innerText()).replace(/\s+/g, " ").trim();
const texts = async (l: Locator) => (await l.allInnerTexts()).map((s) => s.replace(/\s+/g, " ").trim());

test("a main screen and five phones play a whole season of Encore House", async () => {
  mkdirSync(OUTPUT, { recursive: true });
  const stage = await openTableWithScreen(NAMES, WEB_URL);
  const { screen: tv, phones, narrator } = stage;
  const everyone = [tv, ...phones];
  const tvMain = tv.page.locator("main.eh-tv");
  const phoneMain = (p: Player) => p.page.locator("main.screen.eh");
  const button = (p: Player, name: string | RegExp) => p.page.getByRole("button", { name });
  const byName = new Map(phones.map((p) => [p.name, p]));

  let act = "Setting up";

  async function shot(p: Player): Promise<Shot> {
    await settled(p.page);
    const jpeg = await p.page.screenshot({ type: "jpeg", quality: 70, fullPage: p === tv });
    const id = createHash("sha1").update(jpeg).digest("hex").slice(0, 16);
    images.set(id, jpeg.toString("base64"));
    return p === tv ? { name: p.name, tag: "hosts the show", image: id, wide: true } : { name: p.name, image: id };
  }

  /** Narrates a step and photographs every window. No pause: the season is
   * on the server's clock, and the narration stays up while it runs. */
  async function capture(title: string, caption: string) {
    await narrator?.say(title, caption);
    beats.push({ act, title, caption, shots: await Promise.all(everyone.map(shot)) });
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
    await expect(shown.or(p.page.locator(`main.screen.eh:not([data-clock="${clock}"])`)).first()).toBeVisible();
  }

  /** Each phone's private score, as only that phone shows it. */
  async function privateScores(): Promise<string> {
    const rows: string[] = [];
    for (const p of phones) {
      const badge = p.page.locator(".eh-bar-score");
      if ((await badge.count()) > 0) rows.push(`${p.name} ${(await badge.innerText()).replace(/\D+/g, "")}`);
    }
    return rows.join(" · ");
  }

  /** Who the anonymous or named answer was written by: the run wrote them all. */
  const authorOfText = (round: number, answer: string) =>
    NAMES.find((n) => CHARACTERS[n].answers[round - 1] === answer) ?? "";

  try {
    // ─── The lobby ───────────────────────────────────────────────────────────
    act = "The lobby";
    await tv.page.goto("/encore/screen");
    const code = (await tv.page.locator(".big-code").innerText()).trim();
    await capture(
      "The main screen opens a room",
      `A TV or laptop opens Encore House with "Host on a big screen". It creates room ${code} and hosts it, but never plays: it's the show everyone watches.`,
    );
    for (const p of phones) {
      await p.page.goto("/encore");
      await p.page.getByLabel("Your name (optional)").pressSequentially(p.name, { delay: TYPING_MS });
      await p.page.getByLabel("Room code").pressSequentially(code, { delay: TYPING_MS });
      await button(p, "Join").click();
      await expect(p.page.locator(".room-code-value")).toHaveText(code);
    }
    await expect(tv.page.locator(".big-roster .roster-row")).toHaveCount(N);
    await capture(
      "Five contestants move in",
      `${listNames(NAMES)} type the code on their own phones. Only the main screen has the start button.`,
    );
    await button(tv, "Start Encore House").click();
    await expect(tvMain).toBeVisible();

    // ─── The season, phase by phase, as the server runs it ───────────────────
    let clock = "";
    let round = 0;
    let runoffs = 0;
    let reentries = 0;
    const advantagesUsed: string[] = [];

    for (let guard = 0; guard < 400; guard++) {
      await expect(tvMain).not.toHaveAttribute("data-clock", clock, { timeout: 90_000 });
      clock = (await tvMain.getAttribute("data-clock")) ?? "";
      const phase = (await tvMain.getAttribute("data-stage")) ?? "";
      if (phase === "final") {
        act = "The finale";
        break;
      }

      switch (phase) {
        case "casting": {
          act = "Casting";
          await inStep(clock);
          for (const p of phones) {
            const c = CHARACTERS[p.name];
            await p.page.locator(".eh-look-pick").nth(c.look).click();
            if (typeof c.tag === "number") await p.page.locator(".eh-tag-pick").nth(c.tag).click();
            else await p.page.getByLabel("Or write your own").pressSequentially(c.tag, { delay: TYPING_MS });
            if (p === phones[0]) {
              await capture(
                "Everyone creates a contestant",
                "Each phone picks a look and a defining detail: one of six on offer, or typed by hand. It's a role-play cue, not a stat. Everyone starts on 5 points, and from here on each phone shows only its own score.",
              );
              await pause();
            }
            await button(p, "I’m ready").click();
            await taken(p, p.page.getByText("You’re cast."), clock);
          }
          break;
        }

        case "cast": {
          const cards = await texts(tv.page.locator(".eh-card"));
          expect(cards).toHaveLength(N);
          await capture("Meet the cast", cards.join(" · "));
          break;
        }

        case "intro": {
          round++;
          act = `Round ${round} of 5`;
          const title = await text(tv.page.locator(".eh-prompt .eh-kicker"));
          const prompt = await text(tv.page.locator(".eh-prompt-text"));
          const rule = await text(tv.page.locator(".eh-rule"));
          let extra = "";
          if (round === 2) {
            const about = await text(phones[0].page.locator(".eh-lead"));
            extra = ` Every phone names its own partner in the prompt; Ana's says: "${about}"`;
          }
          await capture(`${title}: ${prompt}`, `${rule}${extra}`);
          break;
        }

        case "write": {
          await inStep(clock);
          const accusing = round === 4;
          await narrator?.say(
            accusing ? "Everyone makes an accusation" : "Everyone writes an answer",
            accusing
              ? "Each phone picks a housemate to accuse, then writes the accusation. Nothing can be sent until someone is picked."
              : "Watch the phones: each contestant types their answer in character.",
          );
          await pause();
          for (const p of phones) {
            if (accusing) {
              const targets = p.page.locator(".eh-accuse button.eh-target");
              const names = (await targets.allInnerTexts()).map(whoIs);
              await targets.nth(Math.max(0, names.indexOf(CHARACTERS[p.name].grudges[0]))).click();
            }
            await p.page.locator("#eh-answer textarea").pressSequentially(CHARACTERS[p.name].answers[round - 1], { delay: TYPING_MS });
            await button(p, "Send").click();
            await taken(p, p.page.locator(".eh-mine"), clock);
            if (p === phones[0]) {
              await capture(
                "Everyone writes an answer",
                "Answers are private until writing closes, and can be edited until then. The main screen lights each contestant's bulb as they send, and shows nothing else.",
              );
            }
          }
          break;
        }

        case "answers": {
          const shown = await texts(tv.page.locator(".eh-answer-text"));
          const anon = (await tv.page.locator(".eh-answers .eh-person").count()) === 0;
          await capture(
            "The answers",
            anon
              ? `In the Quickie nobody's name is on an answer, and the order is shuffled. The server keeps who wrote what until the vote closes. ${shown.map((s, i) => `${i + 1}. ${s}`).join(" · ")}`
              : shown.join(" · "),
          );
          break;
        }

        case "vote": {
          await inStep(clock);
          await capture("Vote for the best answer", "Each phone votes for one answer, never its own; its own is marked and can't be tapped. The main screen lights a bulb per vote but never says who voted for what.");
          await pause();
          for (const p of phones) {
            const choices = p.page.locator("button.eh-answer-body");
            const labels = (await choices.evaluateAll((els) => els.map((e) => e.getAttribute("aria-label") ?? ""))).map((l) =>
              l.replace(/^Vote for: /, ""),
            );
            // The answer they like best, of those on offer.
            const ranked = labels
              .map((l, i) => ({ i, author: authorOfText(round, l) }))
              .sort((a, b) => liking(p.name, b.author, round) - liking(p.name, a.author, round));
            await choices.nth(ranked[0].i).click();
            await taken(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
          }
          break;
        }

        case "result": {
          const banner = await text(tv.page.locator(".eh-banner h1"));
          const note = (await tv.page.locator(".eh-banner .status").count()) ? `${await text(tv.page.locator(".eh-banner .status"))} ` : "";
          const prize = (await tv.page.locator(".eh-advantage-name").count()) ? await text(tv.page.locator(".eh-advantage-name")) : "";
          const help = (await tv.page.locator(".eh-advantage-help").count()) ? await text(tv.page.locator(".eh-advantage-help")) : "";
          const rows = await texts(tv.page.locator(".eh-answer"));
          await capture(
            banner,
            `${note}${prize ? `${prize}: ${help} ` : ""}A point per vote, to the writer, and 2 more to the top answer. ${round === 3 ? "Now the Quickie's authors are revealed. " : ""}${rows.join(" · ")}`,
          );
          break;
        }

        case "advantage": {
          await inStep(clock);
          const heading = await text(tv.page.locator(".eh-banner h1"));
          await capture(heading, "Only the winner's phone can aim it. Everyone else waits, and the main screen keeps the target secret until the elimination opens.");
          await pause();
          for (const p of phones) {
            const targets = p.page.locator("button.eh-target");
            if ((await targets.count()) === 0) continue;
            const kind = await text(p.page.locator(".eh-kicker").first());
            const labels = await targets.evaluateAll((els) => els.map((e) => e.getAttribute("aria-label") ?? ""));
            const c = CHARACTERS[p.name];
            // A bodyguard for the ally; bonus and cancel on yourself; a swap
            // or a block on the person you trust least.
            const wanted = /Bodyguard/.test(kind)
              ? [c.ally]
              : /Bonus|Cancel/.test(kind)
                ? [p.name]
                : c.grudges;
            const pick = Math.max(
              0,
              labels.findIndex((l) => wanted.some((w) => whoIs(l) === w)),
            );
            await targets.nth(pick).click();
            advantagesUsed.push(`${p.name}: ${kind} on ${whoIs(labels[pick])}`);
            await taken(p, p.page.getByRole("heading", { name: "Done. It plays out in the elimination." }), clock);
          }
          break;
        }

        case "elimVote": {
          await inStep(clock);
          const runoff = clock.endsWith(":true");
          if (runoff) runoffs++;
          const plays = await texts(tv.page.locator(".eh-plays li"));
          await capture(
            runoff ? "A tie! The house votes again" : `Round ${round}: who should leave the house?`,
            runoff
              ? "The lead was shared, so there's a runoff between only the tied. If that ties too, the show draws one."
              : `Secret vote, never for yourself. Vote for whoever goes and earn a point; whoever goes loses 2. ${plays.length ? `In play: ${plays.join("; ")}.` : "No advantages in play."} Private scores right now, each seen only on its own phone: ${await privateScores()}.`,
          );
          await pause();
          for (const p of phones) {
            const choices = button(p, /^Vote out/);
            if ((await choices.count()) === 0) continue; // blocked
            const labels = await choices.evaluateAll((els) => els.map((e) => e.getAttribute("aria-label") ?? ""));
            const c = CHARACTERS[p.name];
            const first = runoff ? RUNOFF[p.name] : TARGETS[round - 1][p.name];
            const safe = await p.page.locator(".eh-target:has(.eh-safe)").evaluateAll((els) => els.map((e) => e.getAttribute("aria-label") ?? ""));
            const order = [first, ...c.grudges];
            let pick = -1;
            for (const who of order) {
              pick = labels.findIndex((l) => whoIs(l) === who && !safe.includes(l));
              if (pick >= 0) break;
            }
            await choices.nth(Math.max(0, pick)).click();
            await taken(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
          }
          break;
        }

        case "elimResult": {
          const out = await text(tv.page.locator(".eh-out h1"));
          const tallies = await texts(tv.page.locator(".eh-tally"));
          const drawn = (await tv.page.locator(".eh-out .status").count()) > 0;
          await capture(out, `${drawn ? "Deadlocked, so the show decided. " : ""}The votes: ${tallies.join(" · ")}. Nobody sees who voted for whom.`);
          break;
        }

        case "goodbye": {
          await inStep(clock);
          const leaving = whoIs(await text(tv.page.locator(".eh-banner h1")));
          const p = byName.get(leaving)!;
          await capture(
            `${leaving} says goodbye`,
            `${leaving}'s phone gets a box for a parting line; everyone else waits. This is the show's big moment, but ${leaving} isn't really going anywhere.`,
          );
          await pause();
          await p.page.getByLabel("Your goodbye").pressSequentially(CHARACTERS[leaving].goodbye, { delay: TYPING_MS });
          await button(p, "Send").click();
          break;
        }

        case "reentry": {
          reentries++;
          // "Formerly <old name>" says who this is; the card, who they are now.
          const who = whoIs(await text(tv.page.locator(".eh-goodbye-quote figcaption")));
          const newName = await text(tv.page.locator(".eh-door .eh-card-name"));
          expect(who).not.toBe("");
          aliases.set(newName, who);
          const back = await text(tv.page.locator(".eh-back"));
          const quote = await text(tv.page.locator(".eh-goodbye-quote blockquote"));
          const card = await text(tv.page.locator(".eh-door .eh-card"));
          await capture(
            `Ding-dong! ${back}`,
            `"${quote}" Then the doorbell: ${who} again, same phone, same score (less the 2), but a name one vowel off, a new detail and a new look: ${card}.`,
          );
          break;
        }

        case "finaleVote": {
          act = "The finale";
          await inStep(clock);
          const cards = await texts(tv.page.locator(".eh-card"));
          await capture(
            "Who deserves to win?",
            `The whole house as it stands, old names and all: ${cards.join(" · ")}. Each phone votes for anyone but itself, and every vote is worth 2 points. Private scores before it: ${await privateScores()}.`,
          );
          await pause();
          for (const p of phones) {
            const choices = button(p, /^Vote for /);
            const labels = (await choices.evaluateAll((els) => els.map((e) => e.getAttribute("aria-label") ?? ""))).map(whoIs);
            await choices.nth(Math.max(0, labels.indexOf(CHARACTERS[p.name].ally))).click();
            await taken(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
          }
          break;
        }
      }
    }

    // ─── The finale ──────────────────────────────────────────────────────────
    expect(round).toBe(5);
    expect(reentries).toBe(5);
    const headline = await text(tv.page.locator(".eh-final-title"));
    const standings = await texts(tv.page.locator(".eh-standing"));
    expect(standings).toHaveLength(N);
    for (const p of phones) await expect(p.page.locator(".eh-final-mine")).toContainText("rank");
    await capture(
      headline,
      `For the first time, everyone's score at once, revealed from last place up: ${standings.join(" · ")}. ${runoffs} runoff${runoffs === 1 ? "" : "s"}; advantages aimed: ${advantagesUsed.join("; ") || "none"}.`,
    );

    // The winner, and only the winner, gets a box for a victory speech.
    let speaker: Player | undefined;
    for (const p of phones) {
      if ((await p.page.getByLabel("Your speech").count()) > 0) {
        speaker = p;
        break;
      }
    }
    expect(speaker).toBeDefined();
    await speaker!.page.getByLabel("Your speech").pressSequentially(`${speaker!.name} thanks the house, and Gerald`, { delay: TYPING_MS });
    await button(speaker!, "Send").click();
    await expect(tv.page.locator(".eh-speech blockquote")).toContainText("thanks the house");
    await capture("The victory speech", "The winner's phone offers a speech box; what they write goes straight up on the main screen.");

    await button(tv, "Back to the lobby").click();
    await expect(tv.page.locator(".big-code")).toHaveText(code);
    for (const p of phones) await expect(p.page.locator(".room-code-value")).toHaveText(code);
    await capture("Back to the lobby", "Same room, same code, same players: ready for season two.");

    if (!HEADLESS) {
      await narrator?.say("That's the whole season", `Every step was checked as it happened. These windows close in ${HOLD} seconds.`);
      await tv.page.waitForTimeout(HOLD * 1000);
    }
  } finally {
    await closeAll();
  }

  const html = buildReplay(beats, images, new Date(), {
    title: "Encore House Replay",
    source: "A main screen and five phones against the real server",
  });
  writeFileSync(`${OUTPUT}encore-replay.html`, html);
  console.log(`\nReplay: ${OUTPUT}encore-replay.html (${beats.length} steps)\n`);
});
