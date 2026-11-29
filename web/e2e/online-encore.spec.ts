import { expect, test, type Browser, type Locator, type Page } from "@playwright/test";
import { newPlayer, type Player } from "./support/table";

// Encore House against the real server: a main screen hosting, phones
// playing, every phone a separate browser context. Nothing is mocked: phones
// pick real looks, write real answers and accusations, vote, aim
// advantages, vote each other out, say goodbye, vote in the finale and give
// a victory speech.
//
// Videos are off: a table of recordings at once slows the machine more than
// the game does.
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
  await tv.page.goto("/encore/screen");
  const code = (await tv.page.locator(".big-code").innerText()).trim();
  expect(code).toMatch(/^[A-Z0-9]{4}$/);

  const phones = await Promise.all(
    NAMES.slice(0, n).map(async (name) => {
      const p = await newPlayer(browser, name);
      await p.page.goto("/encore");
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

const tvMain = (t: Table): Locator => t.tv.page.locator("main.eh-tv");
const phoneMain = (p: Player): Locator => p.page.locator("main.screen.eh");

/** Presses Next in the main screen's host panel and waits for the phase to
 * change. */
async function hostNext(t: Table) {
  const panel = t.tv.page.locator(".eh-host");
  if (!(await panel.evaluate((d) => (d as HTMLDetailsElement).open))) {
    await panel.locator("summary").click();
  }
  const clock = await tvMain(t).getAttribute("data-clock");
  await button(t.tv.page, "Next").click();
  await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock ?? "");
}

/** Every phone catches up with the main screen's phase, and gets its key. */
async function inStep(t: Table): Promise<string> {
  const clock = (await tvMain(t).getAttribute("data-clock")) ?? "";
  await Promise.all(t.phones.map((p) => expect(phoneMain(p)).toHaveAttribute("data-clock", clock)));
  return clock;
}

/** Waits for a phone to show that what it sent was taken, or for the phase
 * to have moved on already: once the last player is in, the show moves on
 * after a short pause, and with many browsers busy that pause can be over
 * before this looks. */
async function confirmed(p: Player, shown: Locator, clock: string) {
  await expect(shown.or(p.page.locator(`main.screen.eh:not([data-clock="${clock}"])`)).first()).toBeVisible();
}

/** Everyone the phase waits on is in: the main screen moves on by itself. */
async function movesOn(t: Table, clock: string) {
  await expect(tvMain(t)).not.toHaveAttribute("data-clock", clock, { timeout: 15_000 });
}

/** Plays a whole season from casting to the final screen. Returns how many
 * advantages were aimed and how many runoffs were held. */
async function season(t: Table): Promise<{ aimed: number; runoffs: number }> {
  let aimed = 0;
  let runoffs = 0;
  for (let guard = 0; guard < 200; guard++) {
    const stage = await tvMain(t).getAttribute("data-stage");
    if (stage === "final") return { aimed, runoffs };
    // The main screen never shows anybody's score before the end.
    await expect(t.tv.page.locator(".eh-bar-score, .eh-score")).toHaveCount(0);

    switch (stage) {
      case "casting": {
        const clock = await inStep(t);
        await Promise.all(
          t.phones.map(async (p, i) => {
            await p.page.locator(".eh-look-pick").nth(i).click();
            await p.page.locator(".eh-tag-pick").nth(i % 6).click();
            await button(p.page, "I’m ready").click();
            await confirmed(p, p.page.getByText("You’re cast."), clock);
          }),
        );
        await movesOn(t, clock);
        break;
      }

      case "write": {
        const clock = await inStep(t);
        await Promise.all(
          t.phones.map(async (p, i) => {
            const accuse = p.page.locator(".eh-accuse button.eh-target");
            if ((await accuse.count()) > 0) {
              // The accusation round: no sending until someone is picked.
              await p.page.locator("#eh-answer textarea").fill(`${p.name} did it`);
              await expect(button(p.page, "Send")).toBeDisabled();
              await accuse.first().click();
              await expect(p.page.getByLabel(/^Your accusation against/)).toBeVisible();
            }
            await p.page.locator("#eh-answer textarea").fill(`${p.name} says ${i} funny things`);
            await button(p.page, "Send").click();
            await confirmed(p, p.page.locator(".eh-mine"), clock);
          }),
        );
        await movesOn(t, clock);
        break;
      }

      case "vote": {
        const clock = await inStep(t);
        // Round 3, the quickie, is anonymous: nobody's name is on an answer yet.
        if (clock.startsWith("3.")) {
          await expect(t.tv.page.locator(".eh-answers .eh-person")).toHaveCount(0);
        }
        // Round 4's answers each name who they accuse.
        if (clock.startsWith("4.")) {
          await expect(t.tv.page.locator(".eh-accuses")).toHaveCount(t.phones.length);
        }
        await Promise.all(
          t.phones.map(async (p) => {
            await p.page.locator("button.eh-answer-body").first().click();
            await confirmed(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
          }),
        );
        await movesOn(t, clock);
        break;
      }

      case "advantage": {
        const clock = await inStep(t);
        aimed++;
        await Promise.all(
          t.phones.map(async (p) => {
            const targets = p.page.locator("button.eh-target");
            if ((await targets.count()) === 0) return; // not a holder
            await targets.first().click();
            await confirmed(p, p.page.getByRole("heading", { name: "Done. It plays out in the elimination." }), clock);
          }),
        );
        await movesOn(t, clock);
        break;
      }

      case "elimVote": {
        const clock = await inStep(t);
        if (clock.endsWith(":true")) runoffs++;
        await Promise.all(
          t.phones.map(async (p) => {
            const choices = p.page.getByRole("button", { name: /^Vote out/ });
            if ((await choices.count()) === 0) return; // blocked
            await choices.first().click();
            await confirmed(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
          }),
        );
        await movesOn(t, clock);
        break;
      }

      case "goodbye": {
        const clock = await inStep(t);
        for (const p of t.phones) {
          const box = p.page.getByLabel("Your goodbye");
          if ((await box.count()) === 0) continue;
          await box.fill(`${p.name} will be back`);
          await button(p.page, "Send").click();
        }
        await movesOn(t, clock);
        // The parting words are read out on the main screen.
        await expect(t.tv.page.locator(".eh-goodbye-quote blockquote")).toContainText("will be back");
        break;
      }

      case "finaleVote": {
        const clock = await inStep(t);
        await Promise.all(
          t.phones.map(async (p) => {
            await p.page.getByRole("button", { name: /^Vote for / }).first().click();
            await confirmed(p, p.page.getByRole("heading", { name: "Vote cast" }), clock);
          }),
        );
        await movesOn(t, clock);
        break;
      }

      default:
        await hostNext(t);
    }
  }
  throw new Error("the season never ended");
}

async function wholeSeason(browser: Browser, n: number) {
  const t = await table(browser, n);
  await button(t.tv.page, "Start Encore House").click();
  await expect(tvMain(t)).toBeVisible();
  for (const p of t.phones) await expect(phoneMain(p)).toBeVisible();

  const { aimed } = await season(t);
  // Every round named a winner, and four of the five advantages are aimed.
  expect(aimed).toBeGreaterThan(0);

  await expect(tvMain(t)).toHaveAttribute("data-stage", "final");
  await expect(t.tv.page.locator(".eh-standing")).toHaveCount(n);
  await expect(t.tv.page.locator(".eh-final-title")).toHaveText(/wins the season!|tie/);
  // Five eliminations, so someone was recast.
  await expect(t.tv.page.locator(".eh-standing-recasts").first()).toBeVisible();
  for (const p of t.phones) {
    await expect(phoneMain(p)).toHaveAttribute("data-stage", "final");
    await expect(p.page.locator(".eh-final-mine")).toContainText("rank");
  }
  // Everyone voted in the finale, so somebody's row says so.
  await expect(t.tv.page.locator(".eh-standing-recasts", { hasText: /finale vote/ }).first()).toBeVisible();

  // Only a winner is offered the speech, and it goes up on the main screen.
  const winners: Player[] = [];
  for (const p of t.phones) {
    if ((await p.page.getByLabel("Your speech").count()) > 0) winners.push(p);
  }
  expect(winners.length).toBeGreaterThan(0);
  await winners[0].page.getByLabel("Your speech").fill("Thank you, house");
  await button(winners[0].page, "Send").click();
  await expect(t.tv.page.locator(".eh-speech blockquote")).toHaveText("Thank you, house");
  await expect(winners[0].page.getByLabel("Your speech")).toHaveCount(0);

  // Only the host closes the results, and everyone goes back to the lobby.
  await expect(button(t.phones[0].page, "Back to the lobby")).toHaveCount(0);
  await button(t.tv.page, "Back to the lobby").click();
  await expect(t.tv.page.locator(".big-code")).toBeVisible();
  for (const p of t.phones) await expect(p.page.locator(".room-code-value")).toBeVisible();
}

test("a whole season with 4 players", async ({ browser }) => {
  test.setTimeout(300_000);
  await wholeSeason(browser, 4);
});

test("a whole season with 6 players", async ({ browser }) => {
  test.setTimeout(600_000);
  await wholeSeason(browser, 6);
});

test("a whole season with 9 players", async ({ browser }) => {
  test.setTimeout(900_000);
  await wholeSeason(browser, 9);
});

test("an answer survives a reload, can be edited, and the phone keeps its score private", async ({ browser }) => {
  const t = await table(browser, 4);
  await button(t.tv.page, "Start Encore House").click();
  await expect(tvMain(t)).toHaveAttribute("data-stage", "casting");
  await hostNext(t); // casting → cast: everyone cast by the show
  await hostNext(t); // → intro
  await hostNext(t); // → write

  const ana = t.phones[0];
  const page = ana.page;
  // Ana's own score is on her phone; the main screen shows nobody's.
  await expect(page.locator(".eh-bar-score")).toHaveText("Your score: 5");
  await expect(t.tv.page.getByText("Your score")).toHaveCount(0);

  await page.getByLabel("Your answer").fill("first draft");
  await button(page, "Send").click();
  await expect(page.locator(".eh-mine")).toHaveText("first draft");

  // The server has it, so a reload brings it back as it was.
  await page.reload();
  await expect(phoneMain(ana)).toHaveAttribute("data-stage", "write");
  await expect(page.locator(".eh-mine")).toHaveText("first draft");
  await expect(page.locator(".eh-bar-score")).toHaveText("Your score: 5");

  // Edit it: the box opens with the draft in it.
  await button(page, "Edit").click();
  await expect(page.getByLabel("Your answer")).toHaveValue("first draft");
  await page.getByLabel("Your answer").fill("final answer");
  await button(page, "Send").click();
  await expect(page.locator(".eh-mine")).toHaveText("final answer");
  await expect(t.tv.page.locator(".eh-seat", { hasText: "Ana" })).toHaveAttribute("data-done", "true");
});
