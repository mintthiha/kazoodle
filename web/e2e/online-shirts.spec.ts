import { expect, test, type Browser, type Locator, type Page } from "@playwright/test";
import { newPlayer, type Player } from "./support/table";

// Shirt Showdown against the real server: a main screen hosting, phones
// playing, every phone a separate browser context. Nothing is mocked: phones
// draw with real pointer strokes on the canvas, type real slogans, design from
// the hand the server dealt them and vote on the battle the server shows.
//
// The spec asks for the whole game at 3, 8 and 12 players. Videos are off for
// these: thirteen recordings at once would slow the machine more than the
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
  await tv.page.goto("/shirts/screen");
  const code = (await tv.page.locator(".big-code").innerText()).trim();
  expect(code).toMatch(/^[A-Z0-9]{4}$/);

  const phones = await Promise.all(
    NAMES.slice(0, n).map(async (name) => {
      const p = await newPlayer(browser, name);
      await p.page.goto("/shirts");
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

const tvMain = (t: Table): Locator => t.tv.page.locator("main.ss-tv");
const phoneMain = (p: Player): Locator => p.page.locator("main.ss");

/** The main screen's host panel, opened once; it stays open across phases. */
async function hostNext(t: Table) {
  const panel = t.tv.page.locator(".ss-host");
  if (!(await panel.evaluate((d) => (d as HTMLDetailsElement).open))) {
    await panel.locator("summary").click();
  }
  const clock = await tvMain(t).getAttribute("data-clock");
  await button(t.tv.page, "Next").click();
  await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock ?? "");
}

/** Waits until the main screen shows this stage. */
async function tvStage(t: Table, stage: string, timeout = 20_000) {
  await expect(tvMain(t)).toHaveAttribute("data-stage", stage, { timeout });
}

/** A real stroke on the pad: press, drag through a zigzag, lift. `seed` varies
 * the shape so no two drawings are the same. */
async function scribble(page: Page, seed: number) {
  const pad = page.locator(".ss-pad-canvas");
  await pad.scrollIntoViewIfNeeded();
  const box = (await pad.boundingBox())!;
  const at = (fx: number, fy: number) => [box.x + box.width * fx, box.y + box.height * fy] as const;
  await page.mouse.move(...at(0.2, 0.2 + (seed % 5) * 0.1));
  await page.mouse.down();
  for (let i = 1; i <= 8; i++) {
    await page.mouse.move(...at(0.2 + i * 0.08, i % 2 ? 0.7 : 0.3), { steps: 3 });
  }
  await page.mouse.up();
}

/** One phone hands in every drawing the round asks for. */
async function drawAll(p: Player, round: number) {
  for (let i = 0; ; i++) {
    const heading = p.page.getByRole("heading", { name: "Drawings in!" });
    if (await heading.isVisible()) return;
    const progress = await p.page.getByText(/^Drawing \d of \d$/).innerText();
    await scribble(p.page, round * 10 + i);
    await p.page.getByRole("button", { name: /^Done/ }).click();
    // The server accepting it moves the pad on to the next, or to "all in".
    await expect(p.page.getByText(progress, { exact: true })).toBeHidden();
  }
}

/** One phone writes the round's minimum of slogans and says it is done. */
async function writeAll(p: Player) {
  const needed = await p.page.getByText(/at least \d+ needed/).innerText();
  const min = Number(/at least (\d+)/.exec(needed)![1]);
  for (let i = 1; i <= min; i++) {
    await p.page.getByLabel(`Slogan ${i}`).fill(`${p.name} slogan ${i}`);
    await button(p.page, "Add slogan").click();
    await expect(p.page.getByRole("listitem").filter({ hasText: `${p.name} slogan ${i}` })).toBeVisible();
  }
  await button(p.page, "I’m done").click();
  await expect(p.page.getByRole("heading", { name: "Slogans in!" })).toBeVisible();
}

/** One phone designs its shirt: a layout, a shirt colour, the second slogan
 * dealt, a drag of the drawing, and print. */
async function design(p: Player, i: number) {
  await expect(p.page.getByRole("heading", { name: "Design your shirt" })).toBeVisible();
  await button(p.page, ["Classic", "Headline", "Overlay", "Pocket"][i % 4]).click();
  await p.page.getByRole("radio", { name: ["Navy", "Red", "Sky blue", "Gold"][i % 4] }).first().click();
  const slogans = p.page.locator(".ss-slogan-pick");
  if ((await slogans.count()) > 1) await slogans.nth(1).click();
  const area = (await p.page.locator(".ss-shirt-hero .ss-print").boundingBox())!;
  await p.page.mouse.click(area.x + area.width * 0.4, area.y + area.height * 0.45);
  await button(p.page, "Print it").click();
  await expect(p.page.getByRole("heading", { name: "Printed!" })).toBeVisible();
}

/** Plays one creation round, every phone at once, from the round's intro to
 * the lineup. */
async function createRound(t: Table, round: number) {
  await tvStage(t, "intro");
  await hostNext(t);
  await tvStage(t, "draw");
  await Promise.all(t.phones.map((p) => drawAll(p, round)));
  // Everyone is in, so the phase ends itself after a short pause.
  await tvStage(t, "slogans");
  // The main screen only ever says who is done, never what anyone drew.
  for (const p of t.phones) await expect(phoneMain(p)).toHaveAttribute("data-stage", "slogans");
  await Promise.all(t.phones.map((p) => writeAll(p)));
  await tvStage(t, "design");
  await Promise.all(t.phones.map((p, i) => design(p, i + round)));
  await tvStage(t, "gallery");
  await expect(t.tv.page.locator(".ss-tv-shirts .ss-shirt")).toHaveCount(t.phones.length);
}

/** Plays a showdown from its lineup to its winner. vote picks, for each phone,
 * which side it votes for in a battle. Returns the round winner's slogan. */
async function showdown(t: Table, vote: (phone: number, battle: number, rematch: boolean) => "champion" | "challenger") {
  await hostNext(t); // lineup → battle 1
  for (let battle = 0; battle < 50; battle++) {
    await expect(tvMain(t)).toHaveAttribute("data-stage", /^(battle|roundWinner)$/);
    if ((await tvMain(t).getAttribute("data-stage")) === "roundWinner") break;
    const rematch = (await t.tv.page.getByRole("heading", { name: "Tied! Rematch" }).count()) > 0;
    const clock = await tvMain(t).getAttribute("data-clock");

    await Promise.all(
      t.phones.map(async (p, i) => {
        const side = vote(i, battle, rematch) === "champion" ? 0 : 1;
        await phoneMain(p).locator(".ss-side").nth(side).getByRole("button", { name: "Vote for this one" }).click();
        await expect(p.page.getByText("Your vote")).toBeVisible();
      }),
    );
    // Everyone voted, so the battle ends itself.
    await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock ?? "", { timeout: 10_000 });
    await tvStage(t, "battleResult");
    await hostNext(t);
  }
  await tvStage(t, "roundWinner");
  return (await t.tv.page.locator(".ss-tv-crown .ss-slogan").textContent()) ?? "";
}

const championAlways = () => "champion" as const;

/** The whole game: two creation rounds and the final, at one table size. */
async function wholeMatch(browser: Browser, n: number, opts: { tieFirstBattle?: boolean } = {}) {
  const t = await table(browser, n);
  await expect(t.tv.page.locator(".setup-readout, .choice")).toContainText("Full (2 rounds + final)");
  await button(t.tv.page, "Start Shirt Showdown").click();
  await expect(tvMain(t)).toBeVisible();
  for (const p of t.phones) await expect(phoneMain(p)).toBeVisible();

  // Round 1. With tieFirstBattle, the first battle splits the room down the
  // middle, which must call a rematch; the rematch then goes to the champion.
  await createRound(t, 1);
  const r1 = await showdown(t, (phone, battle, rematch) => {
    if (opts.tieFirstBattle && battle === 0 && !rematch) return phone % 2 === 0 ? "champion" : "challenger";
    return "champion";
  });
  // The champion won every battle, so it is on a streak of n-1.
  await expect(t.tv.page.getByText(`Won ${n - 1} battles`)).toBeVisible();
  await hostNext(t);

  await createRound(t, 2);
  const r2 = await showdown(t, championAlways);
  await hostNext(t);

  // The final: round 1's winner on stage, round 2's challenging. Everyone
  // votes for the challenger, so round 2's shirt is the champion.
  await tvStage(t, "intro");
  await expect(t.tv.page.getByRole("heading", { name: "The final" })).toBeVisible();
  await hostNext(t);
  await tvStage(t, "gallery");
  await expect(t.tv.page.locator(".ss-tv-shirts .ss-shirt")).toHaveCount(2);
  const champ = await showdown(t, () => "challenger");
  expect(champ).toBe(r2);
  expect(champ).not.toBe(r1);
  await expect(t.tv.page.getByRole("heading", { name: "Champion!" })).toBeVisible();
  await hostNext(t);

  // The final screen, the same everywhere: the champion, the best streak, and
  // all 2n shirts with who made them.
  await tvStage(t, "final");
  await expect(t.tv.page.locator(".ss-tv-finale-champ .ss-slogan")).toHaveText(champ);
  await expect(t.tv.page.getByText(`Longest streak: ${n - 1} wins in a row`)).toBeVisible();
  await expect(t.tv.page.locator(".ss-tv-finale .ss-shirt")).toHaveCount(2 * n);
  for (const p of t.phones) {
    await expect(phoneMain(p)).toHaveAttribute("data-stage", "final");
    await expect(p.page.locator(".ss-champion .ss-slogan")).toHaveText(champ);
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

test("a whole match with 8 players, with a tied battle and its rematch", async ({ browser }) => {
  test.setTimeout(600_000);
  await wholeMatch(browser, 8, { tieFirstBattle: true });
});

test("a whole match with 12 players", async ({ browser }) => {
  test.setTimeout(900_000);
  await wholeMatch(browser, 12);
});

test("a phone that reloads mid-drawing keeps its drawing and its place", async ({ browser }) => {
  const t = await table(browser, 3);
  await button(t.tv.page, "Start Shirt Showdown").click();
  await tvStage(t, "intro");
  await hostNext(t);
  const ana = t.phones[0];

  // Ana hands in one drawing and starts the second.
  await scribble(ana.page, 1);
  await button(ana.page, "Done, next drawing").click();
  await expect(ana.page.getByText("Drawing 2 of 3")).toBeVisible();
  await scribble(ana.page, 2);
  const points = await ana.page.getByTestId("pad-points").innerText();
  expect(Number(points)).toBeGreaterThan(0);

  await ana.page.reload();

  // Back in the same game, on the same drawing, with the half-finished one
  // restored, and the main screen still counting her first drawing.
  await expect(ana.page.getByText("Drawing 2 of 3")).toBeVisible();
  await expect(ana.page.getByTestId("pad-points")).toHaveText(points);
  await expect(t.tv.page.locator(".ss-tv-bulb", { hasText: "Ana" }).locator(".ss-tv-bulb-state")).toHaveText("1/3");

  // The restored drawing is the pad's starting point, so there is nothing to
  // undo yet. Clearing it is a step of its own, and undo brings it back.
  await expect(button(ana.page, "Undo")).toBeDisabled();
  await button(ana.page, "Clear").click();
  await expect(ana.page.getByTestId("pad-points")).toHaveText("0");
  await expect(button(ana.page, "Done, next drawing")).toBeDisabled();
  await button(ana.page, "Undo").click();
  await expect(ana.page.getByTestId("pad-points")).toHaveText(points);
  await button(ana.page, "Done, next drawing").click();
  await expect(ana.page.getByText("Drawing 3 of 3")).toBeVisible();
});
