import { expect, test, type Browser, type Locator, type Page } from "@playwright/test";
import { newPlayer, type Player } from "./support/table";

// Last Call against the real server: a main screen hosting, phones playing,
// every phone a separate browser context. Nothing is mocked.
//
// What happens in a match is random (which challenge, who is right), so the
// phones are not scripted: each looks at its screen and does whatever it is
// being asked to do, as a player would.
//
// Videos are off: eight recordings at once slow the machine more than the game
// does.
test.use({ video: "off" });

const button = (page: Page, name: string | RegExp) => page.getByRole("button", { name });

interface Table {
  tv: Player;
  phones: Player[];
}

const NAMES = ["Ana", "Ben", "Cleo", "Dev", "Eli", "Fay", "Gus", "Hana"];
const CHALLENGES = [
  "Poisoned Glass",
  "Memory Vault",
  "Word Scramble",
  "Quick Sums",
  "Worst Sketch",
  "Greed Test",
  "Trust or Betray",
  "Worst Answer",
];

/** Opens the main screen, reads its code, and joins n phones to it. */
async function table(browser: Browser, n: number): Promise<Table> {
  const tv = await newPlayer(browser, "TV", undefined, { viewport: { width: 1280, height: 720 }, isMobile: false, hasTouch: false });
  await tv.page.goto("/lastcall/screen");
  const code = (await tv.page.locator(".big-code").innerText()).trim();
  const phones = await Promise.all(
    NAMES.slice(0, n).map(async (name) => {
      const p = await newPlayer(browser, name);
      await p.page.goto("/lastcall");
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

const tvMain = (t: Table): Locator => t.tv.page.locator("main.lc-tv");
const phoneMain = (p: Player): Locator => p.page.locator("main.lc");
const stageOf = async (t: Table) => (await tvMain(t).getAttribute("data-stage")) ?? "";

async function tvStage(t: Table, stage: string) {
  await expect(tvMain(t)).toHaveAttribute("data-stage", stage, { timeout: 20_000 });
}

async function openHost(t: Table) {
  const panel = t.tv.page.locator(".lc-host");
  if (!(await panel.evaluate((d) => (d as HTMLDetailsElement).open))) await panel.locator("summary").click();
}

/** Presses Skip ahead, unless the phase has moved on from `clock` by itself,
 * and waits until it has. */
async function skipPast(t: Table, clock: string) {
  await openHost(t);
  if ((await tvMain(t).getAttribute("data-clock")) === clock) await button(t.tv.page, "Skip ahead").click();
  await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock);
}

/** Leaves only one challenge on in the main screen's setup. */
async function onlyChallenge(t: Table, name: string) {
  await t.tv.page.locator(".lc-setup-more > summary").click();
  for (const other of CHALLENGES.filter((c) => c !== name)) {
    await t.tv.page.locator(".lc-setup-more .choice", { hasText: other }).locator(".choice-option", { hasText: "Off" }).click();
  }
}

/** One phone does what its screen asks, if it asks anything. i makes the
 * players differ: four of them give four different answers, so some are always
 * wrong. */
async function act(p: Player, i: number) {
  const { page } = p;
  const has = async (selector: string) => (await page.locator(selector).count()) > 0;
  const submit = () => page.locator(".dock .primary").click();

  if (await has(".lc-answer")) await page.locator(".lc-answer").nth(i % 4).click();
  else if (await has(".lc-option[aria-pressed]")) {
    await page.locator(".lc-option").nth(i % 2).click();
    await submit();
  } else if (await has("button.lc-glass")) {
    const glasses = page.locator("button.lc-glass");
    await glasses.nth(i % (await glasses.count())).click();
  } else if (await has("button.lc-tile")) {
    for (let k = 0; k <= i; k++) await page.locator("button.lc-tile").nth(k).click();
    await submit();
  } else if (await has("button.lc-letter")) {
    for (let k = 0; k < 3; k++) await page.locator("button.lc-letter:enabled").first().click();
    await submit();
  } else if (await has(".lc-sum-text")) await doSums(page, i + 1);
  else if (await has(".lc-pad")) {
    await draw(page, i);
    await submit();
  } else if (await has(".lc-form")) {
    await page.locator(".lc-form input").fill(`Worst idea number ${i}`);
    await button(page, "Send answer").click();
  } else if (await has(".lc-amount")) {
    for (let k = 0; k < i; k++) await button(page, "More").click();
    await submit();
  } else if (await has(".lc-big")) await page.locator(".lc-big").nth(i === 0 ? 0 : 1).click();
  else if (await has(".lc-entry button")) await page.locator(".lc-entry button").first().click();
  else if (await has("button.lc-bet")) await page.locator("button.lc-bet").first().click();
}

/** Works out n sums and taps the answers. */
async function doSums(page: Page, n: number) {
  for (let k = 0; k < n; k++) {
    const text = await page.locator(".lc-sum-text").innerText();
    const [, a, op, b] = text.match(/(\d+)\s*(\D)\s*(\d+)/)!;
    const answer = op === "+" ? Number(a) + Number(b) : op === "×" ? Number(a) * Number(b) : Number(a) - Number(b);
    await page.locator(".lc-choice").getByText(String(answer), { exact: true }).click();
    await expect(page.locator(".lc-lead", { hasText: `${k + 1} right` })).toBeVisible();
  }
}

/** A zigzag, with real pointer events. */
async function draw(page: Page, i: number) {
  const box = (await page.locator(".lc-pad").boundingBox())!;
  const at = (x: number, y: number): [number, number] => [box.x + box.width * x, box.y + box.height * y];
  await page.mouse.move(...at(0.2, 0.2 + i * 0.05));
  await page.mouse.down();
  for (const [x, y] of [[0.8, 0.4], [0.2, 0.6], [0.8, 0.8]]) await page.mouse.move(...at(x, y), { steps: 5 });
  await page.mouse.up();
}

/** Everyone does what the phase asks. A phone whose phase ends under it, as
 * the last one in closes it for all, has nothing left to do. */
async function everyoneActs(t: Table, clock: string) {
  await Promise.all(
    t.phones.map(async (p, i) => {
      await expect(phoneMain(p)).toHaveAttribute("data-clock", clock, { timeout: 5_000 }).catch(() => {});
      try {
        await act(p, i);
      } catch (err) {
        if ((await phoneMain(p).getAttribute("data-clock")) === clock) throw err;
      }
    }),
  );
}

/** Plays phase after phase until the main screen reaches `stage`. Returns the
 * phases passed through. */
async function playUntil(t: Table, stage: string): Promise<string[]> {
  const seen: string[] = [];
  for (let k = 0; k < 250; k++) {
    const now = await stageOf(t);
    if (now === stage) return seen;
    seen.push(now);
    const clock = (await tvMain(t).getAttribute("data-clock")) ?? "";
    if (["question", "floor", "escape"].includes(now)) {
      await everyoneActs(t, clock);
      // With everyone in, the phase ends by itself a moment later. Pressing Skip
      // ahead in that moment would skip the next phase instead, so wait for it.
      // Sums run to the clock, and are skipped after this.
      await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock, { timeout: 4_000 }).catch(() => {});
    }
    await skipPast(t, clock);
  }
  throw new Error(`never reached ${stage}: ${seen.join(" ")}`);
}

async function wholeMatch(browser: Browser, n: number) {
  const t = await table(browser, n);
  await button(t.tv.page, "Start Last Call").click();
  await tvStage(t, "intro");
  for (const p of t.phones) await expect(phoneMain(p)).toBeVisible();

  const seen = await playUntil(t, "over");
  expect(seen).toContain("floorReveal");
  expect(seen).toContain("escapeResults");
  await expect(t.tv.page.locator(".lc-tv-title")).toHaveText(/gets out|got the furthest/);
  for (const p of t.phones) {
    await expect(phoneMain(p)).toHaveAttribute("data-stage", "over");
    await expect(p.page.locator(".lc-standing")).toHaveCount(n);
  }

  // Only the host closes the results, and everyone goes back to the lobby.
  await expect(button(t.phones[0].page, "Back to lobby")).toHaveCount(0);
  await button(t.tv.page, "Back to lobby").click();
  await expect(t.tv.page.locator(".big-code")).toBeVisible();
  for (const p of t.phones) await expect(p.page.locator(".room-code-value")).toBeVisible();
}

for (const n of [3, 5, 8]) {
  test(`a whole match with ${n} players`, async ({ browser }) => {
    test.setTimeout(600_000);
    await wholeMatch(browser, n);
  });
}

for (const name of CHALLENGES) {
  test(`the Killing Floor: ${name}`, async ({ browser }) => {
    test.setTimeout(150_000);
    const t = await table(browser, 4);
    await onlyChallenge(t, name);
    await button(t.tv.page, "Start Last Call").click();
    await playUntil(t, "floorIntro");
    await expect(t.tv.page.locator(".lc-tv-title")).toHaveText(name);
    const atRisk = await t.tv.page.locator(".lc-faces li").count();
    await playUntil(t, "floorReveal");

    // Everyone who went down is accounted for, and each phone agrees with the
    // main screen about what became of them.
    await expect(t.tv.page.locator(".lc-result")).toHaveCount(atRisk);
    for (const p of t.phones) {
      const card = p.page.locator(".lc-result[data-self='true']");
      if ((await card.count()) === 0) continue;
      const died = (await card.getAttribute("data-died")) === "true";
      await expect(p.page.locator("h1")).toHaveText(died ? "You died." : "You lived.");
      await expect(p.page.locator(".lc-me")).toHaveAttribute("data-life", died ? "ghost" : "alive");
    }
  });
}

test("a reload mid-question keeps the answer, and the host can pause", async ({ browser }) => {
  const t = await table(browser, 3);
  const [ana, ben] = t.phones;
  await button(t.tv.page, "Start Last Call").click();
  await playUntil(t, "question");

  await expect(phoneMain(ana)).toHaveAttribute("data-stage", "question");
  const answer = await ana.page.locator(".lc-answer").nth(1).innerText();
  await ana.page.locator(".lc-answer").nth(1).click();
  await expect(ana.page.locator(".lc-mine")).toHaveText(answer);
  await ana.page.reload();
  await expect(ana.page.locator(".lc-mine")).toHaveText(answer);

  await openHost(t);
  await button(t.tv.page, "Pause").click();
  await expect(ben.page.locator(".lc-paused")).toBeVisible();
  await expect(ben.page.locator(".lc-answer").first()).toBeDisabled();
  await button(t.tv.page, "Resume").click();
  await ben.page.locator(".lc-answer").first().click();
  await expect(ben.page.locator(".lc-mine")).toBeVisible();
});

test("a phone can host with no main screen", async ({ browser }) => {
  const [ana, ...rest] = await Promise.all(NAMES.slice(0, 3).map((name) => newPlayer(browser, name)));
  await ana.page.goto("/lastcall");
  await button(ana.page, "Create a room").click();
  const code = await ana.page.locator(".room-code-value").innerText();
  for (const p of rest) {
    await p.page.goto("/lastcall");
    await p.page.getByLabel("Room code").fill(code);
    await button(p.page, "Join").click();
    await expect(p.page.locator(".room-code-value")).toHaveText(code);
  }
  await button(ana.page, "Start Last Call").click();
  await expect(phoneMain(ana)).toHaveAttribute("data-stage", "intro");
  await ana.page.locator(".lc-host summary").click();
  await button(ana.page, "Skip ahead").click();
  for (const p of [ana, ...rest]) await expect(p.page.locator(".lc-answer")).toHaveCount(4);
  await button(ana.page, "End the match").click();
  await button(ana.page, "Tap again to end it").click();
  for (const p of [ana, ...rest]) await expect(p.page.getByText("The show was stopped early.")).toBeVisible();
});
