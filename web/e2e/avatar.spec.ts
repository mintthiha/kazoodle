import { expect, test, type Page } from "@playwright/test";

const button = (page: Page, name: string | RegExp) => page.getByRole("button", { name, exact: true });
const shot = (page: Page, name: string) => page.screenshot({ path: `test-results/avatar-${name}.png` });

let count = 0;

/** Makes a new account and lands on its profile, with no avatar yet. */
async function signUp(page: Page, name = "Sam") {
  await page.goto("/account");
  await button(page, "New here? Create an account").click();
  await page.getByLabel("Email").fill(`avatar${++count}-${Date.now()}@example.com`);
  await page.getByLabel("Password", { exact: true }).fill("correct horse");
  await page.getByLabel("Your name (optional)").fill(name);
  await button(page, "Create account").click();
  await expect(page.getByRole("heading", { name: "You’re logged in" })).toBeVisible();
}

/** Waits until the cast has stopped moving, then checks that whoever should be on
 * the floor really is drawn there, at a size worth looking at. */
async function settled(page: Page, onFloor: number) {
  await page.waitForTimeout(1200);
  const drawn = await page.locator(".av-figure").evaluateAll(
    (figures) =>
      figures.filter((f) => {
        const img = f.querySelector("img");
        const box = f.getBoundingClientRect();
        const middle = box.left + box.width / 2;
        return (
          img !== null &&
          img.naturalWidth > 0 &&
          getComputedStyle(f).opacity !== "0" &&
          box.height > 50 &&
          middle > 0 &&
          middle < window.innerWidth
        );
      }).length,
  );
  expect(drawn).toBe(onFloor);
}

test("picking an avatar, seeing it on the hub, and changing it", async ({ page }) => {
  await signUp(page);
  await settled(page, 8);
  await shot(page, "1-photo");

  await button(page, "Choose your avatar").click();
  await expect(page.getByRole("heading", { name: "Choose your avatar" })).toBeFocused();
  await settled(page, 8);
  await shot(page, "2-ring");

  await button(page, "Next avatar").click();
  await button(page, "Next avatar").click();
  await expect(button(page, "Pick Hugo")).toBeVisible();
  await page.keyboard.press("ArrowLeft");
  await expect(button(page, "Pick Sir Hops")).toBeVisible();
  // The short way round, past the start.
  await button(page, "Waddles").click();
  await expect(button(page, "Pick Waddles")).toBeVisible();
  await page.waitForTimeout(150);
  await shot(page, "3-turning");
  await settled(page, 8);
  await shot(page, "4-penguin");

  await button(page, "Pick Waddles").click();
  await page.waitForTimeout(200);
  await shot(page, "5-picking");
  await expect(button(page, "Change avatar")).toBeEnabled();
  await settled(page, 1);
  await shot(page, "6-profile");

  // The server has it, not only this page.
  await page.reload();
  await expect(button(page, "Change avatar")).toBeVisible();
  await settled(page, 1);
  await shot(page, "7-reloaded");
  await button(page, "Pick a game").click();
  await expect(button(page, "Account: Sam").locator("img")).toBeVisible();
  await page.waitForTimeout(1500);
  await shot(page, "8-hub");

  // It opens on the one they have.
  await button(page, "Account: Sam").click();
  await button(page, "Change avatar").click();
  await expect(button(page, "Pick Waddles")).toBeVisible();
  await button(page, "Your profile").click();
  await expect(button(page, "Change avatar")).toBeVisible();
});

test("the ring can be dragged, and the one in front tapped", async ({ page }) => {
  await signUp(page);
  await button(page, "Choose your avatar").click();
  await settled(page, 8);
  const box = (await page.locator(".av-floor").boundingBox())!;
  const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];

  /** Presses in the middle, moves sideways and lets go. */
  async function drag(dx: number) {
    await page.mouse.move(x, y);
    await page.mouse.down();
    await page.mouse.move(x + dx, y, { steps: 6 });
    await page.mouse.up();
    await settled(page, 8);
  }

  await drag(-60); // not halfway, but meant
  await expect(button(page, "Pick Sir Hops")).toBeVisible();
  await drag(60);
  await expect(button(page, "Pick Quackers")).toBeVisible();
  await drag(20); // a wobble, which must not pick anyone either
  await expect(button(page, "Pick Quackers")).toBeVisible();

  await page.mouse.click(box.x + box.width - 20, y);
  await expect(button(page, "Pick Sir Hops")).toBeVisible();
  await page.mouse.click(x, y);
  await expect(button(page, "Change avatar")).toBeVisible();
});

test("a pick that cannot be saved goes back to the ring and says why", async ({ page }) => {
  await signUp(page);
  await button(page, "Choose your avatar").click();
  await page.route("**/auth/avatar", (route) => route.abort());
  await button(page, "Pick Quackers").click();
  await expect(page.getByRole("alert")).toContainText("Can’t reach the server.");
  await settled(page, 8);
  await shot(page, "error");
  await page.unroute("**/auth/avatar");
  await button(page, "Pick Quackers").click();
  await expect(button(page, "Change avatar")).toBeEnabled();
  await expect(page.getByRole("alert")).toHaveCount(0);
});

for (const { width, height } of [
  { width: 320, height: 568 },
  { width: 740, height: 360 },
  { width: 768, height: 1024 },
  { width: 1440, height: 810 },
]) {
  test(`everything fits at ${width}x${height}, in French`, async ({ page }) => {
    await page.setViewportSize({ width, height });
    await signUp(page, "Maximilien the Magnificent");
    await button(page, "FR").click();
    const fits = () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);

    await settled(page, 8);
    expect(await fits()).toBe(true);
    await shot(page, `${width}-photo`);
    await button(page, "Choisissez votre avatar").click();
    await button(page, "Haricot").click();
    await settled(page, 8);
    expect(await fits()).toBe(true);
    await shot(page, `${width}-ring`);
    await button(page, "Choisir Haricot").click();
    await expect(button(page, "Changer d’avatar")).toBeEnabled();
    await settled(page, 1);
    expect(await fits()).toBe(true);
    await shot(page, `${width}-profile`);
  });
}
