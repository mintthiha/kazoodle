import { expect, test, type Page } from "@playwright/test";
import { newPlayer, seatTable } from "./support/table";

const button = (page: Page, name: string | RegExp) => page.getByRole("button", { name });

// The QR code in the lobby carries /<game>?code=ABCD. Decoding the image would
// test the QR library, not us, so this checks the two halves we own: the host
// is shown a code, and that link fills in the join screen.
test.describe("joining from a QR link", () => {
  test("the host sees a QR code; other players don't", async ({ browser }) => {
    const host = await newPlayer(browser, "Ana");
    const guest = await newPlayer(browser, "Ben");
    const code = await seatTable([host, guest]);

    const qr = host.page.locator(".room-qr svg.join-qr");
    await expect(qr).toBeVisible();
    await expect(qr.locator("title")).toHaveText(`QR code that joins room ${code}`);
    await expect(guest.page.locator(".join-qr")).toHaveCount(0);

    await host.page.screenshot({ path: "test-results/qr-lobby-phone.png", fullPage: true });
  });

  test("the link fills in the code and Join takes the player in", async ({ browser }) => {
    const host = await newPlayer(browser, "Ana");
    await host.page.goto("/imposter");
    await button(host.page, "Create a room").click();
    const code = await host.page.locator(".room-code-value").innerText();

    // Lower case on purpose: the link is read the way typing is.
    const guest = await newPlayer(browser, "Ben");
    await guest.page.goto(`/imposter?code=${code.toLowerCase()}`);
    await expect(guest.page.getByLabel("Room code")).toHaveValue(code);
    await expect(button(guest.page, "Join")).toHaveClass(/primary/);

    await guest.page.getByLabel("Your name (optional)").fill(guest.name);
    await button(guest.page, "Join").click();
    await expect(guest.page.locator(".room-code-value")).toHaveText(code);
    await expect(host.page.locator(".lobby .roster-row:not(.roster-seat)")).toHaveCount(2);
  });

  test("the main screen shows a QR code too", async ({ browser }) => {
    const tv = await newPlayer(browser, "TV", undefined, { viewport: { width: 1280, height: 800 }, isMobile: false, hasTouch: false });
    await tv.page.goto("/fibblash/screen");
    const code = tv.page.locator(".big-code");
    await expect(code).toHaveText(/^[A-Z0-9]{4}$/);
    await expect(code).toBeInViewport({ ratio: 1 });
    // In the viewport, not just on the page: nobody scrolls a TV.
    await expect(tv.page.locator(".big-join svg.join-qr")).toBeInViewport({ ratio: 1 });

    await tv.page.screenshot({ path: "test-results/qr-lobby-screen.png" });
  });
});
