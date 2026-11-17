import { mkdirSync, writeFileSync } from "node:fs";
import { createHash } from "node:crypto";
import { fileURLToPath } from "node:url";
import { expect, test, type Locator } from "@playwright/test";
import { WEB_URL } from "../e2e/support/stack";
import type { Player } from "../e2e/support/table";
import { buildReplay, type Beat, type Shot } from "./replay";
import { closeAll, openTableWithScreen, settled } from "./windows";

// Friendprint, live on your screen against the real server: a main screen on
// the left hosting the room, phones beside it, and a narrator along the bottom
// saying what is going on. `npm run sim:friendprint`. Writes
// sim/output/friendprint-replay.html.
//
// Like the Fibblash simulation this one does not set the pace: Friendprint
// runs on the server's clocks, so the match moves on by itself exactly as it
// would at a party. The run watches the main screen, and whenever a new phase
// starts it photographs every window, narrates, and has the phones do their
// part. Every step checks what should now be true, so a run that finishes is
// also a test that passed.
//
// SIM_HEADLESS=1 runs without windows. SIM_HOLD is how long the windows stay up
// at the end, in seconds. SIM_PLAYERS is how many phones play, 3 to 5.
// SIM_ROUNDS is the match length, 2 to 4.

const HEADLESS = Boolean(process.env.SIM_HEADLESS);
const HOLD = Number(process.env.SIM_HOLD ?? 20);
const TYPING_MS = HEADLESS ? 0 : 60;
const OUTPUT = fileURLToPath(new URL("./output/", import.meta.url));

const CAST = ["Ana", "Ben", "Cleo", "Dev", "Eli"];
const NAMES = CAST.slice(0, Math.min(CAST.length, Math.max(3, Number(process.env.SIM_PLAYERS ?? 4))));
const N = NAMES.length;
const COUNT = ["", "one", "two", "three", "four", "five"][N];
const ROUNDS = Math.min(4, Math.max(2, Number(process.env.SIM_ROUNDS ?? 2)));

/** "Ana, Ben and Cleo". */
const listNames = (names: string[]) => `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;

/** What each player says in their own defence, in order. One word each. */
const WORDS: Record<string, string[]> = {
  Ana: ["spreadsheets", "obviously", "receipts", "destiny"],
  Ben: ["vibes", "always", "witnesses", "experience"],
  Cleo: ["science", "duh", "legally", "tradition"],
  Dev: ["trust", "evidence", "birthright", "practice"],
  Eli: ["snacks", "history", "talent", "karma"],
};

/** A ballot plan: plan[role] is the seat (0-based, in join order) given that
 * role. Always a permutation, so nobody holds two roles. */
type Plan = number[];

const shuffled = (n: number): Plan => {
  const seats = Array.from({ length: n }, (_, i) => i);
  for (let i = n - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [seats[i], seats[j]] = [seats[j], seats[i]];
  }
  return seats;
};

const swap = (plan: Plan, a: number, b: number): Plan => {
  const out = [...plan];
  [out[a], out[b]] = [out[b], out[a]];
  return out;
};

/** How the table votes in a round. Round one is arranged so that at least
 * one role ends in a tie; after that everyone mostly agrees with a shared
 * opinion and sometimes swaps two people, as friends do. */
function plansFor(round: number): Plan[] {
  const opinion = shuffled(N);
  if (round > 1) {
    return NAMES.map(() => {
      if (Math.random() > 0.4) return opinion;
      const a = Math.floor(Math.random() * N);
      return swap(opinion, a, (a + 1 + Math.floor(Math.random() * (N - 1))) % N);
    });
  }
  // Three players each shift everyone along by one more seat: every role is
  // then split three ways, and the whole room is tied.
  if (N === 3) return NAMES.map((_, i) => opinion.map((_, role) => opinion[(role + i) % N]));
  // An even table splits down the middle over who gets the first two roles.
  // At five, the fifth player gives the first role to a third person, which
  // leaves it tied two-two-one.
  return NAMES.map((_, i) => {
    if (N === 5 && i === 4) return [opinion[2], opinion[0], opinion[1], opinion[3], opinion[4]];
    return i % 2 === 0 || (N === 5 && i < 2) ? opinion : swap(opinion, 0, 1);
  });
}

const beats: Beat[] = [];
const images = new Map<string, string>();

/** A screen's visible text, on one line. */
const text = async (l: Locator) => (await l.innerText()).replace(/\s+/g, " ").trim();

test(`a main screen and ${COUNT} phones play a whole game of Friendprint`, async () => {
  mkdirSync(OUTPUT, { recursive: true });
  const stage = await openTableWithScreen(NAMES, WEB_URL);
  const { screen: tv, phones, narrator } = stage;
  const everyone = [tv, ...phones];
  const tvMain = tv.page.locator("main.fp-tv");
  const phoneMain = (p: Player) => p.page.locator("main.screen.fp");
  const button = (p: Player, name: string | RegExp) => p.page.getByRole("button", { name });

  let act = "Setting up";

  async function shot(p: Player): Promise<Shot> {
    await settled(p.page);
    const jpeg = await p.page.screenshot({ type: "jpeg", quality: 72, fullPage: p === tv });
    const id = createHash("sha1").update(jpeg).digest("hex").slice(0, 16);
    images.set(id, jpeg.toString("base64"));
    return p === tv ? { name: p.name, tag: "hosts the room", image: id, wide: true } : { name: p.name, image: id };
  }

  /** Narrates a step and photographs every window. No pause: the match is on
   * the server's clock, and the narration stays up while it runs. */
  async function capture(title: string, caption: string) {
    await narrator?.say(title, caption);
    beats.push({ act, title, caption, shots: await Promise.all(everyone.map(shot)) });
  }

  /** Every phone has caught up with the main screen's phase. Only asked in
   * phases that wait for the phones, which cannot move on meanwhile. */
  async function inStep(clock: string) {
    for (const p of phones) await expect(phoneMain(p)).toHaveAttribute("data-clock", clock);
  }

  try {
    // ─── The lobby ───────────────────────────────────────────────────────────
    act = "The lobby";
    await tv.page.goto("/friendprint/screen");
    const code = (await tv.page.locator(".big-code").innerText()).trim();
    await capture(
      "The main screen opens a room",
      `A TV or laptop opens Friendprint with "Host on a big screen". It creates room ${code} by itself and hosts it, but it never plays: it's the show everyone watches.`,
    );

    for (const p of phones) {
      await p.page.goto("/friendprint");
      await p.page.getByLabel("Your name (optional)").pressSequentially(p.name, { delay: TYPING_MS });
      await p.page.getByLabel("Room code").pressSequentially(code, { delay: TYPING_MS });
      await button(p, "Join").click();
      await expect(p.page.locator(".room-code-value")).toHaveText(code);
    }
    await expect(tv.page.locator(".big-roster .roster-row")).toHaveCount(N);

    await tv.page.locator(".choice", { hasText: "Rounds" }).locator(".choice-option", { hasText: new RegExp(`^${ROUNDS}$`) }).click();
    await expect(phones[0].page.locator(".setup-readout")).toContainText(String(ROUNDS));
    await capture(
      `${COUNT[0].toUpperCase()}${COUNT.slice(1)} phones join`,
      `${listNames(NAMES)} type the code on their own phones. The host picks ${ROUNDS} rounds; the phones see the pick but can't change it. Only the main screen has the start button.`,
    );
    await button(tv, "Start Friendprint").click();
    await expect(tvMain).toBeVisible();

    // ─── The match, phase by phase, as the server runs it ────────────────────
    let clock = "";
    let round = 0;
    let tieBreaks = 0;
    let suddenDeaths = 0;
    let splitPlanned = N >= 4; // one tie-break vote is split on purpose
    const wordsUsed = new Map(NAMES.map((n) => [n, 0]));

    for (let guard = 0; guard < 400; guard++) {
      // Wait for the next phase, whatever it is. The server decides when.
      await expect(tvMain).not.toHaveAttribute("data-clock", clock, { timeout: 90_000 });
      clock = (await tvMain.getAttribute("data-clock")) ?? "";
      const phase = (await tvMain.getAttribute("data-stage")) ?? "";

      if (phase === "final") {
        act = "The end";
        break;
      }

      if (phase === "theme") {
        round++;
        act = `Round ${round} of ${ROUNDS}`;
        await inStep(clock);
        const themes = await tv.page.locator(".fp-tv-theme-card h2").allInnerTexts();
        expect(themes).toHaveLength(3);
        await capture(
          `Round ${round}: pick a theme`,
          `Three themes are on offer: ${themes.join(", ")}. Everyone votes on their phone; the most-voted one is played, and a tie is drawn. A theme is never played twice in a match.`,
        );
        // Most of the table wants the same theme; one player wants another.
        const favourite = Math.floor(Math.random() * 3);
        for (const [i, p] of phones.entries()) {
          await p.page.locator(".fp-theme").nth(i === N - 1 ? (favourite + 1) % 3 : favourite).click();
          await expect(p.page.getByRole("heading", { name: "Vote cast" }).or(p.page.locator(`main.screen.fp:not([data-clock="${clock}"])`)).first()).toBeVisible();
        }
      } else if (phase === "roles") {
        const theme = await text(tv.page.locator(".fp-tv-heading"));
        await expect(tv.page.locator(".fp-tv-role-grid .fp-role")).toHaveCount(N);
        const roles = await tv.page.locator(".fp-tv-role-grid .fp-role-name").allInnerTexts();
        await capture(
          `The theme is ${theme}`,
          `It deals exactly one role per player, so ${N} players get ${N} roles: ${roles.join(", ")}. Nobody can act yet; this is the moment to read them.`,
        );
      } else if (phase === "assign") {
        await inStep(clock);
        const plans = plansFor(round);
        for (const [i, p] of phones.entries()) {
          await expect(p.page.locator(".fp-slot")).toHaveCount(N);
          for (let role = 0; role < N; role++) {
            // Picking someone closes the role and opens the next empty one.
            const slot = p.page.locator(".fp-slot").nth(role);
            await expect(slot).toHaveAttribute("data-open", "true");
            await slot.locator(".fp-person").nth(plans[i][role]).click();
            if (i === 0 && role === 0) {
              await capture(
                `${p.name} matches the first role`,
                `Each phone shows every role in a list, one open at a time with everyone's name under it, yourself included. A tap gives the role to that person and opens the next. Someone already used is dimmed, with the role they hold written under their name; tapping them moves them. Every tap is saved on the server, so a phone that drops loses nothing.`,
              );
            }
          }
          await expect(p.page.locator(".fp-count")).toHaveText(`${N} of ${N} roles matched`);
          if (i === 0) {
            await capture(
              `${p.name}'s ballot is complete`,
              `Every role has a different person on it, which is the one rule of a ballot. The list is now the review: any row can be tapped to change it, until Lock in. If the clock ran out first, the picks would count as they stand, and the phone says so the whole time.`,
            );
          }
          await button(p, "Lock in").click();
          await expect(p.page.getByRole("heading", { name: "Locked in" }).or(p.page.locator(`main.screen.fp:not([data-clock="${clock}"])`)).first()).toBeVisible();
          if (i === 0) {
            await expect(tv.page.locator('.fp-tv-seat[data-done="true"]')).toHaveCount(1);
            // Who, never what: the main screen is not sent any ballot.
            await expect(tv.page.locator(".fp-ballot, .fp-slot")).toHaveCount(0);
            await capture(
              `${p.name} locks in`,
              `A locked ballot can't be changed. The main screen lights ${p.name}'s name, but it never shows a ballot: the server doesn't send it one. Nobody sees anyone else's picks before the reveal, or after it.`,
            );
          }
        }
      } else if (phase === "reveal") {
        const role = await text(tv.page.locator(".fp-reveal-role"));
        const position = await text(tv.page.locator(".fp-reveal .fp-kicker"));
        const outcome = (await tv.page.locator(".fp-reveal").getAttribute("data-outcome")) ?? "";
        const line = await text(tv.page.locator(".fp-outcome"));
        const bars = (await tv.page.locator(".fp-bar-row").allInnerTexts()).map((b) => b.replace(/\s+/g, " ").trim().replace(/^\S+ /, ""));
        const count = `The ballots: ${bars.join(", ")}.`;
        if (outcome === "winner") {
          const scorers = await text(tv.page.locator(".fp-scorers"));
          await capture(
            `${role}: ${line}`,
            `${position}. ${count} One person leads, so the role is theirs. Getting a role scores nothing by itself: the point goes to everyone whose ballot said so. ${scorers}.`,
          );
        } else if (outcome === "tie") {
          await expect(tv.page.locator(".fp-scorers")).toHaveCount(0);
          await capture(
            `${role}: ${line}`,
            `${position}. ${count} The lead is shared, so nobody has the role yet and nobody has scored for it. A tie-break comes next.`,
          );
        } else {
          await capture(`${role}: ${line}`, `${position}. No ballot matched anyone to this role, so it goes to nobody.`);
        }
      } else if (phase === "defence") {
        await inStep(clock);
        const sudden = (await tv.page.locator(".fp-tv-alarm").innerText()).toLowerCase().includes("sudden");
        if (sudden) suddenDeaths++;
        else tieBreaks++;
        const heading = await text(tv.page.locator(".fp-tv-heading"));
        await capture(
          sudden ? `Sudden death: ${heading}` : `Tie-break: ${heading}`,
          sudden
            ? "The tie-break vote was tied as well, so it is run once more between those still level. If this one ties too, the role is drawn, and nobody gets a bonus for luck. A round can never get stuck."
            : "The tied players each get one word to say why the role should be theirs. Only they have a text box; everyone else sees who is still writing.",
        );
        for (const p of phones) {
          const box = p.page.getByLabel("Your word");
          if ((await box.count()) === 0) continue; // not one of the tied
          const n = wordsUsed.get(p.name)!;
          wordsUsed.set(p.name, n + 1);
          await box.pressSequentially(WORDS[p.name][n % WORDS[p.name].length], { delay: TYPING_MS });
          await button(p, "Send").click();
          await expect(p.page.getByText("Your defence", { exact: true }).or(p.page.locator(`main.screen.fp:not([data-clock="${clock}"])`)).first()).toBeVisible();
        }
      } else if (phase === "tieVote") {
        await inStep(clock);
        const words = (await tv.page.locator(".fp-defence").allInnerTexts()).map((d) => d.replace(/\s+/g, " ").trim().replace(/^\S+ /, ""));
        const voters: Player[] = [];
        for (const p of phones) if ((await button(p, /^Vote for/).count()) > 0) voters.push(p);
        // One vote is split on purpose, once, to show sudden death.
        const split = splitPlanned && voters.length === 2 && tieBreaks >= 2 && suddenDeaths === 0;
        if (split) splitPlanned = false;
        await capture(
          await text(tv.page.locator(".fp-tv-heading")),
          `The defences: ${words.join(" · ")}. ${
            voters.length === N
              ? "The whole room was tied, so everyone votes, for anyone but themselves."
              : `${listNames(voters.map((v) => v.name))} ${voters.length === 1 ? "was" : "were"} not tied, so the vote is theirs.`
          } Winning it is worth 2 points.${split ? " This time the voters disagree." : ""}`,
        );
        for (const [i, p] of voters.entries()) {
          const choices = button(p, /^Vote for/);
          await choices.nth(split ? i % 2 : 0).click();
          await expect(p.page.getByRole("heading", { name: "Vote cast" }).or(p.page.locator(`main.screen.fp:not([data-clock="${clock}"])`)).first()).toBeVisible();
        }
      } else if (phase === "verdict") {
        const line = await text(tv.page.locator(".fp-outcome"));
        const how = await text(tv.page.locator(".fp-how"));
        const scorers = (await tv.page.locator(".fp-scorers").count()) > 0 ? ` ${await text(tv.page.locator(".fp-scorers"))}.` : "";
        await capture(line, `${how}${scorers} Now that the role has an owner, the ballots that named them score their point too.`);
      } else if (phase === "recap") {
        await expect(tv.page.locator(".fp-recap-row")).toHaveCount(N);
        const rows = (await tv.page.locator(".fp-recap-row").allInnerTexts()).map((r) => r.replace(/\s+/g, " ").trim());
        await capture(
          `Round ${round}: who is who`,
          `Every role and who the room gave it to. Someone can end a round with several roles, or none. ${rows.join(" · ")}`,
        );
      } else if (phase === "standings") {
        await expect(tv.page.locator(".fp-tv .fp-standing")).toHaveCount(N);
        const rows = (await tv.page.locator(".fp-tv .fp-standing").allInnerTexts()).map((r) => r.replace(/\s+/g, " ").trim());
        // Each phone's own score agrees with the main screen.
        for (const p of phones) {
          const row = tv.page.locator(".fp-tv .fp-standing", { hasText: p.name });
          const score = (await row.locator(".fp-score").innerText()).trim();
          await expect(p.page.locator(".fp-bar")).toContainText(`${score} pts`);
        }
        await capture(
          `Scores after round ${round}`,
          `One leaderboard for the whole match: a point per role you matched the way the room did, two per tie-break vote won. ${rows.join(" · ")}`,
        );
      }
    }

    // ─── The end ─────────────────────────────────────────────────────────────
    expect(round).toBe(ROUNDS);
    expect(tieBreaks).toBeGreaterThan(0);
    const headline = await text(tv.page.locator(".fp-final-title"));
    await expect(tv.page.locator(".fp-title-card")).toHaveCount(N);
    const titles: string[] = [];
    for (const p of phones) {
      await expect(p.page.locator(".fp-final-title")).toHaveText(headline);
      titles.push(`${p.name} is ${await text(p.page.locator(".fp-mine-title"))}`);
    }
    await capture(
      headline,
      `Everyone gets a title built only from roles they really earned: the first role's adjective, the latest role's noun, and a third word with three roles or more. Someone with no roles gets a "mystery" title instead. ${titles.join(". ")}. Only the host can close the results.`,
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
    title: "Friendprint Replay",
    source: `A main screen and ${COUNT} phones against the real server`,
  });
  writeFileSync(`${OUTPUT}friendprint-replay.html`, html);
  console.log(`\nReplay: ${OUTPUT}friendprint-replay.html (${beats.length} steps)\n`);
});
