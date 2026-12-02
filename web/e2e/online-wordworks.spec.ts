import { expect, test, type Browser, type Locator, type Page } from "@playwright/test";
import { newPlayer, type Player } from "./support/table";

// WordWorks against the real server: a main screen hosting, phones playing,
// every phone a separate browser context. Nothing is mocked: phones type real
// warm-ups into the boxes on screen, tap the tiles they were dealt into an
// answer, and vote on the answers the server shows them.
//
// The spec asks for games at 3, 4, 6 and 10 players. Videos are off: ten
// recordings at once slow the machine more than the game does.
test.use({ video: "off" });

const button = (page: Page, name: string | RegExp) => page.getByRole("button", { name });

interface Table {
  tv: Player;
  phones: Player[];
}

const NAMES = ["Ana", "Ben", "Cleo", "Dev", "Eli", "Fay", "Gus", "Hana", "Ivo", "Jun"];

/** Opens the main screen, reads its code, and joins n phones to it. */
async function table(browser: Browser, n: number): Promise<Table> {
  const tv = await newPlayer(browser, "TV", undefined, { viewport: { width: 1280, height: 800 }, isMobile: false, hasTouch: false });
  await tv.page.goto("/wordworks/screen");
  const code = (await tv.page.locator(".big-code").innerText()).trim();
  expect(code).toMatch(/^[A-Z0-9]{4}$/);

  const phones = await Promise.all(
    NAMES.slice(0, n).map(async (name) => {
      const p = await newPlayer(browser, name);
      await p.page.goto("/wordworks");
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

const tvMain = (t: Table): Locator => t.tv.page.locator("main.ww-tv");
const phoneMain = (p: Player): Locator => p.page.locator("main.ww");

/** Opens the main screen's host panel, if it is not open already. */
async function openHost(t: Table) {
  const panel = t.tv.page.locator(".ww-host");
  if (!(await panel.evaluate((d) => (d as HTMLDetailsElement).open))) {
    await panel.locator("summary").click();
  }
}

/** Presses Skip ahead on the main screen and waits for the phase to change. */
async function hostNext(t: Table) {
  await openHost(t);
  const clock = await tvMain(t).getAttribute("data-clock");
  await button(t.tv.page, "Skip ahead").click();
  await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock ?? "");
}

async function tvStage(t: Table, stage: string, timeout = 20_000) {
  await expect(tvMain(t)).toHaveAttribute("data-stage", stage, { timeout });
}

/** Waits for a phone to show that what it sent was taken, or for the phase to
 * have moved on already: once the last player is in, the phase moves on after
 * a short pause, and with ten browsers busy that pause can be over before
 * this looks. */
async function confirmed(p: Player, shown: Locator, stage: string) {
  await expect(shown.or(p.page.locator(`main.ww:not([data-stage="${stage}"])`))).toBeVisible();
}

/** One phone answers both its icebreakers, typing into the boxes and sending
 * each in turn. Its words say whose they are. */
async function warmUp(p: Player, i: number, round: number) {
  await expect(phoneMain(p)).toHaveAttribute("data-stage", "warmup");
  for (let k = 0; k < 2; k++) {
    const open = p.page.locator(".ww-icebreaker:not([data-sent]) textarea").first();
    await open.fill(`player${i} round${round} answer${k} has plenty of words`);
    await expect(p.page.locator(".ww-icebreaker:not([data-sent]) .ww-counter").first()).toHaveAttribute("data-ok", "true");
    await p.page.locator(".ww-icebreaker:not([data-sent])").first().getByRole("button", { name: "Send" }).click();
    await expect(p.page.locator(".ww-icebreaker[data-sent='true']").nth(k).or(p.page.locator("main.ww:not([data-stage='warmup'])"))).toBeVisible();
  }
  await confirmed(p, p.page.getByRole("heading", { name: "Both in. Thank you." }), "warmup");
}

/** One phone builds an answer from the first three tiles in its pool and a
 * helper word, and submits it. */
async function build(p: Player) {
  await expect(phoneMain(p)).toHaveAttribute("data-stage", "answer");
  const pool = p.page.locator(".ww-pool .ww-tile-wrap").first().locator(".ww-tile-button:not([disabled])");
  for (let k = 0; k < 3; k++) await pool.first().click();
  await p.page.locator(".ww-pool .ww-tile-button[data-kind='helper']").first().click();
  await expect(p.page.locator(".ww-strip .ww-tile-button")).toHaveCount(4);
  await expect(p.page.locator(".ww-preview")).not.toBeEmpty();
  await button(p.page, "Submit answer").click();
  await confirmed(p, p.page.getByRole("heading", { name: "Answer in" }), "answer");
}

/** One phone votes for the first answer on its ballot that is not its own.
 * Its own answer has no vote button. */
async function vote(p: Player) {
  await expect(phoneMain(p)).toHaveAttribute("data-stage", "vote");
  await expect(p.page.locator(".ww-ballot-row[data-own='true'] button")).toHaveCount(0);
  await p.page.locator(".ww-ballot-row[data-own='false']").first().getByRole("button", { name: /^Vote for/ }).click();
  await confirmed(p, p.page.getByRole("heading", { name: "Vote cast" }), "vote");
}

/** Plays one round from its intro to its standings. */
async function round(t: Table, n: number, prompts: number) {
  await tvStage(t, "intro");
  await hostNext(t);
  await Promise.all(t.phones.map((p, i) => warmUp(p, i, n)));
  // Everyone is in: the round moves on by itself, through the pool beat.
  await tvStage(t, "answer");

  for (let k = 0; k < prompts; k++) {
    await tvStage(t, "answer");
    await Promise.all(t.phones.map((p) => build(p)));
    await tvStage(t, "vote");
    await expect(t.tv.page.locator(".ww-tv-grid .ww-tv-card")).toHaveCount(t.phones.length);
    // The answers on the TV name nobody.
    const board = await t.tv.page.locator(".ww-tv-grid").innerText();
    for (const name of NAMES.slice(0, t.phones.length)) expect(board).not.toContain(name);
    await Promise.all(t.phones.map((p) => vote(p)));

    await tvStage(t, "results");
    await expect(t.tv.page.locator(".ww-tv-reveals .ww-reveal")).toHaveCount(t.phones.length);
    await expect(t.tv.page.locator(".ww-tv-reveals .ww-reveal[data-winner='true']").first()).toBeVisible();
    // Every phone sees its own answer marked, and can open the ledger.
    for (const p of t.phones) await expect(p.page.locator(".ww-reveal[data-mine='true']")).toHaveCount(1);
    await hostNext(t);
  }
  await tvStage(t, "standings");
  await expect(t.tv.page.locator(".ww-tv .ww-standing")).toHaveCount(t.phones.length);
  await hostNext(t);
}

/** The whole default game: three rounds of two prompts. */
async function wholeMatch(browser: Browser, n: number) {
  const t = await table(browser, n);
  await button(t.tv.page, "Start WordWorks").click();
  await expect(tvMain(t)).toBeVisible();
  for (const p of t.phones) await expect(phoneMain(p)).toBeVisible();

  for (let r = 1; r <= 3; r++) await round(t, r, 2);

  await tvStage(t, "final");
  await expect(t.tv.page.locator(".ww-final-title")).toHaveText(/gets the job!|tie/);
  await expect(t.tv.page.getByRole("heading", { name: "Best answers" })).toBeVisible();
  for (const p of t.phones) {
    await expect(phoneMain(p)).toHaveAttribute("data-stage", "final");
    await expect(p.page.locator(".ww-final .ww-standing")).toHaveCount(n);
  }

  // Only the host closes the results, and everyone goes back to the lobby.
  await expect(button(t.phones[0].page, "Back to the lobby")).toHaveCount(0);
  await button(t.tv.page, "Back to the lobby").click();
  await expect(t.tv.page.locator(".big-code")).toBeVisible();
  for (const p of t.phones) await expect(p.page.locator(".room-code-value")).toBeVisible();
}

test("a whole match with 3 players", async ({ browser }) => {
  test.setTimeout(400_000);
  await wholeMatch(browser, 3);
});

test("a whole match with 4 players", async ({ browser }) => {
  test.setTimeout(400_000);
  await wholeMatch(browser, 4);
});

test("a whole match with 6 players", async ({ browser }) => {
  test.setTimeout(600_000);
  await wholeMatch(browser, 6);
});

test("a whole match with 10 players", async ({ browser }) => {
  test.setTimeout(900_000);
  await wholeMatch(browser, 10);
});

/** Starts a 3-player match and plays it up to the first prompt's answer. */
async function toFirstAnswer(browser: Browser): Promise<Table> {
  const t = await table(browser, 3);
  await button(t.tv.page, "Start WordWorks").click();
  await tvStage(t, "intro");
  await hostNext(t);
  await Promise.all(t.phones.map((p, i) => warmUp(p, i, 1)));
  await tvStage(t, "answer");
  return t;
}

test("the answer editor moves and removes tiles, and a reload keeps the draft", async ({ browser }) => {
  const t = await toFirstAnswer(browser);
  const ana = t.phones[0];
  await expect(phoneMain(ana)).toHaveAttribute("data-stage", "answer");
  const pool = ana.page.locator(".ww-pool .ww-tile-wrap").first().locator(".ww-tile-button:not([disabled])");
  const strip = ana.page.locator(".ww-strip .ww-tile-button");
  for (let k = 0; k < 3; k++) await pool.first().click();
  const words = await strip.allInnerTexts();

  // Pick the first tile up and move it to the end.
  await strip.first().click();
  await expect(strip.first()).toHaveAttribute("aria-pressed", "true");
  await button(ana.page, "Move right").click();
  await button(ana.page, "Move right").click();
  await expect(strip).toHaveText([words[1], words[2], words[0]]);
  // Remove it again.
  await button(ana.page, "Remove").click();
  await expect(strip).toHaveText([words[1], words[2]]);
  // Sort leaves the answer alone.
  await button(ana.page, "Sort A–Z").click();
  await expect(strip).toHaveText([words[1], words[2]]);

  // A reload brings the draft back from the server.
  await ana.page.reload();
  await expect(phoneMain(ana)).toHaveAttribute("data-stage", "answer");
  await expect(ana.page.locator(".ww-strip .ww-tile-button")).toHaveText([words[1], words[2]]);
  await button(ana.page, "Submit answer").click();
  await expect(ana.page.getByRole("heading", { name: "Answer in" })).toBeVisible();
  await expect(t.tv.page.locator(".ww-tv-badge", { hasText: "Ana" })).toHaveAttribute("data-done", "true");
});

test("the host can pause, resume and restart the round", async ({ browser }) => {
  const t = await toFirstAnswer(browser);
  const ben = t.phones[1];
  await openHost(t);
  await button(t.tv.page, "Pause").click();
  await expect(t.tv.page.locator(".ww-tv-paused")).toBeVisible();
  await expect(ben.page.locator(".ww-paused")).toContainText("Paused");
  // Nothing can be submitted while the clock is stopped.
  const pool = ben.page.locator(".ww-pool .ww-tile-wrap").first().locator(".ww-tile-button:not([disabled])");
  await pool.first().click();
  await pool.first().click();
  await expect(button(ben.page, "Submit answer")).toBeDisabled();

  await button(t.tv.page, "Resume").click();
  await expect(t.tv.page.locator(".ww-tv-paused")).toHaveCount(0);
  await expect(ben.page.locator(".ww-paused")).toHaveCount(0);
  await expect(button(ben.page, "Submit answer")).toBeEnabled();
  // The draft survived the pause.
  await expect(ben.page.locator(".ww-strip .ww-tile-button")).toHaveCount(2);

  // Restart takes two taps, and starts the round over.
  await button(t.tv.page, "Restart round").click();
  await button(t.tv.page, "Tap again to restart").click();
  await tvStage(t, "intro");
  await expect(t.tv.page.getByText("The host restarted this round.")).toBeVisible();
  await expect(phoneMain(ben)).toHaveAttribute("data-stage", "intro");
});
