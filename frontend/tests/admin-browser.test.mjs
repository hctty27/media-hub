import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { after, before, test } from "node:test";
import { chromium, webkit } from "playwright";

const base = "http://127.0.0.1:4178";
let server;
before(async () => {
  server = spawn(process.execPath, ["node_modules/vite/bin/vite.js", "preview", "--host", "127.0.0.1", "--port", "4178", "--strictPort"], { stdio: "inherit" });
  for (let i = 0; i < 80; i++) {
    try { if ((await fetch(base + "/admin")).ok) return; } catch {}
    await new Promise(resolve => setTimeout(resolve, 250));
  }
  throw new Error("Preview server did not start");
});
after(async () => {
  if (server && server.exitCode === null && server.signalCode === null) {
    const exited = once(server, "exit");
    server.kill();
    await exited;
  }
});

const fixture = (id, title) => ({
  id, slug: id, title, description: "Synthetic test resource", category: "测试分类", category_ids: [2], category_names: ["测试分类"],
  published: false, featured: false, views: 0, created_at: "2026-01-01T00:00:00Z",
  asset_count: 1, image_count: 1, video_count: 0
});
const first = "11111111-1111-4111-8111-111111111111";
const second = "22222222-2222-4222-8222-222222222222";

for (const [name, engine, viewport] of [
  ["mobile Chromium", chromium, { width: 360, height: 800 }],
  ["mobile WebKit", webkit, { width: 390, height: 844 }],
  ["desktop Chromium", chromium, { width: 1280, height: 800 }],
]) {
  test(name + " admin interactions", { timeout: 90000 }, async () => {
    const browser = await engine.launch();
    try {
      const page = await browser.newPage({ viewport, hasTouch: viewport.width < 1000 });
      const errors = [];
      const items = [fixture(first, "测试资源一"), fixture(second, "测试资源二")];
      const batches = [];
      const saves = [];
      let expire = false;
      page.on("pageerror", error => errors.push(error.message));
      await page.route("**/api/admin/**", async route => {
        const req = route.request();
        const url = new URL(req.url());
        const path = url.pathname.slice("/api/admin".length);
        const reply = (json, status=200) => route.fulfill({ status, json });
        if (path === "/me") return reply({ authenticated: true });
        if (path === "/drive/status") return reply({ connected: true, configured: true, root_folder_id: "fixture" });
        if (path === "/sync/status") return reply({ running: false, resources: 2, assets: 2 });
        if (path === "/performance") return reply({ average_upstream_ms: 0, active: 0, bytes: 0, errors: 0, cache_hits: 0, cache_misses: 0, upstream_requests: 0, media_requests: 0, rate_limits: 0, token_refreshes: 0, cache_bytes: 0 });
        if (path === "/category-tree") return reply({ items: [
          { id: 1, parent_id: null, level: 1, name: "内容类型", count: 2, enabled: true, sort_order: 0 },
          { id: 2, parent_id: 1, level: 2, name: "测试分类", count: 2, enabled: true, sort_order: 0 },
          { id: 3, parent_id: 1, level: 2, name: "新分类", count: 1, enabled: true, sort_order: 1 }
        ] });
        if (path === "/resources" && req.method() === "GET") return reply({ items, total: items.length, limit: 30, offset: 0 });
        if (path === "/resources/batch" && req.method() === "PATCH") {
          batches.push(req.postDataJSON());
          return reply({ updated: batches.at(-1).ids.length });
        }
        if (path.startsWith("/resources/")) {
          const item = items.find(x => path === "/resources/" + x.id);
          if (!item) return reply({ error: "missing" }, 404);
          if (req.method() === "PATCH") {
            saves.push({ id: item.id, ...req.postDataJSON() });
            Object.assign(item, req.postDataJSON());
            return reply({ updated: true });
          }
          if (expire) return reply({ error: "admin session expired" }, 401);
          const content_url = "/api/admin/assets/" + item.id + "/content";
          return reply({ ...item, tags: [item.category], assets: [{ id: item.id, name: "fixture.svg", mime_type: "image/svg+xml", size_bytes: 100, width: 64, height: 64, duration_ms: 0, content_url, thumbnail_url: content_url + "?thumbnail=1" }] });
        }
        if (path.startsWith("/assets/")) return route.fulfill({ contentType: "image/svg+xml", body: '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><rect width="64" height="64" fill="#888"/></svg>' });
        return reply({ error: "unexpected request " + path }, 404);
      });
      await page.goto(base + "/admin?tab=resources");
      const mobile = viewport.width < 1000;
      const list = page.locator(mobile ? ".admin-mobile-library" : ".admin-table");
      await list.waitFor();
      if (mobile) await page.locator(".admin-bottom-nav").waitFor();
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), "horizontal viewport overflow");
      await list.getByRole("button", { name: "预览", exact: true }).first().click();
      const drawer = page.locator(".admin-drawer");
      await drawer.getByRole("heading", { name: "测试资源一", exact: true }).waitFor();
      assert.ok(await drawer.locator(".admin-preview-note").isVisible());
      await drawer.locator(".admin-preview-tile").first().click();
      await drawer.locator(".admin-preview-player img").waitFor();
      await drawer.getByRole("button", { name: "编辑信息", exact: true }).click();
      const title = drawer.getByRole("textbox", { name: "资源标题" });
      await title.fill("未保存修改");
      page.once("dialog", dialog => dialog.dismiss());
      await drawer.getByRole("button", { name: "下一条", exact: true }).click();
      assert.equal(await title.inputValue(), "未保存修改");
      await drawer.getByRole("checkbox", { name: "新分类", exact: true }).check();
      await drawer.getByRole("button", { name: "保存并下一条", exact: true }).click();
      await drawer.getByRole("heading", { name: "测试资源二", exact: true }).waitFor();
      assert.equal(saves.length, 1);
      assert.equal(saves[0].id, first);
      assert.deepEqual(saves[0].category_ids, [2,3]);
      assert.equal(saves[0].published, false);
      await drawer.getByRole("button", { name: "关闭编辑" }).click();
      await drawer.waitFor({ state: "hidden" });
      await page.getByRole("checkbox", { name: "选择当前页全部资源" }).check();
      await page.locator(".admin-batchbar").getByRole("button", { name: "分类", exact: true }).click();
      const confirm = page.locator(".admin-confirm").filter({ hasText: "批量修改分类" });
      await confirm.getByRole("checkbox", { name: "新分类", exact: true }).check();
      await confirm.getByRole("button", { name: "确认修改分类", exact: true }).click();
      await page.waitForFunction(() => !document.querySelector(".admin-confirm[open]"));
      await page.getByText("已更新 2 条资源。", { exact: false }).waitFor();
      await page.locator(".admin-batchbar").waitFor({ state: "hidden" });
      assert.equal(batches.length, 1);
      assert.deepEqual(batches[0].ids.sort(), [first, second].sort());
      assert.deepEqual(batches[0].category_ids, [3]);
      assert.equal(batches[0].category_mode, "add");
      expire = true;
      await list.getByRole("button", { name: "预览", exact: true }).first().click();
      await page.locator(".admin-login-screen").waitFor();
      assert.ok(await page.getByText("登录已失效，请重新登录。", { exact: true }).isVisible());
      assert.deepEqual(errors, []);
    } finally { await browser.close(); }
  });
}
