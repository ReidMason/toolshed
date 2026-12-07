import { expect, test } from "@playwright/test";

const slate950 = "rgb(2, 6, 23)";

test.use({ viewport: { width: 360, height: 800 } });

test("root background and browser chrome match the dark theme", async ({ page }) => {
  await page.goto("/");
  await page.waitForLoadState("networkidle");

  const htmlBackground = await page.evaluate(() => getComputedStyle(document.documentElement).backgroundColor);
  expect(htmlBackground).toBe(slate950);
  await expect(page.locator('meta[name="theme-color"]')).toHaveAttribute("content", "#020617");
});

test("page does not scroll vertically when content is short", async ({ page }) => {
  await page.goto("/");
  await page.waitForLoadState("networkidle");

  const overflow = await page.evaluate(() => document.documentElement.scrollHeight - window.innerHeight);
  expect(overflow, "vertical overflow in px").toBeLessThanOrEqual(0);
});
