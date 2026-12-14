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
