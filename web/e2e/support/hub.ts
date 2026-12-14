import { expect, type Page } from "@playwright/test";

/** Brings a game's slide up on the hub, the way a person would: by its tab.
 *
 * The hub plays its slides on its own every few seconds, and a tab pressed
 * while a slide change is already playing is ignored, so the press is retried
 * until that game is the current one. Pressing a tab also holds the slide show
 * still for a few seconds, long enough to press Play or a way in after it. */
export async function showGame(page: Page, name: string | RegExp) {
  const tab = page.getByRole("navigation", { name: /^(Games|Jeux)$/ }).getByRole("button", { name });
  await expect(async () => {
    await tab.click();
    await expect(tab).toHaveAttribute("aria-current", "true", { timeout: 1500 });
  }).toPass();
}
