import { expect, test, type Browser, type Locator, type Page } from "@playwright/test";
import { newPlayer, type Player } from "./support/table";

// Internet Meltdown against the real server: a main screen hosting, phones
// playing, every phone a separate browser context. Nothing is mocked: phones
// type real answers and twists into the boxes on screen, pick pictures and
// vote on the posts the server shows them.
//
// The spec asks for whole games at 3, 4, 8 and 12 players. Videos are off: a
// dozen recordings at once slow the machine more than the game does.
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
  await tv.page.goto("/meltdown/screen");
  const code = (await tv.page.locator(".big-code").innerText()).trim();
  expect(code).toMatch(/^[A-Z0-9]{4}$/);

  const phones = await Promise.all(
    NAMES.slice(0, n).map(async (name) => {
      const p = await newPlayer(browser, name);
      await p.page.goto("/meltdown");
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

const tvMain = (t: Table): Locator => t.tv.page.locator("main.md-tv");
const phoneMain = (p: Player): Locator => p.page.locator("main.md");

/** Presses Next in the main screen's host panel and waits for the phase to
 * change. */
async function hostNext(t: Table) {
  const panel = t.tv.page.locator(".md-host");
  if (!(await panel.evaluate((d) => (d as HTMLDetailsElement).open))) {
    await panel.locator("summary").click();
  }
  const clock = await tvMain(t).getAttribute("data-clock");
  await button(t.tv.page, "Next").click();
  await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock ?? "");
}

async function tvStage(t: Table, stage: string, timeout = 20_000) {
  await expect(tvMain(t)).toHaveAttribute("data-stage", stage, { timeout });
}

/** Waits for a phone to show that what it sent was taken, or for the phase to
 * have moved on already: once the last player is in, the round moves on after
 * a short pause, and with twelve browsers busy that pause can be over before
 * this looks. */
async function confirmed(p: Player, shown: Locator, stage: string) {
  await expect(shown.or(p.page.locator(`main.md:not([data-stage="${stage}"])`))).toBeVisible();
}

/** One phone answers its question. */
async function answer(p: Player, i: number, round: number) {
  await expect(phoneMain(p)).toHaveAttribute("data-stage", "answer");
  await p.page.getByLabel("Your answer").fill(`answer number ${i} in round ${round}`);
  await button(p.page, "Lock it in").click();
  await confirmed(p, p.page.getByRole("heading", { name: "Locked in" }), "answer");
}

/** One phone picks a picture. */
async function pick(p: Player, i: number) {
  await expect(phoneMain(p)).toHaveAttribute("data-stage", "pick");
  await button(p.page, "This one").nth(i % 2).click();
  await confirmed(p, p.page.getByRole("heading", { name: "Picked" }), "pick");
}

/** One phone twists what it was handed, checking it was not its own. */
async function twist(p: Player, i: number, round: number) {
  await expect(phoneMain(p)).toHaveAttribute("data-stage", "twist");
  await expect(p.page.locator(".md-preview")).not.toContainText(`answer number ${i} in round ${round}`);
  const box = p.page.getByLabel("Your twist");
  await box.fill(`twist ${i}`);
  // The live preview shows the post as it will look.
  await expect(p.page.locator(".md-preview")).toContainText(`twist ${i}`);
  await button(p.page, "Post it").click();
  await confirmed(p, p.page.getByText("Posted", { exact: true }), "twist");
}

/** One phone votes: for the first post on its ballot that is not its own. Its
 * own post has no vote button. */
async function vote(p: Player) {
  await expect(phoneMain(p)).toHaveAttribute("data-stage", "vote");
  await expect(p.page.locator(".md-ballot-row[data-own='true'] button")).toHaveCount(0);
  await p.page.locator(".md-ballot-row[data-own='false']").first().getByRole("button", { name: /^Vote for/ }).click();
  await confirmed(p, p.page.getByRole("heading", { name: "Vote cast" }), "vote");
}

/** Plays one round from its intro to its leaderboard. */
async function round(t: Table, n: number, picture: boolean) {
  await tvStage(t, "intro");
  if (picture) await expect(t.tv.page.getByRole("heading", { name: "The Final Upload" })).toBeVisible();
  await hostNext(t);

  if (picture) await Promise.all(t.phones.map((p, i) => pick(p, i)));
  else await Promise.all(t.phones.map((p, i) => answer(p, i, n)));
  // Everyone is in: the round moves on by itself, through the shuffle.
  await tvStage(t, "twist");
  await Promise.all(t.phones.map((p, i) => twist(p, i, n)));

  await tvStage(t, "vote");
  await expect(t.tv.page.locator(".md-tv-grid .md-post")).toHaveCount(t.phones.length);
  // The posts on the TV name nobody.
  const board = await t.tv.page.locator(".md-tv-grid").innerText();
  for (const name of NAMES.slice(0, t.phones.length)) expect(board).not.toContain(name);
  await Promise.all(t.phones.map((p) => vote(p)));

  await tvStage(t, "results");
  await expect(t.tv.page.locator(".md-tv-reveals .md-reveal")).toHaveCount(t.phones.length);
  await expect(t.tv.page.locator(".md-tv-reveals .md-reveal[data-best='true']").first()).toBeVisible();
  if (picture) await expect(t.tv.page.locator(".md-tv-double").first()).toBeVisible();
  await hostNext(t);
  await tvStage(t, "standings");
  await expect(t.tv.page.locator(".md-tv .md-standing")).toHaveCount(t.phones.length);
  await hostNext(t);
}

/** The whole default game: three text rounds and the picture round. */
async function wholeMatch(browser: Browser, n: number) {
  const t = await table(browser, n);
  await button(t.tv.page, "Start Internet Meltdown").click();
  await expect(tvMain(t)).toBeVisible();
  for (const p of t.phones) await expect(phoneMain(p)).toBeVisible();

  for (let r = 1; r <= 4; r++) await round(t, r, r === 4);

  await tvStage(t, "final");
  await expect(t.tv.page.locator(".md-final-title")).toHaveText(/wins!|tie/);
  await expect(t.tv.page.getByRole("heading", { name: "Best Burn of the game" })).toBeVisible();
  for (const p of t.phones) {
    await expect(phoneMain(p)).toHaveAttribute("data-stage", "final");
    await expect(p.page.locator(".md-final .md-standing")).toHaveCount(n);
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

test("a phone that reloads mid-twist keeps its task and can still post", async ({ browser }) => {
  const t = await table(browser, 3);
  await button(t.tv.page, "Start Internet Meltdown").click();
  await tvStage(t, "intro");
  await hostNext(t);
  await Promise.all(t.phones.map((p, i) => answer(p, i, 1)));
  await tvStage(t, "twist");

  const ana = t.phones[0];
  const before = await ana.page.locator(".md-preview .md-words, .md-preview .md-social-text, .md-preview p").first().innerText();
  await ana.page.reload();
  await expect(phoneMain(ana)).toHaveAttribute("data-stage", "twist");
  await expect(ana.page.locator(".md-preview")).toContainText(before);
  await twist(ana, 0, 1);
  await expect(t.tv.page.locator(".md-buddy", { hasText: "Ana" })).toHaveAttribute("data-done", "true");
});
