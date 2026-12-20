import { expect, test, type Page } from "@playwright/test";

/** The tab of the game on show. */
const current = (page: Page) =>
  page.getByRole("navigation", { name: "Games" }).locator('[aria-current="true"]');
const stop = (page: Page) => page.getByRole("button", { name: "Stop automatic sliding" });
const start = (page: Page) => page.getByRole("button", { name: "Start automatic sliding" });

test("the slides can be stopped and started, and stay stopped after a reload", async ({ page }) => {
  // The page's clock is driven by hand, so "nothing moved for a minute" takes no time.
  await page.clock.install();
  await page.goto("/");
  const first = await current(page).innerText();
  await page.clock.runFor(4_000);
  await expect(current(page)).not.toHaveText(first);

  await stop(page).click();
  // Let a slide change that was already playing finish before noting where it is.
  await page.clock.runFor(1_500);
  const stopped = await current(page).innerText();
  await page.clock.runFor(60_000);
  await expect(current(page)).toHaveText(stopped);

  // The arrows still work, and do not set it off again.
  await page.getByRole("button", { name: "Next game" }).click();
  await page.clock.runFor(1_500);
  await expect(current(page)).not.toHaveText(stopped);
  const stepped = await current(page).innerText();
  await page.clock.runFor(60_000);
  await expect(current(page)).toHaveText(stepped);

  await page.reload();
  await expect(start(page)).toBeVisible();
  await page.clock.runFor(60_000);
  await expect(current(page)).toHaveText(first);

  // Starting it moves on at the next beat, even straight after a touch.
  await page.getByRole("button", { name: "Next game" }).click();
  await page.clock.runFor(1_500);
  const before = await current(page).innerText();
  await start(page).click();
  await page.clock.runFor(3_000);
  await expect(current(page)).not.toHaveText(before);
  await expect(stop(page)).toBeVisible();
});

/** The share of the window's width each game's scene has its two stand at. */
const STANDS = [0.14, 0.8];

/** Taps whichever of the cast is standing at `share` of the way across, and
 * says whether its answering speech bubble came up. */
async function tapCast(page: Page, share: number): Promise<boolean> {
  const { width } = page.viewportSize()!;
  // Wait for someone to have walked all the way to their place.
  const spot = await page.waitForFunction(
    (x) => {
      for (const el of document.querySelectorAll(".sk-actor")) {
        if (getComputedStyle(el).visibility === "hidden") continue;
        const r = el.querySelector(".sk-look")!.getBoundingClientRect();
        if (Math.abs(r.x + r.width / 2 - x) < 3) return { x: r.x + r.width / 2, y: r.y + r.height * 0.7 };
      }
      return null;
    },
    share * width,
  );
  const { x, y } = (await spot.jsonValue())!;
  await page.mouse.click(x, y);
  return page.evaluate(() =>
    [...document.querySelectorAll(".sk-reply")].some((el) => el.getAnimations().some((a) => a.playState === "running")),
  );
}

test("picking a game plays its own scene, and tapping someone in it makes them react", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("pg.hub.autoplay", "off"));
  await page.goto("/");
  await page.getByRole("button", { name: "Wavelength", exact: true }).click();
  // Two who guess numbers at each other, drawn on that game's slide alone.
  await expect(page.locator(".sk-stage")).toHaveCount(1);
  await expect(page.locator(".sk-say:not(.sk-reply)").first()).toHaveText(/^\d+$/);
  expect(await tapCast(page, STANDS[0])).toBe(true);
});

test("the cast can be tapped on the join screen too, behind the page", async ({ page }) => {
  await page.goto("/wavelength");
  await expect(page.locator(".sk-stage")).toHaveCount(1);
  expect(await tapCast(page, STANDS[1])).toBe(true);
  // Nothing on the page itself was set off.
  await expect(page.locator(".join input").first()).toBeVisible();
});
