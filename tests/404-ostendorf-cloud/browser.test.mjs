// SPDX-License-Identifier: Apache-2.0
import assert from "node:assert/strict";
import { execFile, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, before, describe, test } from "node:test";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";
import { chromium } from "playwright";

const run = promisify(execFile);
const here = fileURLToPath(new URL(".", import.meta.url));
const key = "browser-test-key";
const marker = "synthetic-query-marker";
const recipient = "reports@example.com";
const visit = `/?host=shop.example.com&path=/a+b&c%2Fd?token=${marker}`;
const address = "shop.example.com/a+b&c%2Fd";
const headings = {
  "de-DE": "Hier gibt es nichts zu sehen",
  "en-US": "Nothing to see here",
};
const reports = {
  "de-DE": "Fehlende Weiterleitung melden",
  "en-US": "Report a missing redirect",
};
const photos = { bright: "#fff", dark: "#000" };

let directory;
let browser;
let api;
let full;
let bare;
const logs = [];

const freePort = async () => {
  const server = createServer().listen(0, "127.0.0.1");
  await once(server, "listening");
  const { port } = server.address();
  server.close();
  await once(server, "close");
  return port;
};

const startPage = async (env) => {
  const port = await freePort();
  const child = spawn(join(here, ".bin/404-ostendorf-cloud"), {
    env: { LISTEN_ADDR: `127.0.0.1:${port}`, ...env },
    stdio: ["ignore", "pipe", "pipe"],
  });
  for (const stream of [child.stdout, child.stderr]) {
    stream.on("data", (data) => logs.push(data.toString()));
  }
  const url = `http://127.0.0.1:${port}`;
  const deadline = Date.now() + 10_000;
  while (true) {
    try {
      if ((await fetch(url + "/healthz")).ok) return { child, url };
    } catch (error) {
      if (Date.now() > deadline) throw error;
    }
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
};

const showPhoto = async (context, color) => {
  await context.route(/^https:/, (route) => {
    if (!color || !route.request().url().startsWith("https://images.unsplash.com/")) {
      return route.abort();
    }
    return route.fulfill({
      contentType: "image/svg+xml",
      body: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16"><rect width="24" height="16" fill="${color}"/></svg>`,
    });
  });
};

const openPage = async (t, { path = visit, photo = photos.dark, server = full, ...options } = {}) => {
  const context = await browser.newContext({
    locale: "en-US",
    viewport: { width: 1440, height: 900 },
    ...options,
  });
  t.after(() => context.close());
  await showPhoto(context, photo);
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (error) => errors.push(error));
  t.after(() => assert.deepEqual(errors, []));
  const response = await page.goto(server.url + path);
  assert.equal(response.status(), 404);
  return page;
};

const mailOf = async (page) => {
  const href = await page.locator(".report").getAttribute("href");
  const mail = new URL(href);
  assert.equal(mail.protocol + mail.pathname, "mailto:" + recipient);
  const fields = mail.search.slice(1).split("&").map((field) => field.split("="));
  assert.deepEqual(
    fields.map(([name]) => name),
    ["subject", "body"],
  );
  return Object.fromEntries(
    fields.map(([name, value]) => [name, decodeURIComponent(value)]),
  );
};

const scheme = (page) =>
  page.evaluate(() => getComputedStyle(document.body).backgroundColor);
const light = "rgb(238, 242, 247)";
const dark = "rgb(15, 23, 32)";
const tile = (page) =>
  page.locator("nav .person").evaluate((element) => {
    const { fill, stroke } = getComputedStyle(element);
    return { fill, stroke };
  });
const tiles = {
  [light]: { fill: "oklch(0.43 0.12 258)", stroke: "none" },
  [dark]: { fill: "oklch(0.72 0.1 258)", stroke: "none" },
};

before(async () => {
  directory = await mkdtemp(join(tmpdir(), "404-"));
  await writeFile(join(directory, "key"), key);
  api = createServer((request, response) => {
    response.statusCode =
      request.headers.authorization === `Client-ID ${key}` ? 200 : 401;
    response.end(
      JSON.stringify({
        urls: { regular: "https://images.unsplash.com/photo-1?w=1080" },
        links: { html: "https://unsplash.com/photos/1" },
        user: {
          name: "Ada Example",
          links: { html: "https://unsplash.com/@ada" },
        },
      }),
    );
  }).listen(0, "127.0.0.1");
  await once(api, "listening");
  [full, bare, browser] = await Promise.all([
    startPage({
      ALLOWED_DOMAINS: "example.com",
      REPORT_EMAIL: recipient,
      UNSPLASH_ACCESS_KEY_FILE: join(directory, "key"),
      UNSPLASH_API_URL: `http://127.0.0.1:${api.address().port}`,
    }),
    startPage({}),
    chromium.launch(),
  ]);
  // The first request fetches the photo. Requests during the fetch get none.
  assert.match(await (await fetch(full.url)).text(), /Ada Example/);
});

after(async () => {
  await browser?.close();
  for (const server of [full, bare]) server?.child.kill();
  api?.close();
  if (directory) await rm(directory, { recursive: true });
  assert.ok(logs.length > 0);
  for (const secret of [marker, key, recipient, "shop.example.com"]) {
    assert.ok(!logs.join("").includes(secret), secret);
  }
});

describe("the page", { concurrency: 6 }, () => {
  for (const locale of ["de-DE", "en-US"]) {
    test(`${locale} shows and mails the address without scripts`, async (t) => {
      const page = await openPage(t, { locale, javaScriptEnabled: false });
      assert.equal(await page.locator("html").getAttribute("lang"), locale);
      assert.equal(await page.locator("h1").textContent(), headings[locale]);
      assert.equal(await page.locator(".address").textContent(), address);
      assert.equal(await page.locator(".report").textContent(), reports[locale]);
      assert.ok((await mailOf(page)).body.includes(`\r\n${address}\r\n`));
      assert.equal(await page.locator(".controls").isVisible(), false);
      assert.deepEqual(
        await page.locator("nav a, footer > a").evaluateAll((links) => links.map((a) => a.href)),
        [
          "https://simon-ostendorf.de/",
          "https://ostendorf.dev/",
          "https://ostendorf.tech/",
          "https://me.ostendorf.link/",
          "https://status.ostendorf.cloud/",
          "https://simon-ostendorf.de/imprint",
          "https://simon-ostendorf.de/privacy",
        ],
      );
      assert.ok(!(await page.content()).includes(marker));
    });
  }

  test("a language choice changes every text and survives a reload", async (t) => {
    const page = await openPage(t);
    const visible = () => page.locator("body").innerText();
    const before = (await visible()).split("\n");
    await page.click("#language");
    await page.getByRole("menuitemradio", { name: "Deutsch" }).click();
    for (const step of ["choice", "reload"]) {
      if (step === "reload") await page.reload();
      assert.equal(await page.locator("html").getAttribute("lang"), "de-DE");
      assert.equal(await page.locator("h1").textContent(), headings["de-DE"]);
      assert.match((await mailOf(page)).subject, /^Fehlende Weiterleitung$/);
      assert.ok(await page.getByRole("button", { name: "Sprache: Deutsch" }).isVisible());
      assert.ok(await page.getByRole("button", { name: "Farbschema" }).isVisible());
      assert.ok(await page.locator("#language .choice-de").isVisible());
      assert.equal(await page.locator("#language .choice-en").isVisible(), false);
      assert.ok(await page.getByRole("navigation", { name: "Weitere Seiten" }).isVisible());
      const kept = new Set([
        "ostendorf.cloud", "404", address, "simon-ostendorf.de", "ostendorf.dev",
        "ostendorf.tech", "me.ostendorf.link", "status.ostendorf.cloud", "",
      ]);
      const text = await visible();
      for (const line of before.filter((entry) => !kept.has(entry))) {
        assert.ok(!text.split("\n").includes(line), line);
      }
    }
    assert.deepEqual(await page.context().cookies(), []);
  });

  test("the colors follow the system until a choice is stored", async (t) => {
    const page = await openPage(t, { colorScheme: "light" });
    assert.equal(await scheme(page), light);
    await page.emulateMedia({ colorScheme: "dark" });
    assert.equal(await scheme(page), dark);
    for (const [name, color, stored] of [
      ["Light", light, "light"],
      ["Dark", dark, "dark"],
      ["System", light, null],
    ]) {
      await page.emulateMedia({ colorScheme: name === "Light" ? "dark" : "light" });
      await page.click("#theme");
      await page.getByRole("menuitemradio", { name }).click();
      for (const step of ["choice", "reload"]) {
        if (step === "reload") await page.reload();
        assert.equal(await scheme(page), color, `${name} after ${step}`);
        assert.deepEqual(await tile(page), tiles[color], `${name} after ${step}`);
        assert.equal(await page.evaluate(() => localStorage.getItem("ui-color-mode")), stored);
        assert.ok(await page.locator(`#theme .choice-${name.toLowerCase()}`).isVisible());
        assert.equal(await page.locator("#theme > span:visible").count(), 1);
      }
      await page.click("#theme");
      assert.equal(
        await page.getByRole("menuitemradio", { checked: true }).textContent(),
        name,
      );
      await page.keyboard.press("Escape");
    }
  });

  test("the menus work with the keyboard", async (t) => {
    const page = await openPage(t);
    const focused = () => page.evaluate(() => document.activeElement.value || document.activeElement.id);
    await page.keyboard.press("Tab");
    assert.equal(await focused(), "language");
    await page.keyboard.press("Enter");
    assert.equal(await focused(), "en-US");
    await page.keyboard.press("ArrowDown");
    assert.equal(await focused(), "de-DE");
    await page.keyboard.press("Enter");
    assert.equal(await focused(), "language");
    assert.equal(await page.locator("h1").textContent(), headings["de-DE"]);
    await page.keyboard.press("Tab");
    await page.keyboard.press("ArrowUp");
    assert.equal(await focused(), "system");
    await page.keyboard.press("Home");
    assert.equal(await focused(), "light");
    await page.keyboard.press("Escape");
    assert.equal(await focused(), "theme");
    assert.equal(await page.locator("#theme").getAttribute("aria-expanded"), "false");
    await page.keyboard.press("Space");
    assert.equal(await page.locator("#theme-menu").isVisible(), true);
    await page.keyboard.press("Tab");
    assert.equal(await page.locator("#theme-menu").isVisible(), false);
  });

  test("a click beside an open menu closes it", async (t) => {
    const page = await openPage(t);
    await page.click("#theme");
    await page.click("#language");
    assert.equal(await page.locator("#theme-menu").isVisible(), false);
    await page.click("h1");
    assert.equal(await page.locator("#language-menu").isVisible(), false);
  });

  test("a language choice keeps the server-rendered report destination", async (t) => {
    const page = await openPage(t);
    await page.addInitScript(() => {
      document.addEventListener("DOMContentLoaded", () => {
        const source = document.getElementById("texts");
        const texts = JSON.parse(source.textContent);
        const mail = new URL(texts["de-DE"].mail);
        texts["de-DE"].mail = "https://example.org/" + mail.search;
        source.textContent = JSON.stringify(texts);
      }, { capture: true });
    });
    await page.reload();
    await page.click("#language");
    await page.getByRole("menuitemradio", { name: "Deutsch" }).click();
    const mail = await mailOf(page);
    assert.equal(mail.subject, "Fehlende Weiterleitung");
    assert.ok(mail.body.includes(address));
  });

  test("blocked storage keeps both menus working", async (t) => {
    const context = await browser.newContext({ locale: "en-US" });
    t.after(() => context.close());
    await showPhoto(context);
    await context.addInitScript(() => {
      Object.defineProperty(window, "localStorage", {
        get() {
          throw new DOMException("blocked", "SecurityError");
        },
      });
    });
    const page = await context.newPage();
    await page.goto(full.url + visit);
    await page.click("#language");
    await page.getByRole("menuitemradio", { name: "Deutsch" }).click();
    assert.equal(await page.locator("h1").textContent(), headings["de-DE"]);
    await page.click("#theme");
    await page.getByRole("menuitemradio", { name: "Dunkel" }).click();
    assert.equal(await scheme(page), dark);
  });

  test("a bare visit has no address, and no recipient means no report", async (t) => {
    const page = await openPage(t, { path: "/" });
    assert.equal(await page.locator(".address").count(), 0);
    assert.equal(await page.locator(".report").count(), 1);
    assert.equal(
      (await mailOf(page)).body,
      "Hello,\r\n\r\nI noticed a missing redirect. I tried to open this address:\r\n\r\n",
    );
    const plain = await openPage(t, { server: bare });
    assert.equal(await plain.locator(".address, .report, .photo").count(), 0);
    assert.doesNotMatch(await plain.content(), /shop\.example\.com/);
    assert.equal(await plain.locator("nav a").count(), 5);
  });

  test("a photo that fails to load leaves no icon or frame", async (t) => {
    const page = await openPage(t, { photo: null });
    const corner = await page.screenshot({ clip: { x: 0, y: 0, width: 40, height: 24 } });
    const spread = await page.evaluate(async (source) => {
      const bytes = Uint8Array.from(atob(source), (c) => c.charCodeAt(0));
      const image = await createImageBitmap(new Blob([bytes]));
      const drawing = new OffscreenCanvas(image.width, image.height).getContext("2d");
      drawing.drawImage(image, 0, 0);
      const { data } = drawing.getImageData(0, 0, image.width, image.height);
      const red = data.filter((_, i) => i % 4 === 0);
      return Math.max(...red) - Math.min(...red);
    }, corner.toString("base64"));
    assert.ok(spread <= 3, `brightness differs by ${spread}`);
  });

  test("no request tells another site the address", async (t) => {
    const context = await browser.newContext();
    t.after(() => context.close());
    const requests = [];
    await context.route(/^https:/, async (route) => {
      requests.push({
        url: route.request().url(),
        headers: await route.request().allHeaders(),
      });
      await route.fulfill({ body: "" });
    });
    const page = await context.newPage();
    await page.goto(full.url + visit);
    await page.locator("nav a").first().click();
    await page.waitForURL("https://simon-ostendorf.de/");
    assert.deepEqual(requests.map(({ url }) => url).sort(), [
      "https://images.unsplash.com/photo-1?q=80&w=2400",
      "https://simon-ostendorf.de/",
    ]);
    for (const { headers } of requests) {
      assert.equal(headers.referer, undefined);
    }
  });

  test("every card shows the logo of its site from this server", async (t) => {
    const page = await openPage(t);
    const logos = await page.locator("nav a").evaluateAll((cards) =>
      cards.map((card) => {
        const logo = card.querySelector("img, svg");
        const { width, height } = logo.getBoundingClientRect();
        const source = logo.currentSrc && new URL(logo.currentSrc);
        return {
          site: card.hostname,
          size: [width, height],
          local: !source || source.origin === location.origin,
          file: source && source.pathname,
          drawn: !source || logo.naturalWidth > 0,
        };
      }),
    );
    const files = ["ostendorf.dev", "ostendorf.tech", "me.ostendorf.link", "status.ostendorf.cloud"];
    assert.deepEqual(logos, [
      { site: "simon-ostendorf.de", size: [38, 38], local: true, file: undefined, drawn: true },
      ...files.map((site) => ({
        site,
        size: [38, 38],
        local: true,
        file: `/static/logos/${site}.svg`,
        drawn: true,
      })),
    ]);
  });

  test("the cards stand in one row or one column without overflow", async (t) => {
    const page = await openPage(t, {
      path: "/?host=shop.example.com&path=/" + "a".repeat(400),
    });
    for (const width of [320, 390, 1100, 1101, 1440, 2560]) {
      await page.setViewportSize({ width, height: 900 });
      const layout = await page.evaluate(() => ({
        tops: new Set([...document.querySelectorAll("nav a")].map((a) => a.offsetTop)).size,
        overflow: document.documentElement.scrollWidth - window.innerWidth,
      }));
      assert.deepEqual(layout, { tops: width > 1100 ? 1 : 5, overflow: 0 }, String(width));
    }
  });
});

// Hides the text, reads the pixels behind it and returns the lowest contrast.
const lowestContrast = async (page) => {
  const texts = await page.evaluate(() => {
    const found = [];
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) {
      const element = walker.currentNode.parentElement;
      if (!walker.currentNode.data.trim() || !element.checkVisibility() || element.closest("script")) continue;
      const range = document.createRange();
      range.selectNodeContents(walker.currentNode);
      let opacity = 1;
      for (let node = element; node; node = node.parentElement) {
        opacity *= Number(getComputedStyle(node).opacity);
      }
      const color = getComputedStyle(element).color.match(/[\d.]+/g).map(Number);
      for (const { x, y, width, height } of range.getClientRects()) {
        found.push({ text: walker.currentNode.data, x, y, width, height, opacity, color });
      }
    }
    return found;
  });
  assert.ok(texts.length > 15);
  await page.addStyleTag({
    url: "data:text/css,*{color:transparent!important}svg{visibility:hidden}",
  });
  const picture = (await page.screenshot({ fullPage: true })).toString("base64");
  return page.evaluate(
    async ([source, found]) => {
      const image = new Image();
      image.src = "data:image/png;base64," + source;
      await image.decode();
      const canvas = new OffscreenCanvas(image.width, image.height);
      const drawing = canvas.getContext("2d");
      drawing.drawImage(image, 0, 0);
      const luminance = (color) => {
        const [r, g, b] = color.map((value) => {
          const part = value / 255;
          return part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4;
        });
        return 0.2126 * r + 0.7152 * g + 0.0722 * b;
      };
      let lowest = { ratio: Infinity };
      for (const { text, x, y, width, height, opacity, color } of found) {
        const { data } = drawing.getImageData(x, y, Math.max(1, width), Math.max(1, height));
        for (let i = 0; i < data.length; i += 4) {
          const behind = [data[i], data[i + 1], data[i + 2]];
          const front = behind.map((value, j) => color[j] * opacity + value * (1 - opacity));
          const [high, low] = [luminance(front), luminance(behind)].sort((a, b) => b - a);
          const ratio = (high + 0.05) / (low + 0.05);
          if (ratio < lowest.ratio) lowest = { ratio, text };
        }
      }
      return lowest;
    },
    [picture, texts],
  );
};

describe("contrast", { concurrency: 6 }, () => {
  for (const colorScheme of ["light", "dark"]) {
    for (const [name, photo] of [...Object.entries(photos), ["absent", null]]) {
      for (const width of [390, 1101, 1440]) {
        test(`${colorScheme} page, ${name} photo, ${width} pixels`, async (t) => {
          const page = await openPage(t, {
            colorScheme,
            photo,
            locale: "de-DE",
            viewport: { width, height: 1000 },
            bypassCSP: true,
          });
          const { ratio, text } = await lowestContrast(page);
          t.diagnostic(`${ratio.toFixed(2)} at ${text}`);
          assert.ok(ratio >= 4.5, `${ratio.toFixed(2)} at ${text}`);
        });
      }
    }
  }
});

describe("Lighthouse", { concurrency: 2 }, () => {
  for (const [name, colorScheme, language, flags] of [
    ["phone", 1, "de-DE", []],
    ["desktop", 0, "en-US", ["--preset=desktop"]],
  ]) {
    test(name, async (t) => {
      const port = await freePort();
      const profile = join(directory, name);
      // Lighthouse opens its tab in this context, which answers for Unsplash.
      const context = await chromium.launchPersistentContext(profile, {
        args: [
          `--remote-debugging-port=${port}`,
          `--blink-settings=preferredColorScheme=${colorScheme}`,
        ],
      });
      t.after(() => context.close());
      await showPhoto(context, photos.bright);
      const { stdout } = await run(
        process.execPath,
        [
          join(here, "node_modules/lighthouse/cli/index.js"),
          full.url + visit,
          `--port=${port}`,
          "--ignore-status-code",
          "--only-categories=accessibility,best-practices",
          `--extra-headers=${JSON.stringify({ "Accept-Language": language })}`,
          "--output=json",
          "--quiet",
          "--no-enable-error-reporting",
          ...flags,
        ],
        { maxBuffer: 64 << 20, timeout: 120_000 },
      );
      const report = JSON.parse(stdout);
      const { accessibility, "best-practices": practices } = report.categories;
      t.diagnostic(`accessibility ${accessibility.score}, best practices ${practices.score}`);
      assert.equal(accessibility.score, 1);
      // Chrome logs the 404 status of the document itself as an error, which no
      // page with that status can avoid. Every other entry is a fault.
      const failed = practices.auditRefs
        .filter(({ id, weight }) => weight > 0 && (report.audits[id].score ?? 1) < 1)
        .map(({ id }) => [id, report.audits[id].details.items.map((item) => item.sourceLocation?.url)]);
      assert.deepEqual(failed, [["errors-in-console", [full.url + visit]]]);
    });
  }
});
