import { expect, test, type Page } from "@playwright/test";

const button = (page: Page, name: string | RegExp) => page.getByRole("button", { name, exact: true });
const shot = (page: Page, name: string) => page.screenshot({ path: `test-results/account-${name}.png` });

/** An address nobody else in this run has used: the server remembers them all. */
let count = 0;
const newEmail = () => `sam${++count}-${Date.now()}@example.com`;

async function signUp(page: Page, email: string, name: string) {
  await page.goto("/account");
  await button(page, "New here? Create an account").click();
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password", { exact: true }).fill("correct horse");
  await page.getByLabel("Your name (optional)").fill(name);
  await button(page, "Create account").click();
  await expect(page.getByRole("heading", { name: "You’re logged in" })).toBeVisible();
}

test("signing up from the hub, staying in after a reload, and logging out", async ({ page }) => {
  const email = newEmail();
  await page.goto("/");
  await button(page, "Log in").click();
  await expect(page).toHaveURL(/\/account$/);
  await shot(page, "login");

  await signUp(page, email, "Sam");
  await expect(page.getByText(email)).toBeVisible();
  await shot(page, "details");

  await button(page, "Pick a game").click();
  await expect(button(page, "Account: Sam")).toBeVisible();
  await page.reload();
  await expect(button(page, "Account: Sam")).toBeVisible();
  await page.waitForTimeout(1500); // let the opening finish, for the picture
  await shot(page, "hub-member");

  await button(page, "Account: Sam").click();
  await button(page, "Log out").click();
  await expect(page.getByRole("heading", { name: "Log in" })).toBeVisible();

  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password", { exact: true }).fill("correct horse");
  await page.getByLabel("Password", { exact: true }).press("Enter");
  await expect(page.getByRole("heading", { name: "You’re logged in" })).toBeVisible();
});

test("mistakes are explained, and what was typed is kept", async ({ page }) => {
  const email = newEmail();
  await page.goto("/account");
  const emailBox = page.getByLabel("Email");
  const password = page.getByLabel("Password", { exact: true });

  await emailBox.fill(email);
  await password.fill("wrong");
  await button(page, "Log in").click();
  await expect(page.getByRole("alert")).toHaveText("Wrong email or password.");
  await expect(password).toBeFocused();

  // Switching to sign up keeps both, and clears the old complaint.
  await button(page, "New here? Create an account").click();
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect(emailBox).toHaveValue(email);
  await button(page, "Create account").click();
  await expect(page.getByRole("alert")).toHaveText("Use at least 8 characters for your password.");
  await shot(page, "signup-error");

  await button(page, "Show password").click();
  await expect(password).toHaveAttribute("type", "text");

  await emailBox.fill("sam");
  await password.fill("correct horse");
  await button(page, "Create account").click();
  await expect(page.getByRole("alert")).toHaveText("That doesn’t look like an email address.");
  await expect(emailBox).toBeFocused();
});

test("the account's name is filled in when joining a game, and can be cleared", async ({ page }) => {
  await signUp(page, newEmail(), "Sam");
  await page.goto("/imposter");
  const name = page.getByLabel("Your name (optional)");
  await expect(name).toHaveValue("Sam");
  await shot(page, "join");

  await name.fill("");
  await expect(name).toHaveValue("");
  await name.fill("Sammy");
  await button(page, "Create a room").click();
  await expect(page.locator(".lobby .roster-row").first()).toContainText("Sammy");
});

test("with the server out of reach, the app still opens and says so when asked", async ({ page }) => {
  await page.route("**/auth/**", (route) => route.abort());
  await page.goto("/");
  await button(page, "Log in").click();
  await page.getByLabel("Email").fill(newEmail());
  await page.getByLabel("Password", { exact: true }).fill("correct horse");
  await button(page, "Log in").click();
  await expect(page.getByRole("alert")).toContainText("Can’t reach the server.");
  await expect(button(page, "Log in")).toBeEnabled();
});

// The hub's top row is the tightest place in the app, and French is the longer
// language, so this is where an extra button would not fit.
for (const { width, height } of [
  { width: 320, height: 568 },
  { width: 360, height: 740 },
  { width: 768, height: 1024 },
  { width: 1280, height: 800 },
]) {
  test(`the hub's top row fits at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height });
    await page.goto("/");
    await button(page, "FR").click();
    await expect(button(page, "Se connecter")).toBeVisible();
    await page.waitForTimeout(1500); // let the opening finish moving things
    await shot(page, `hub-${width}`);

    const row = page.locator(".hs-logo, .hs-auto, .hs-account, .hs-lang");
    const boxes = await row.evaluateAll((els) =>
      els.map((el) => ({ left: el.getBoundingClientRect().left, right: el.getBoundingClientRect().right })),
    );
    expect(boxes).toHaveLength(4);
    for (let i = 1; i < boxes.length; i++) expect(boxes[i].left).toBeGreaterThanOrEqual(boxes[i - 1].right - 0.5);
    expect(boxes[3].right).toBeLessThanOrEqual(width);
  });
}
