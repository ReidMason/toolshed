import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { expect, test, type Locator, type Page } from "@playwright/test";

import { routes } from "./routes";
import { createBundle, createSnippet, seedCullingPhotos, seedNewLastBurst, seedWorstCaseData } from "./seed";
import { skipList } from "./skip-list";

const widths = [360, 390];
const height = 800;

const interactive = [
  "a[href]",
  "button",
  "input:not([type=hidden])",
  "select",
  "textarea",
  "summary",
  "[role=button]",
  "[role=link]",
  "[role=menuitem]",
  "[onclick]",
  "[tabindex]:not([tabindex='-1'])",
].join(", ");

const nav = (page: Page) => page.getByRole("navigation", { name: "Main" });

async function undersizedControls(scope: Locator) {
  return scope.evaluate((root, selector) => {
    const isIconOnly = (el: HTMLElement) => !["INPUT", "SELECT", "TEXTAREA"].includes(el.tagName) && (el.textContent ?? "").trim() === "";
    return [...root.querySelectorAll<HTMLElement>(selector)]
      .filter((el) => {
        const rect = el.getBoundingClientRect();
        if (rect.width === 0 || rect.height === 0 || getComputedStyle(el).visibility === "hidden") return false;
        return rect.height < 44 || (isIconOnly(el) && rect.width < 44);
      })
      .map((el) => {
        const rect = el.getBoundingClientRect();
        return `${el.tagName.toLowerCase()} "${(el.getAttribute("aria-label") ?? el.textContent ?? "").trim().slice(0, 30)}" ${Math.round(rect.width)}x${Math.round(rect.height)}px`;
      });
  }, interactive);
}

async function expectInsideViewport(page: Page, target: Locator) {
  const box = await target.boundingBox();
  const viewport = page.viewportSize()!;
  expect(box!.x).toBeGreaterThanOrEqual(0);
  expect(box!.x + box!.width).toBeLessThanOrEqual(viewport.width);
  expect(box!.y).toBeGreaterThanOrEqual(0);
  expect(box!.y + box!.height).toBeLessThanOrEqual(viewport.height);
}

async function expectNoPageOverflow(page: Page) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  expect(overflow, "page horizontal overflow in px").toBeLessThanOrEqual(0);
}

async function expectFits(page: Page, within?: Locator) {
  await page.waitForLoadState("networkidle");
  await expectNoPageOverflow(page);
  if (within) {
    const inner = await within.evaluate((el) => el.scrollWidth - el.clientWidth);
    expect(inner, "container horizontal overflow in px").toBeLessThanOrEqual(0);
    await expectInsideViewport(page, within);
  }
  expect(await undersizedControls(within ?? page.locator("body"))).toEqual([]);
}

let bundleId = "";
let snippetId = "";
let importId = "";
let burstNumber = 0;

test.beforeAll(async ({ request }) => {
  ({ bundleId, snippetId, importId } = await seedWorstCaseData(request));
  ({ burstNumber } = await seedCullingPhotos(request));
});

const checkedPages = [
  ...routes.map((route) => ({ route, url: () => route })),
  { route: "/camera-ingester/:id", url: () => `/camera-ingester/${importId}` },
  { route: "/culling/review/:number", url: () => `/culling/review/${burstNumber}` },
  { route: "/snippets/new", url: () => "/snippets/new" },
  { route: "/snippets/:id", url: () => `/snippets/${snippetId}` },
];

for (const width of widths) {
  for (const { route, url } of checkedPages) {
    test(`${route} fits ${width}px with 44px controls`, async ({ page }) => {
      test.skip(route in skipList, skipList[route]);
      await page.setViewportSize({ width, height });
      await page.goto(url());
      await expectFits(page);
    });
  }
}

for (const width of widths) {
  test.describe(`at ${width}px`, () => {
    test.use({ viewport: { width, height } });

    test("bundle page fits", async ({ page }) => {
      await page.goto(`/files/${bundleId}`);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      await expectFits(page);
    });

    test("files list menu opens inside the viewport", async ({ page }) => {
      await page.goto("/files");
      await page.getByRole("button", { name: /^Actions for/ }).first().click();
      await expectInsideViewport(page, page.getByRole("menu"));
      await expectFits(page);
    });

    test("snippets list menu opens inside the viewport with reachable rename and delete", async ({ page }) => {
      await page.goto("/snippets");
      await page.getByRole("button", { name: /^Actions for/ }).first().click();
      const menu = page.getByRole("menu");
      await expectInsideViewport(page, menu);
      await expect(menu.getByRole("menuitem", { name: "Rename" })).toBeVisible();
      await expect(menu.getByRole("menuitem", { name: "Delete" })).toBeVisible();
      await expectFits(page, menu);
    });

    test("snippet can be renamed and deleted from the list menu", async ({ page, request }) => {
      const name = `list-menu-${width}`;
      await createSnippet(request, name);
      await page.goto("/snippets");
      page.once("dialog", (d) => d.accept(`${name}-renamed`));
      await page.getByRole("button", { name: `Actions for ${name}` }).click();
      await page.getByRole("menuitem", { name: "Rename" }).click();
      const renamed = page.getByRole("button", { name: `Actions for ${name}-renamed` });
      await expect(renamed).toBeVisible();
      page.once("dialog", (d) => d.accept());
      await renamed.click();
      await page.getByRole("menuitem", { name: "Delete" }).click();
      await expect(renamed).toBeHidden();
    });

    test("bundle can be deleted from the files list menu", async ({ page, request }) => {
      const name = `bundle-menu-${width}`;
      await createBundle(request, name);
      await page.goto("/files");
      page.once("dialog", (d) => d.accept());
      await page.getByRole("button", { name: `Actions for ${name}` }).click();
      await page.getByRole("menuitem", { name: "Delete" }).click();
      await expect(page.getByRole("button", { name: `Actions for ${name}` })).toBeHidden();
    });

    test("bundle can be renamed and deleted from its page", async ({ page, request }) => {
      const id = await createBundle(request, `bundle-page-${width}`);
      await page.goto(`/files/${id}`);
      await page.getByRole("button", { name: "Rename" }).click();
      await page.getByRole("textbox").fill(`bundle-page-${width}-renamed`);
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(`bundle-page-${width}-renamed`);
      page.once("dialog", (d) => d.accept());
      await page.getByRole("button", { name: "Delete" }).click();
      await expect(page).toHaveURL(/\/files$/);
    });

    test("snippet can be renamed and deleted from its page", async ({ page, request }) => {
      const id = await createSnippet(request, `snippet-page-${width}`);
      await page.goto(`/snippets/${id}`);
      await page.getByRole("button", { name: "Rename" }).click();
      await page.getByLabel("Snippet name").fill(`snippet-page-${width}-renamed`);
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(`snippet-page-${width}-renamed`);
      page.once("dialog", (d) => d.accept());
      await page.getByRole("button", { name: "Delete" }).click();
      await expect(page).toHaveURL(/\/snippets$/);
    });

    test("choosing a card folder imports its Media and lists the Import", async ({ page }) => {
      await page.goto("/camera-ingester");
      const card = mkdtempSync(join(tmpdir(), "card-"));
      mkdirSync(join(card, "DCIM"));
      writeFileSync(join(card, "DCIM", "DSC00002.ARW"), "raw");
      writeFileSync(join(card, "C0001.MP4"), "video");
      await page.locator("input[type=file]").setInputFiles(card);
      await expect(page.getByLabel("Camera", { exact: true })).toBeVisible();
      await page.getByLabel("Camera", { exact: true }).selectOption({ label: "New Camera..." });
      await page.getByLabel("Name for this Import's Camera").fill(`A7 IV ${width}`);
      await expectFits(page);
      await page.getByRole("button", { name: "Import", exact: true }).click();
      await expect(page.getByRole("link", { name: new RegExp(`A7 IV ${width}`) }).first()).toBeVisible();
      await expect(page.getByText("2 Media").first()).toBeVisible();
      await expectFits(page);
    });

    test("folder picker is a directory input and upload progress fits", async ({ page }) => {
      await page.goto("/camera-ingester");
      await expect(page.getByRole("button", { name: "Choose card folder" })).toBeVisible();
      await expect(page.locator("input[type=file][webkitdirectory]")).toHaveCount(1);

      let release: () => void = () => {};
      const gate = new Promise<void>((resolve) => (release = resolve));
      await page.route("**/api/camera-ingester/imports/*/media*", async (route) => {
        await gate;
        await route.continue();
      });

      const card = mkdtempSync(join(tmpdir(), "card-"));
      const deep = join(card, ...Array.from({ length: 8 }, () => "deeply-nested-directory"));
      mkdirSync(deep, { recursive: true });
      writeFileSync(join(deep, `${"very-long-file-name-".repeat(6)}.ARW`), "raw");
      await page.locator("input[type=file]").setInputFiles(card);
      await page.getByRole("button", { name: "Import", exact: true }).click();

      await expect(page.getByRole("progressbar", { name: "Import progress" })).toBeVisible();
      await expect(page.getByRole("progressbar", { name: "Current file progress" })).toBeVisible();
      await expect(page.getByText("0 of 1 Media")).toBeVisible();
      await expectNoPageOverflow(page);

      release();
      await expect(page.getByRole("progressbar", { name: "Import progress" })).toBeHidden();
    });

    test("scanning lists numbered Bursts and opening one shows its Photos", async ({ page }) => {
      await page.goto("/culling");
      await page.getByRole("button", { name: "Scan" }).click();
      await expect(page.getByRole("status")).toContainText("Scan complete");
      await expectFits(page);
      await expect(page.getByText("Burst 1", { exact: true })).toBeVisible();
      await page.getByRole("link", { name: /Burst 1.*2 Photos/ }).click();
      await expect(page).toHaveURL(/\/culling\/review\/1$/);
      await expect(page.getByRole("heading", { level: 1, name: "Burst 1" })).toBeVisible();
      const thumbnail = page.getByRole("img").first();
      await expect(thumbnail).toBeVisible();
      await expect.poll(() => thumbnail.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0);
      await expectFits(page);
    });

    test("Bursts are cards in a grid that adds columns as the viewport widens", async ({ page }) => {
      await page.goto("/culling");
      await page.getByRole("button", { name: "Scan" }).click();
      await expect(page.getByRole("status")).toContainText("Scan complete");
      const cards = page.getByRole("link", { name: /Burst \d+/ });
      await expect(cards.first()).toBeVisible();
      const tops = async () => new Set(await cards.evaluateAll((els) => els.map((el) => Math.round(el.getBoundingClientRect().top))));
      expect((await tops()).size).toBe(await cards.count());
      await expect.poll(async () => (await cards.first().boundingBox())?.height).toBeGreaterThanOrEqual(44);
      await page.setViewportSize({ width: 1280, height: 800 });
      await expect.poll(async () => (await tops()).size).toBeLessThan(await cards.count());
      await expectNoPageOverflow(page);
    });

    test("picking from the Burst grid and the large view toggles the Pick", async ({ page }) => {
      await page.goto("/culling");
      await page.getByRole("button", { name: "Scan" }).click();
      await expect(page.getByRole("status")).toContainText("Scan complete");
      await page.getByRole("link", { name: /Burst 1.*2 Photos/ }).click();

      const toggle = page.getByRole("button", { name: /^Pick / }).first();
      const box = await toggle.boundingBox();
      expect(box?.width).toBeGreaterThanOrEqual(44);
      expect(box?.height).toBeGreaterThanOrEqual(44);
      await toggle.click();
      await expect(page.getByRole("button", { name: /^Un-pick / })).toHaveCount(1);
      await expect(page.getByText(/· Reviewed/)).toBeVisible();
      await expectFits(page);

      await page.getByRole("link", { name: /^Open / }).first().click();
      await expect(page.getByRole("button", { name: "Picked" })).toBeVisible();
      await expectFits(page);
      for (const name of ["Next", "Open full size"]) {
        expect((await page.getByRole("link", { name }).boundingBox())?.height).toBeGreaterThanOrEqual(44);
      }
      await page.getByRole("button", { name: "Picked" }).click();
      await expect(page.getByRole("button", { name: "Pick", exact: true })).toBeVisible();

      await page.getByRole("link", { name: "Back to Burst 1" }).click();
      await expect(page.getByRole("button", { name: /^Un-pick / })).toHaveCount(0);
    });

    test("Review starts at the first unreviewed Burst and Mark reviewed updates the status", async ({
      page,
      request,
    }) => {
      await page.goto("/culling");
      await page.getByRole("button", { name: "Scan" }).click();
      await expect(page.getByRole("status")).toContainText("Scan complete");
      const listed = async () =>
        (
          (await (await request.get("/api/culling/bursts")).json()) as {
            bursts: { number: number; reviewed: boolean }[];
          }
        ).bursts;
      const target = (await listed()).find((b) => !b.reviewed);
      test.skip(!target, "every Burst already reviewed by an earlier run");

      const review = page.getByRole("link", { name: "Review", exact: true });
      await expect(review).toBeVisible();
      expect((await review.boundingBox())?.height).toBeGreaterThanOrEqual(44);
      await expectFits(page);
      await review.click();
      await expect(page).toHaveURL(
        new RegExp(`/culling/review/${target!.number}$`),
      );
      await expect(page.getByText(/· Unreviewed/)).toBeVisible();

      const mark = page.getByRole("button", { name: "Mark reviewed" });
      expect((await mark.boundingBox())?.height).toBeGreaterThanOrEqual(44);
      await mark.click();
      await expect(page.getByText(/· Reviewed/)).toBeVisible();
      await expectFits(page);

      await page.getByRole("link", { name: "Back to Bursts" }).click();
      await expect(
        page.getByRole("link", {
          name: new RegExp(`Burst ${target!.number}\\b.*Reviewed`),
        }),
      ).toBeVisible();
    });

    test("Review mode moves between Bursts by button, key and swipe and keeps Picks", async ({ page, request }) => {
      const swipe = async (from: number, to: number) => {
        const box = (await page.getByRole("heading", { level: 1 }).boundingBox())!;
        const y = box.y + 5;
        await page.mouse.move(from, y);
        await page.mouse.down();
        await page.mouse.move(to, y, { steps: 5 });
        await page.mouse.up();
      };
      await page.goto("/culling");
      await page.getByRole("button", { name: "Scan" }).click();
      await expect(page.getByRole("status")).toContainText("Scan complete");
      for (const n of [2, 3]) await request.post(`/api/culling/bursts/${n}/reviewed`);
      await page.goto("/culling/review/1");
      await expect(page.getByText(/^Burst 1 of \d+$/)).toBeVisible();
      await expect(page.getByRole("button", { name: "Previous" })).toBeDisabled();
      await expectFits(page);

      await page.getByRole("button", { name: /^Pick / }).first().click();
      await expect(page.getByRole("button", { name: /^Un-pick / })).toHaveCount(1);

      await page.getByRole("button", { name: "Next" }).click();
      await expect(page).toHaveURL(/\/culling\/review\/2$/);
      await expect(page.getByText(/^Burst 2 of \d+$/)).toBeVisible();
      await page.keyboard.press("ArrowRight");
      await expect(page).toHaveURL(/\/culling\/review\/3$/);
      await page.keyboard.press("ArrowLeft");
      await expect(page).toHaveURL(/\/culling\/review\/2$/);
      await swipe(300, 60);
      await expect(page).toHaveURL(/\/culling\/review\/3$/);
      await swipe(60, 300);
      await expect(page).toHaveURL(/\/culling\/review\/2$/);

      await page.getByRole("button", { name: "Previous" }).click();
      await expect(page).toHaveURL(/\/culling\/review\/1$/);
      await expect(page.getByRole("button", { name: /^Un-pick / })).toHaveCount(1);

      await page.getByRole("link", { name: /^Open / }).first().click();
      const openPhoto = page.getByRole("heading", { level: 1 });
      const first = await openPhoto.textContent();
      await swipe(300, 60);
      await expect(openPhoto).not.toHaveText(first!);
      await swipe(60, 300);
      await expect(openPhoto).toHaveText(first!);
      await expectFits(page);

      await page.goto("/culling/review/1");
      await page.getByRole("button", { name: /^Un-pick / }).click();
      await expect(page.getByRole("button", { name: /^Un-pick / })).toHaveCount(0);
    });

    test("Next from an unreviewed Burst with no Picks asks to mark it reviewed", async ({ page, request }) => {
      const listed = async () =>
        ((await (await request.get("/api/culling/bursts")).json()) as { bursts: { number: number; reviewed: boolean }[] }).bursts;
      await page.goto("/culling");
      await page.getByRole("button", { name: "Scan" }).click();
      await expect(page.getByRole("status")).toContainText("Scan complete");
      const bursts = await listed();
      const target = bursts.filter((b) => !b.reviewed && b.number > 1 && b.number < bursts.length).pop();
      test.skip(!target, "no unreviewed Burst left by earlier runs");
      const n = target!.number;
      const at = (k: number) => new RegExp(`/culling/review/${k}$`);
      const prompt = page.getByRole("dialog", { name: "No pictures selected. Mark as reviewed?" });
      const reviewedNow = async () => (await listed()).find((b) => b.number === n)!.reviewed;
      const swipeLeft = async () => {
        const box = (await page.getByRole("heading", { level: 1 }).boundingBox())!;
        await page.mouse.move(300, box.y + 5);
        await page.mouse.down();
        await page.mouse.move(60, box.y + 5, { steps: 5 });
        await page.mouse.up();
      };

      await page.goto(`/culling/review/${n}`);
      await page.getByRole("button", { name: "Previous" }).click();
      await expect(page).toHaveURL(at(n - 1));
      await expect(prompt).toBeHidden();

      await page.goto(`/culling/review/${n}`);
      await page.getByRole("button", { name: "Next" }).click();
      await expect(prompt).toBeVisible();
      await expect(page).toHaveURL(at(n));
      await expectFits(page, prompt);
      for (const name of ["Mark reviewed", "Skip"]) {
        expect((await prompt.getByRole("button", { name }).boundingBox())?.height).toBeGreaterThanOrEqual(44);
      }
      await prompt.getByRole("button", { name: "Skip" }).click();
      await expect(page).toHaveURL(at(n + 1));
      expect(await reviewedNow()).toBe(false);

      await page.goto(`/culling/review/${n}`);
      await expect(page.getByText(new RegExp(`^Burst ${n} of \\d+$`))).toBeVisible();
      await page.keyboard.press("ArrowRight");
      await expect(prompt).toBeVisible();
      await prompt.getByRole("button", { name: "Skip" }).click();
      await expect(page).toHaveURL(at(n + 1));

      await page.goto(`/culling/review/${n}`);
      await expect(page.getByText(new RegExp(`^Burst ${n} of \\d+$`))).toBeVisible();
      await swipeLeft();
      await expect(prompt).toBeVisible();
      await prompt.getByRole("button", { name: "Mark reviewed" }).click();
      await expect(page).toHaveURL(at(n + 1));
      expect(await reviewedNow()).toBe(true);

      await page.goto(`/culling/review/${n}`);
      await page.getByRole("button", { name: "Next" }).click();
      await expect(page).toHaveURL(at(n + 1));
      await expect(prompt).toBeHidden();
    });

    test("Next on the last unreviewed Burst asks to mark it reviewed and returns to the overview", async ({ page, request }) => {
      await seedNewLastBurst(request, `last-${width}.ARW`, `2024:05:02 ${width === 360 ? "01" : "02"}:00:00`);
      const bursts = ((await (await request.get("/api/culling/bursts")).json()) as { bursts: { number: number; reviewed: boolean }[] }).bursts;
      const n = bursts.length;
      const prompt = page.getByRole("dialog", { name: "No pictures selected. Mark as reviewed?" });
      const next = page.getByRole("button", { name: "Next" });

      await page.goto(`/culling/review/${n}`);
      await expect(page.getByText(`Burst ${n} of ${n}`)).toBeVisible();
      await expect(next).toBeEnabled();
      await next.click();
      await expect(prompt).toBeVisible();
      await expectFits(page, prompt);
      await prompt.getByRole("button", { name: "Skip" }).click();
      await expect(page).toHaveURL(/\/culling$/);
      await expect(page.getByRole("link", { name: new RegExp(`Burst ${n}\\b.*Unreviewed`) })).toBeVisible();

      await page.goto(`/culling/review/${n}`);
      await next.click();
      await prompt.getByRole("button", { name: "Mark reviewed" }).click();
      await expect(page).toHaveURL(/\/culling$/);
      await expect(page.getByRole("link", { name: new RegExp(`Burst ${n}\\b.*Reviewed`) })).toBeVisible();

      await page.goto(`/culling/review/${n}`);
      await expect(next).toBeDisabled();
    });

    test("an out-of-range Burst number returns to the overview", async ({ page }) => {
      await page.goto("/culling");
      await page.getByRole("button", { name: "Scan" }).click();
      await expect(page.getByRole("status")).toContainText("Scan complete");
      await page.goto("/culling/review/999");
      await expect(page).toHaveURL(/\/culling$/);
    });

    test("new bundle dialog fits", async ({ page }) => {
      await page.goto("/files");
      await page.getByRole("button", { name: "New Bundle" }).click();
      await expect(page.getByRole("dialog")).toBeVisible();
      await expectFits(page);
    });

    test("new bundle dialog with long paths pending fits", async ({ page }) => {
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
      await expectFits(page, dialog);
    });

    test("uploading from the dialog saves a bundle", async ({ page }) => {
      const name = `uploaded-${width}`;
      await page.goto("/files");
      await page.getByRole("button", { name: "New Bundle" }).click();
      const dialog = page.getByRole("dialog", { name: "New Bundle" });
      await dialog.locator("input[type=file]:not([webkitdirectory])").setInputFiles({
        name: "upload.txt",
        mimeType: "text/plain",
        buffer: Buffer.from("payload"),
      });
      await dialog.getByLabel("Bundle name").fill(name);
      await dialog.getByRole("button", { name: "Save Bundle" }).click();
      await expect(dialog).toBeHidden();
      await expect(page.getByRole("button", { name: `Actions for ${name}` })).toBeVisible();
    });
  });
}

test.describe("below md", () => {
  test.use({ viewport: { width: 390, height } });

  test("hamburger opens the drawer and choosing a link closes it and navigates", async ({ page }) => {
    await page.goto("/");
    await expect(nav(page).getByRole("link", { name: "Percentage Calculator" })).toBeHidden();
    await page.getByRole("button", { name: "Open menu" }).click();
    await nav(page).getByRole("link", { name: "Percentage Calculator" }).click();
    await expect(page).toHaveURL(/\/percentage-calculator$/);
    await expect(nav(page).getByRole("link", { name: "Percentage Calculator" })).toBeHidden();
  });

  test("drawer is a named modal dialog with an inert background", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("button", { name: "Open menu" }).click();
    const drawer = page.getByRole("dialog", { name: "Main menu" });
    await expect(drawer).toBeVisible();
    await expect(drawer).toHaveAttribute("aria-modal", "true");
    await expect(page.locator("main")).toHaveAttribute("inert", "");
    await expect(page.locator("header")).toHaveAttribute("inert", "");
  });

  test("close button dismisses the drawer without navigating and returns focus to the hamburger", async ({ page }) => {
    await page.goto("/");
    const hamburger = page.getByRole("button", { name: "Open menu" });
    await hamburger.click();
    await expect(nav(page).getByRole("link", { name: "Snippets" })).toBeVisible();
    await page.getByRole("button", { name: "Close menu" }).click();
    await expect(nav(page).getByRole("link", { name: "Snippets" })).toBeHidden();
    await expect(page).toHaveURL(/\/$/);
    await expect(hamburger).toBeFocused();
  });

  test("escape dismisses the drawer and returns focus to the hamburger", async ({ page }) => {
    await page.goto("/");
    const hamburger = page.getByRole("button", { name: "Open menu" });
    await hamburger.click();
    await page.keyboard.press("Escape");
    await expect(nav(page).getByRole("link", { name: "Snippets" })).toBeHidden();
    await expect(hamburger).toBeFocused();
  });
});

test.describe("at md and above", () => {
  test.use({ viewport: { width: 768, height } });

  test("sidebar is visible and there is no hamburger", async ({ page }) => {
    await page.goto("/");
    await expect(nav(page).getByRole("link", { name: "Snippets" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Open menu" })).toBeHidden();
  });
});

test("culling is offered in navigation and on the home page when the data directory is set", async ({ page }) => {
  await page.setViewportSize({ width: 1024, height });
  await page.goto("/");
  await expect(nav(page).getByRole("link", { name: "Culling" })).toBeVisible();
  await expect(page.getByRole("main").getByRole("link", { name: /Culling/ })).toBeVisible();
  await page.goto("/culling");
  await expect(page.getByRole("heading", { name: "Culling" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Scan" })).toBeVisible();
});
