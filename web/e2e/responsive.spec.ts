import { expect, test, type Page } from "@playwright/test";

import { routes } from "./routes";
import { seedWorstCaseData } from "./seed";
import { skipList } from "./skip-list";

const interactive = "a[href], button, input:not([type=hidden]), select, textarea, summary, [role=button], [role=menuitem], [tabindex]:not([tabindex='-1'])";

const nav = (page: Page) => page.getByRole("navigation", { name: "Main" });

async function undersizedControls(page: Page, rootSelector = "body") {
  return page.evaluate(([selector, root]) => {
    return [...document.querySelectorAll<HTMLElement>(root)].flatMap((r) => [...r.querySelectorAll<HTMLElement>(selector)])
      .filter((el) => {
        const rect = el.getBoundingClientRect();
        return rect.width > 0 && rect.height > 0 && getComputedStyle(el).visibility !== "hidden" && rect.height < 44;
      })
      .map((el) => `${el.tagName.toLowerCase()} "${(el.textContent ?? "").trim().slice(0, 30)}" ${Math.round(el.getBoundingClientRect().height)}px`);
  }, [interactive, rootSelector]);
}

let bundleId = "";
let snippetId = "";

test.beforeAll(async ({ request }) => {
  ({ bundleId, snippetId } = await seedWorstCaseData(request));
});

const seededSnippetRoute = "/snippets/:seeded";
const checkedRoutes = [...routes, "/snippets/new", seededSnippetRoute];

async function expectFits(page: Page) {
  await page.waitForLoadState("networkidle");
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  expect(overflow, "horizontal overflow in px").toBeLessThanOrEqual(0);
  expect(await undersizedControls(page)).toEqual([]);
}

for (const width of [360, 390]) {
  for (const route of checkedRoutes) {
    test(`${route} fits ${width}px with 44px controls`, async ({ page }) => {
      test.skip(route in skipList, skipList[route]);
      await page.setViewportSize({ width, height: 800 });
      await page.goto(route === seededSnippetRoute ? `/snippets/${snippetId}` : route);
      await page.waitForLoadState("networkidle");

      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(overflow, "horizontal overflow in px").toBeLessThanOrEqual(0);
      expect(await undersizedControls(page)).toEqual([]);
    });
  }
}

for (const width of [360, 390]) {
  test.describe(`files at ${width}px`, () => {
    test.use({ viewport: { width, height: 800 } });

    test("bundle page fits", async ({ page }) => {
      await page.goto(`/files/${bundleId}`);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      await expectFits(page);
    });

    test("row menu opens inside the viewport", async ({ page }) => {
      await page.goto("/files");
      await page.getByRole("button", { name: /^Actions for/ }).first().click();
      const box = await page.getByRole("menu").boundingBox();
      expect(box!.x).toBeGreaterThanOrEqual(0);
      expect(box!.x + box!.width).toBeLessThanOrEqual(width);
      await expectFits(page);
    });

    test("new bundle dialog fits", async ({ page }) => {
      await page.goto("/files");
      await page.getByRole("button", { name: "New Bundle" }).click();
      await expect(page.getByRole("dialog")).toBeVisible();
      await expectFits(page);
    });
  });
}

test.describe("below md", () => {
  test.use({ viewport: { width: 390, height: 800 } });

  test("hamburger opens the drawer and choosing a link closes it and navigates", async ({ page }) => {
    await page.goto("/");
    await expect(nav(page).getByRole("link", { name: "Percentage Calculator" })).toBeHidden();
    await page.getByRole("button", { name: "Open menu" }).click();
    await nav(page).getByRole("link", { name: "Percentage Calculator" }).click();
    await expect(page).toHaveURL(/\/percentage-calculator$/);
    await expect(nav(page).getByRole("link", { name: "Percentage Calculator" })).toBeHidden();
  });

  test("drawer can be dismissed without navigating", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("button", { name: "Open menu" }).click();
    await expect(nav(page).getByRole("link", { name: "Snippets" })).toBeVisible();
    await page.getByRole("button", { name: "Close menu" }).click();
    await expect(nav(page).getByRole("link", { name: "Snippets" })).toBeHidden();
    await expect(page).toHaveURL(/\/$/);
  });

  test("escape dismisses the drawer", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("button", { name: "Open menu" }).click();
    await page.keyboard.press("Escape");
    await expect(nav(page).getByRole("link", { name: "Snippets" })).toBeHidden();
  });
});

test.describe("at md and above", () => {
  test.use({ viewport: { width: 768, height: 800 } });

  test("sidebar is visible and there is no hamburger", async ({ page }) => {
    await page.goto("/");
    await expect(nav(page).getByRole("link", { name: "Snippets" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Open menu" })).toBeHidden();
  });
});

for (const width of [360, 390]) {
  test(`New Bundle dialog with long paths pending fits ${width}px with 44px controls`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto("/files");
    await page.getByRole("button", { name: "New Bundle" }).click();
    const dialog = page.getByRole("dialog", { name: "New Bundle" });
    await expect(dialog).toBeVisible();

    const longName = `${"a-very-long-file-name-".repeat(9)}.txt`;
    await dialog.locator("input[type=file]:not([webkitdirectory])").setInputFiles([
      { name: longName, mimeType: "text/plain", buffer: Buffer.from("one") },
      { name: `second-${longName}`, mimeType: "text/plain", buffer: Buffer.from("two") },
    ]);
    await expect(dialog.getByLabel("Bundle name")).toBeVisible();

    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(overflow, "page horizontal overflow in px").toBeLessThanOrEqual(0);
    const box = await dialog.boundingBox();
    expect(box!.x).toBeGreaterThanOrEqual(0);
    expect(box!.x + box!.width).toBeLessThanOrEqual(width);
    const dialogOverflow = await dialog.evaluate((el) => el.scrollWidth - el.clientWidth);
    expect(dialogOverflow, "dialog horizontal overflow in px").toBeLessThanOrEqual(0);
    expect(await undersizedControls(page, "dialog")).toEqual([]);
  });
}
