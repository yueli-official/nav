import { test, expect, type APIRequestContext } from "@playwright/test";
import type { NavigationResponse } from "../../app/types/navigation";

async function loadDirectory(request: APIRequestContext) {
  const response = await request.get("/api/navigation");
  expect(response.ok()).toBeTruthy();
  const catalog = await response.json() as NavigationResponse;
  const category = catalog.categories.find(category => category.groups.some(group => group.items.length));
  const group = category?.groups.find(group => group.items.length);
  const item = group?.items[0];
  if (!category || !group || !item) throw new Error("公开目录需要至少一个已收录网站的主题");
  const items = catalog.categories.flatMap(category => category.groups.flatMap(group => group.items));
  const popular = items.filter(item => item.clickCount > 0).sort((a, b) => b.clickCount - a.clickCount)[0];
  return { category, group, item, popular };
}

test("首页和分类页搜索目录网站，键盘直达并记录点击", async ({ page, request }) => {
  const { category, item, popular } = await loadDirectory(request);
  await page.goto("/");
  const directory = page.getByRole("region", { name: "网站目录" });
  await expect(directory.getByRole("link").filter({ has: page.getByText(item.title, { exact: true }) }).first()).toHaveAttribute("href", item.url);
  const search = page.getByRole("textbox", { name: "搜索网站" });
  await search.fill(item.title);
  const results = page.getByRole("region", { name: "搜索结果" });
  const first = results.getByRole("link").first();
  await expect(first).toHaveAttribute("href", item.url);
  await search.dispatchEvent("compositionstart");
  await search.press("Enter");
  await expect(search).toBeFocused();
  await search.dispatchEvent("compositionend");
  await search.press("Enter");
  await expect(first).toBeFocused();
  await search.fill("不存在的网站abcdef");
  await expect(results.getByRole("status")).toBeVisible();
  await page.getByRole("button", { name: "清空搜索" }).click();
  await expect(search).toBeFocused();
  await expect(directory).toBeVisible();

  await page.goto(`/categories/${encodeURIComponent(category.id)}`, { waitUntil: "networkidle" });
  await page.keyboard.press("Control+k");
  const dialog = page.getByRole("dialog", { name: "搜索网站" });
  await expect(dialog).toBeVisible();
  const links = dialog.getByRole("link");
  if (popular) await expect(links.first()).toHaveAttribute("href", popular.url);
  else await expect(links).toHaveCount(0);

  const fullWidthURL = item.url.replace(/[!-~]/g, char => String.fromCharCode(char.charCodeAt(0) + 0xfee0));
  await dialog.getByRole("textbox").fill(fullWidthURL);
  await expect(links.first()).toHaveAttribute("href", item.url);
  await page.route("**/*", route => route.request().isNavigationRequest()
    ? route.fulfill({ body: "Destination" })
    : route.continue());
  const clickPath = `/api/links/${encodeURIComponent(item.id)}/click`;
  await page.route("**/api/links/*/click", route => route.fulfill({ status: 204 }));
  const click = page.waitForRequest(request => request.method() === "POST" && new URL(request.url()).pathname === clickPath);
  await dialog.getByRole("textbox").press("Enter");
  await click;
  await expect(page).toHaveURL(new URL(item.url).href);
});

test("既有分类和主题直达、刷新及返回入口", async ({ page, request }) => {
  const { category, group } = await loadDirectory(request);
  const path = `/categories/${encodeURIComponent(category.id)}`;
  await page.goto(path);
  await expect(page.getByRole("heading", { name: category.title, exact: true })).toBeVisible();
  await page.getByRole("navigation", { name: "主题导航" }).getByRole("link", { name: group.title, exact: true }).click();
  await expect(page).toHaveURL(/group=/);
  await page.reload();
  await expect(page.getByRole("heading", { name: group.title, exact: true })).toBeVisible();
  await page.goBack();
  await expect(page).toHaveURL(new RegExp(`${path}$`));
  await page.goForward();
  await expect(page).toHaveURL(/group=/);
  await page.goto(`/?category=${encodeURIComponent(category.id)}`);
  await expect(page).toHaveURL(new RegExp(`${path}$`));
  await page.getByRole("navigation", { name: "面包屑" }).getByRole("link", { name: "网站导航" }).click();
  await expect(page).toHaveURL(/\/#categories$/);
  await expect(page.getByRole("region", { name: "网站目录" })).toBeVisible();
  await page.goto("/navigation");
  await expect(page).toHaveURL(/\/#categories$/);
  expect((await page.goto("/categories/not-a-real-category"))?.status()).toBe(404);
});

test("网站卡片和九宫格在窄屏、桌面与明暗主题可用", async ({ page }, testInfo) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  for (const width of [390, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    for (const theme of ["light", "dark"]) {
      await page.goto("/");
      const directory = page.getByRole("region", { name: "网站目录" });
      await expect(directory).toBeVisible();
      const html = page.locator("html");
      if (!(await html.evaluate((element, theme) => element.classList.contains(theme), theme))) {
        await page.getByRole("button", { name: "切换颜色模式" }).click();
      }
      await expect(html).toHaveClass(new RegExp(`(^| )${theme}( |$)`));
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
      await directory.locator("img").evaluateAll(async (images) => {
        await Promise.race([
          Promise.allSettled(images.map((image) => image.decode())),
          new Promise((resolve) => setTimeout(resolve, 3000)),
        ]);
      });
      await page.screenshot({ path: testInfo.outputPath(`directory-${width}-${theme}.png`), fullPage: true, animations: "disabled" });
    }
  }
  const response = page.waitForResponse("**/shared/site-launcher/v1.json");
  await page.getByRole("button", { name: "快捷入口" }).click();
  const { sites } = await (await response).json() as { sites: { name: string; url: string }[] };
  const site = sites[0];
  if (!site) throw new Error("共享快捷入口目录中缺少网站");
  const launcher = page.getByRole("region", { name: "快捷入口" });
  await expect(launcher.getByRole("link", { name: site.name, exact: true })).toHaveAttribute("href", site.url);
  await page.keyboard.press("Escape");
  await expect(launcher).toBeHidden();
  expect(errors).toEqual([]);
});
