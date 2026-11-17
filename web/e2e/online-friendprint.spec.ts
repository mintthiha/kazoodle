import { expect, test, type Browser, type Locator, type Page } from "@playwright/test";
import { newPlayer, type Player } from "./support/table";

// Friendprint against the real server: a main screen hosting, phones playing,
// every phone a separate browser context. Nothing is mocked: phones tap real
// themes, fill in real ballots one role at a time, type their defence in a
// tie-break and vote in it.
//
// Videos are off: a dozen recordings at once slow the machine more than the
// game does.
test.use({ video: "off" });

const button = (page: Page, name: string | RegExp) => page.getByRole("button", { name });

interface Table {
  tv: Player;
  phones: Player[];
}

const NAMES = ["Ana", "Ben", "Cleo", "Dev", "Eli", "Fay", "Gus", "Hana", "Ivo", "Jun", "Kai", "Lea"];

/** Opens the main screen, reads its code, and joins n phones to it. */
async function table(browser: Browser, n: number): Promise<Table> {
  const tv = await newPlayer(browser, "TV", undefined, { viewport: { width: 1280, height: 800 }, isMobile: false, hasTouch: false });
  await tv.page.goto("/friendprint/screen");
  const code = (await tv.page.locator(".big-code").innerText()).trim();
  expect(code).toMatch(/^[A-Z0-9]{4}$/);

  const phones = await Promise.all(
    NAMES.slice(0, n).map(async (name) => {
      const p = await newPlayer(browser, name);
      await p.page.goto("/friendprint");
      await p.page.getByLabel("Your name (optional)").fill(name);
      await p.page.getByLabel("Room code").fill(code);
      await button(p.page, "Join").click();
      await expect(p.page.locator(".room-code-value")).toHaveText(code);
      return p;
    }),
  );
  await expect(tv.page.locator(".big-roster .roster-row")).toHaveCount(n);
  return { tv, phones };
}

const tvMain = (t: Table): Locator => t.tv.page.locator("main.fp-tv");
const phoneMain = (p: Player): Locator => p.page.locator("main.screen.fp");

/** Presses Next in the main screen's host panel and waits for the phase to
 * change. */
async function hostNext(t: Table) {
  const panel = t.tv.page.locator(".fp-host");
  if (!(await panel.evaluate((d) => (d as HTMLDetailsElement).open))) {
    await panel.locator("summary").click();
  }
  const clock = await tvMain(t).getAttribute("data-clock");
  await button(t.tv.page, "Next").click();
  await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock ?? "");
}

async function tvStage(t: Table, stage: string, timeout = 30_000) {
  await expect(tvMain(t)).toHaveAttribute("data-stage", stage, { timeout });
}

/** Waits for a phone to show that what it sent was taken, or for the phase to
 * have moved on already: once the last player is in, the round moves on after
 * a short pause, and with twelve browsers busy that pause can be over before
 * this looks. */
async function confirmed(p: Player, shown: Locator, clock: string) {
  await expect(shown.or(p.page.locator(`main.screen.fp:not([data-clock="${clock}"])`)).first()).toBeVisible();
}

/** Every phone catches up with the main screen's phase, and gets its key. */
async function inStep(t: Table): Promise<string> {
  const clock = (await tvMain(t).getAttribute("data-clock")) ?? "";
  await Promise.all(t.phones.map((p) => expect(phoneMain(p)).toHaveAttribute("data-clock", clock)));
  return clock;
}

/** One phone votes for a theme. */
async function voteTheme(p: Player, i: number, clock: string) {
  await p.page.locator(".fp-theme").nth(i % 3).click();
  await confirmed(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
}

/** How a phone fills its ballot: who gets role j, as a seat in the list of
 * people on its screen. Everyone sees that list in the same order. */
type Plan = (role: number, n: number) => number;

/** Role j goes to seat j: when everyone does this, the room is unanimous. */
const straight: Plan = (role) => role;
/** As straight, but with the first two roles' people swapped. Half the table
 * doing this ties those two roles. */
const swapped: Plan = (role) => (role === 0 ? 1 : role === 1 ? 0 : role);
/** Everyone shifted along by k seats. Three players each using a different k
 * tie every role three ways. */
const shifted =
  (k: number): Plan =>
  (role, n) =>
    (role + k) % n;

/** One phone fills in its ballot, a tap per role, and locks it. */
async function fillBallot(p: Player, n: number, plan: Plan, clock: string) {
  const page = p.page;
  await expect(page.locator(".fp-slot")).toHaveCount(n);
  // Nothing is matched yet, so Lock in is not on offer.
  await expect(page.locator(".dock button")).toBeDisabled();
  for (let role = 0; role < n; role++) {
    // Picking someone closes the role and opens the next empty one, so the
    // open role is always the one to fill.
    const open = page.locator(".fp-slot").nth(role);
    await expect(open).toHaveAttribute("data-open", "true");
    await open.locator(".fp-person").nth(plan(role, n)).click();
    await expect(page.locator(".fp-count")).toHaveText(`${role + 1} of ${n} roles matched`);
  }
  await button(page, "Lock in").click();
  await confirmed(p, page.getByRole("heading", { name: "Locked in" }), clock);
}

/** Plays the reveal from its first role to the recap, fighting out any
 * tie-break on the way. Returns how many tie-breaks there were. */
async function reveals(t: Table): Promise<number> {
  let tieBreaks = 0;
  for (;;) {
    const stage = await tvMain(t).getAttribute("data-stage");
    if (stage === "recap") return tieBreaks;

    if (stage === "reveal" || stage === "verdict") {
      await expect(t.tv.page.locator(".fp-reveal-role")).not.toBeEmpty();
      await hostNext(t);
      continue;
    }

    if (stage === "defence") {
      tieBreaks++;
      const clock = await inStep(t);
      await Promise.all(
        t.phones.map(async (p, i) => {
          const box = p.page.getByLabel("Your word");
          if ((await box.count()) === 0) return; // not one of the tied
          await box.fill(`word${i}`);
          await button(p.page, "Send").click();
          await confirmed(p, p.page.getByText("Your defence", { exact: true }), clock);
        }),
      );
      // Everyone tied is in: the vote opens by itself.
      await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock);
      continue;
    }

    if (stage === "tieVote") {
      const clock = await inStep(t);
      // Every tied player's word is up on the main screen.
      await expect(t.tv.page.locator(".fp-defence-word").first()).toContainText("word");
      await Promise.all(
        t.phones.map(async (p) => {
          const choices = p.page.getByRole("button", { name: /^Vote for/ });
          if ((await choices.count()) === 0) return; // tied, with others to decide
          await choices.first().click();
          await confirmed(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
        }),
      );
      await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock);
      continue;
    }

    throw new Error(`the reveal ran into the "${stage}" stage`);
  }
}

/** Plays one round from its theme vote to the end of its leaderboard.
 * plans[i] is how phone i fills its ballot. Returns the tie-breaks played. */
async function round(t: Table, plans: Plan[]): Promise<number> {
  const n = t.phones.length;
  await tvStage(t, "theme");
  await expect(t.tv.page.locator(".fp-tv-theme-card")).toHaveCount(3);
  let clock = await inStep(t);
  await Promise.all(t.phones.map((p, i) => voteTheme(p, i, clock)));

  // Everyone has voted: the theme is chosen by itself.
  await tvStage(t, "roles");
  await expect(t.tv.page.locator(".fp-tv-role-grid .fp-role")).toHaveCount(n);
  await hostNext(t);

  await tvStage(t, "assign");
  clock = await inStep(t);
  await Promise.all(t.phones.map((p, i) => fillBallot(p, n, plans[i], clock)));
  // The main screen shows who has locked in, and never a ballot.
  await expect(t.tv.page.locator(".fp-ballot, .fp-slot")).toHaveCount(0);

  await tvStage(t, "reveal");
  const tieBreaks = await reveals(t);

  await expect(t.tv.page.locator(".fp-recap-row")).toHaveCount(n);
  await expect(t.tv.page.locator(".fp-recap-nobody")).toHaveCount(0);
  await hostNext(t);
  await tvStage(t, "standings");
  await expect(t.tv.page.locator(".fp-tv .fp-standing")).toHaveCount(n);
  return tieBreaks;
}

/** The whole default game: three rounds. The first is unanimous; the second
 * splits the table so there are tie-breaks to fight out; the third is
 * unanimous again. */
async function wholeMatch(browser: Browser, n: number) {
  const t = await table(browser, n);
  await button(t.tv.page, "Start Friendprint").click();
  await expect(tvMain(t)).toBeVisible();
  for (const p of t.phones) await expect(phoneMain(p)).toBeVisible();

  const everyone = (plan: Plan) => t.phones.map(() => plan);
  // Three players cannot split evenly, so they each say something different
  // and the whole room is tied; bigger tables split down the middle.
  const split = n === 3 ? t.phones.map((_, i) => shifted(i)) : t.phones.map((_, i) => (i % 2 === 0 ? straight : swapped));

  // ── round 1: unanimous. Every player matched every role: a point each. ──
  expect(await round(t, everyone(straight))).toBe(0);
  for (const score of await t.tv.page.locator(".fp-tv .fp-score").allInnerTexts()) {
    expect(score.trim()).toBe(String(n));
  }
  await hostNext(t);

  // ── round 2: ties ──
  const ties = await round(t, split);
  if (n === 3 || n % 2 === 0) expect(ties).toBeGreaterThan(0);
  await hostNext(t);
  // Scores carry over: each phone shows its running total from now on.
  await expect(t.phones[0].page.locator(".fp-bar")).toContainText("pts, rank");

  // ── round 3 ──
  await round(t, everyone(straight));
  await hostNext(t);

  await tvStage(t, "final");
  await expect(t.tv.page.locator(".fp-final-title")).toHaveText(/wins!|tie/);
  await expect(t.tv.page.locator(".fp-title-card")).toHaveCount(n);
  for (const p of t.phones) {
    await expect(phoneMain(p)).toHaveAttribute("data-stage", "final");
    // Everyone earned at least the roles of the unanimous rounds, so every
    // title is built from real roles.
    await expect(p.page.locator(".fp-mine-title")).toHaveText(/^The \S+/);
    await expect(p.page.locator(".fp-mine .fp-title-roles")).toContainText("The ");
    await expect(p.page.locator(".fp-title-card")).toHaveCount(n);
  }

  // Only the host closes the results, and everyone goes back to the lobby.
  await expect(button(t.phones[0].page, "Back to the lobby")).toHaveCount(0);
  await button(t.tv.page, "Back to the lobby").click();
  await expect(t.tv.page.locator(".big-code")).toBeVisible();
  for (const p of t.phones) await expect(p.page.locator(".room-code-value")).toBeVisible();
}

test("a whole match with 3 players", async ({ browser }) => {
  test.setTimeout(300_000);
  await wholeMatch(browser, 3);
});

test("a whole match with 4 players", async ({ browser }) => {
  test.setTimeout(300_000);
  await wholeMatch(browser, 4);
});

test("a whole match with 8 players", async ({ browser }) => {
  test.setTimeout(600_000);
  await wholeMatch(browser, 8);
});

test("a whole match with 12 players", async ({ browser }) => {
  test.setTimeout(900_000);
  await wholeMatch(browser, 12);
});

test("a ballot can be changed until it is locked, and survives a reload", async ({ browser }) => {
  const t = await table(browser, 3);
  await button(t.tv.page, "Start Friendprint").click();
  await tvStage(t, "theme");
  await hostNext(t); // nobody voted: a theme is drawn
  await tvStage(t, "roles");
  await hostNext(t);
  await tvStage(t, "assign");

  const ana = t.phones[0];
  const page = ana.page;
  const slot = (i: number) => page.locator(".fp-slot").nth(i);
  await expect(page.locator(".fp-slot")).toHaveCount(3);

  // Seat 0 takes the first role, then is moved to the second: the first is
  // open again, and nobody is on two roles.
  await slot(0).locator(".fp-person").nth(0).click();
  await expect(slot(0)).toHaveAttribute("data-filled", "true");
  await expect(slot(1)).toHaveAttribute("data-open", "true");
  await slot(1).locator(".fp-person").nth(0).click();
  await expect(slot(0)).toHaveAttribute("data-filled", "false");
  await expect(slot(1)).toHaveAttribute("data-filled", "true");
  await expect(page.locator(".fp-count")).toHaveText("1 of 3 roles matched");
  const who = (await slot(1).locator(".fp-slot-who").textContent()) ?? "";

  // The server has the ballot, so a reload brings it back as it was.
  await page.reload();
  await expect(phoneMain(ana)).toHaveAttribute("data-stage", "assign");
  await expect(page.locator(".fp-count")).toHaveText("1 of 3 roles matched");
  await expect(slot(1).locator(".fp-slot-who")).toHaveText(who);
  await expect(page.getByText("If time runs out, your picks count as they are.")).toBeVisible();

  // Finish it from there and lock it in.
  await expect(slot(0)).toHaveAttribute("data-open", "true");
  await slot(0).locator(".fp-person").nth(1).click();
  await expect(slot(2)).toHaveAttribute("data-open", "true");
  await slot(2).locator(".fp-person").nth(2).click();
  await button(page, "Lock in").click();
  await expect(page.getByRole("heading", { name: "Locked in" })).toBeVisible();
  await expect(page.locator(".fp-slot")).toHaveCount(0);
  await expect(t.tv.page.locator(".fp-tv-seat", { hasText: "Ana" })).toHaveAttribute("data-done", "true");
});
