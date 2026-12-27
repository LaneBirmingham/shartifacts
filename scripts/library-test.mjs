// The library and the apps page on a store with a history, in Chrome: days, projects,
// release stacks, what is new, the public link switch, and quiet apps folding away. The
// store is written to disk with its dates before the server starts, which the API cannot do.
// Run with `npm run test:library`.
import { chromium, expect } from "@playwright/test";
import { spawn, spawnSync } from "node:child_process";
import { mkdtemp, mkdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import assert from "node:assert/strict";

const dir = await mkdtemp(path.join(tmpdir(), "shartifacts-library-"));
const binary = path.join(dir, "shartifacts");
assert.equal(spawnSync("go", ["build", "-o", binary, "."], { stdio: "inherit" }).status, 0);
const data = path.join(dir, "data");
const port = 18000 + Math.floor(Math.random() * 10000);
const base = `http://127.0.0.1:${port}`;

// Noon, some days ago: a date no run of this test sees move across midnight.
const noon = (days) => {
  const now = new Date();
  return new Date(now.getFullYear(), now.getMonth(), now.getDate() - days, 12).toISOString();
};
const hex = (n, prefix) => prefix + n.toString(16).padStart(24 - prefix.length, "0");
let count = 0;
async function artifact(title, days, tags = [], kind = "html") {
  const id = hex(++count, "a");
  const at = noon(days);
  const content = kind === "file" ? JSON.stringify({ url: `/media/${"0".repeat(64)}.zip`, name: `${title}.zip` }) : `<h1>${title}</h1>`;
  await writeFile(path.join(data, `${id}.json`), JSON.stringify({ id, created_at: at, tags, revisions: [{ version: 1, title, kind, content, note: "", created_at: at }] }));
  return id;
}
async function app(name, days, more = {}) {
  const id = hex(++count, "b");
  const at = noon(days);
  const live = more.live ?? 1;
  const deployments = Array.from({ length: live }, (_, i) => ({ version: i + 1, created_at: at, status: "ready", files: 1, bytes: 1, frontend: true }));
  await mkdir(path.join(data, "apps", id), { recursive: true });
  await writeFile(path.join(data, "apps", id, "app.json"), JSON.stringify({ id, name, created_at: at, updated_at: at, live, deployments, ...more }));
  return id;
}

let server, browser;
try {
  await mkdir(data, { recursive: true });
  await artifact("Rocket: launch report", 40, ["rocket", "report"]);
  await artifact("Rocket: engine options", 41, ["rockets", "options"]);
  await artifact("Rocket: fuel table", 42, ["rocket"]);
  await artifact("Rocket 1.2.0 APK", 43, ["rocket"], "file");
  await artifact("Rocket 1.3.0 APK", 42, ["rocket"], "file");
  await artifact("Rocket 1.4.0 APK", 1, ["rocket"], "file");
  // Tagged for a project outright, though nothing else about it says so.
  await artifact("Budget for the winter", 44, ["report", "project-rocket"]);
  const fresh = await artifact("A new idea", 0, ["report"]);
  for (let i = 0; i < 30; i++) await artifact(`Older page ${i}`, 60 + i);
  await app("Daily driver", 90, { live: 5 });
  await app("Pinned tool", 90, { pinned: true });
  await app("Just made", 2);
  for (const name of ["Demo one", "Demo two", "Demo three"]) await app(name, 90);

  server = spawn(binary, ["-listen", `127.0.0.1:${port}`, "-data", data, "-share-origin", `http://share.localhost:${port}`, "-share-listen", "off"], { stdio: ["ignore", "ignore", "inherit"] });
  for (let i = 0; ; i++) {
    if (server.exitCode !== null || i > 100) throw new Error("Server did not start");
    if (await fetch(base + "/healthz").then((r) => r.ok, () => false)) break;
    await new Promise((r) => setTimeout(r, 100));
  }
  browser = await chromium.launch({
    headless: true,
    ...(process.env.CHROME_PATH
      ? { executablePath: process.env.CHROME_PATH }
      : process.platform === "darwin"
        ? { executablePath: "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" }
        : {}),
  });
  await mkdir("test-results", { recursive: true });
  const errors = [];
  // A browser that last looked a week ago.
  const open = async (viewport) => {
    const context = await browser.newContext({ viewport });
    await context.addInitScript((since) => {
      if (window === top && !localStorage.getItem("shartifacts.seen")) localStorage.setItem("shartifacts.seen", JSON.stringify({ since, versions: {} }));
    }, noon(7));
    const page = await context.newPage();
    page.on("pageerror", (e) => errors.push(e.message));
    return page;
  };

  const wide = async () => {
    const page = await open({ width: 1280, height: 800 });
    await page.goto(base + "/artifacts");
    const rows = page.locator("#library .library-item");
    // Days are headings, and a release's earlier builds fold under the newest.
    await expect(page.locator("#library h2.day")).toHaveText(["Today", "Yesterday", "Earlier"]);
    await expect(rows.first()).toContainText("A new idea");
    await expect(rows.nth(1)).toContainText("Rocket 1.4.0 APK");
    const builds = page.locator(".build-toggle");
    await expect(builds).toHaveText("2 earlier builds");
    await expect(rows.filter({ hasText: "1.3.0" })).toHaveCount(0);
    await builds.click();
    await expect(page.locator(".build-toggle")).toHaveAttribute("aria-expanded", "true");
    await expect(rows.filter({ hasText: /Rocket 1\.[23]\.0/ })).toHaveText([/1\.3\.0/, /1\.2\.0/]);
    // The middle has the latest pages and the projects: singular and plural tags are one,
    // and a project- tag puts an artifact in it whatever its title.
    await expect(page.locator(".gallery-card").first()).toContainText("A new idea");
    const project = page.locator(".project-head", { hasText: "Rocket" });
    await expect(project.locator(".count")).toHaveText("7");
    await page.screenshot({ path: "test-results/library-home.png" });
    await project.click();
    await expect(rows.filter({ hasText: "Budget for the winter" })).toBeVisible();
    await expect(rows.filter({ hasText: "A new idea" })).toHaveCount(0);
    await project.click();
    // New: changed since this browser was last here, until it is opened.
    await expect(page.locator("#library .new-dot")).toHaveCount(2);
    await rows.first().click();
    await expect(page.locator("#artifact-name")).toHaveText("A new idea");
    await expect(page.locator("#sidebar")).toBeHidden();
    await page.locator("#toggle-library").click();
    await expect(page.locator("#library .new-dot")).toHaveCount(1);
    // The library stays as it was left: beside the artifact, or out of its way.
    await page.reload();
    await expect(page.locator("#sidebar")).toBeVisible();
    await page.locator("#toggle-library").click();
    await expect(page.locator("#sidebar")).toBeHidden();
    // One switch makes a public link that follows the newest version, and takes it away.
    const shares = async () => (await (await fetch(`${base}/api/artifacts/${fresh}/shares`)).json()).shares;
    await page.locator("#share-toggle").click();
    const link = page.getByRole("switch", { name: /Public link/ });
    await expect(page.locator("#share-public-state")).toHaveText("Off");
    await page.waitForTimeout(200); // the menu is over the preview (frameInteractive in browser-test.mjs)
    await link.click();
    await expect(link).toHaveAttribute("aria-checked", "true");
    const [made] = await shares();
    assert.equal(made.version, 0);
    page.once("dialog", (d) => d.dismiss());
    await link.click();
    await expect(link).toBeEnabled();
    assert.equal((await shares()).length, 1, "dismissing keeps the link");
    page.once("dialog", (d) => d.accept());
    await link.click();
    await expect(link).toHaveAttribute("aria-checked", "false");
    assert.equal((await shares()).length, 0);
  };

  const narrow = async () => {
    const page = await open({ width: 780, height: 780 });
    await page.goto(base + "/artifacts");
    // Home is the list itself; nothing of the wide layout shows.
    await expect(page.locator(".workspace")).toBeHidden();
    await page.locator("#project-chips button", { hasText: "Rocket" }).click();
    await expect(page.locator("#library .library-item").filter({ hasText: "Older page" })).toHaveCount(0);
    await page.locator("#project-chips button", { hasText: "All" }).click();
    // Going back from an artifact returns to the same place in the list.
    const deep = page.locator("#library .library-item", { hasText: "Older page 25" });
    await deep.scrollIntoViewIfNeeded();
    const at = await page.evaluate(() => scrollY);
    assert.ok(at > 300, "the page scrolls");
    await deep.click();
    await expect(page.locator("#sidebar")).toBeHidden();
    await page.locator(".back-link").click();
    await expect(deep).toBeInViewport();
    assert.ok(Math.abs((await page.evaluate(() => scrollY)) - at) < 60, "back to the same place");
  };

  const apps = async () => {
    const page = await open({ width: 390, height: 844 });
    await page.goto(base + "/");
    const main = page.locator("#app-grid .app-card");
    await expect(main).toHaveCount(3);
    await expect(main.first()).toContainText("Pinned tool");
    await expect(page.locator("#quiet-count")).toHaveText("3");
    await expect(page.locator("#quiet-grid")).toBeHidden();
    await expect(page.getByRole("tablist")).toBeHidden();
    await page.locator("#quiet-apps summary").click();
    await page.screenshot({ path: "test-results/library-apps.png", fullPage: true });
    // One that gets opened comes back to the grid; two are too few to fold away.
    await page.locator("#quiet-grid .app-card", { hasText: "Demo two" }).click();
    await expect(page).toHaveURL(/\/apps\/b/);
    await page.getByRole("tab", { name: "Apps" }).click();
    await expect(main).toHaveCount(6);
    await expect(page.locator("#quiet-apps")).toBeHidden();
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "overflow");
  };

  await Promise.all([wide(), narrow(), apps()]);
  assert.deepEqual(errors, [], "browser errors");
  console.log("PASS: the library by day, release stacks, projects (stemmed tags, project- tags), what is new, the library beside an artifact, the public link switch, the list as home on narrow windows with its place kept, and quiet apps folding away.");
} finally {
  await browser?.close();
  server?.kill("SIGTERM");
  await rm(dir, { recursive: true, force: true });
}
