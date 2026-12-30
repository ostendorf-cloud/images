// SPDX-License-Identifier: Apache-2.0
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";
import vm from "node:vm";

const root = "build/remote-ostendorf-cloud/public/";
const html = readFileSync(root + "index.html", "utf8");
const script = readFileSync(root + "script.js", "utf8");

function setup(writeText) {
  const button = {
    dataset: {},
    classList: { toggle() {} },
    addEventListener(event, callback) {
      assert.equal(event, "click");
      this.click = callback;
    },
  };
  const document = {
    querySelectorAll(selector) {
      assert.equal(selector, "[data-copy-server-settings]");
      assert.match(html, /<button [^>]*data-copy-server-settings>/);
      return [button];
    },
    createElement: () => ({ setAttribute() {}, select() {}, setSelectionRange() {} }),
    body: { appendChild() {}, removeChild() {} },
    execCommand: () => false,
  };
  vm.runInNewContext(script, {
    document, navigator: { clipboard: { writeText } }, window: { isSecureContext: true },
    setTimeout() {}, clearTimeout() {},
  });
  return button;
}

test("copy matches both displayed servers and the archived public key", async () => {
  let payload;
  const button = setup(text => { payload = text; });
  await button.click();
  assert.equal(button.textContent, "Copied!");
  const host = "rustdesk.ostendorf.cloud";
  for (const field of ["ID", "Relay"]) {
    assert.ok(html.includes(`<strong>${field} Server:</strong> <code>${host}</code>`));
  }
  assert.doesNotMatch(html + script, /ostendorf\.systems|<code>remote\.ostendorf\.cloud/);
  const key = html.match(/Key:<\/strong> <code class="break">([^<]+)/)[1];
  assert.equal(createHash("sha256").update(key).digest("hex"),
    "d2f3c55a7a2434026c231e6836dc6739997596241d4786e4a7f3bc90a44ee18d");
  assert.deepEqual(JSON.parse(atob([...payload].reverse().join(""))),
    { host, relay: host, api: "", key });
});

test("rejected clipboard and fallback allow a second attempt", async () => {
  let denied = true;
  const button = setup(() => { if (denied) throw Error("denied"); });
  await button.click();
  assert.equal(button.textContent, "Failed to copy");
  denied = false;
  await button.click();
  assert.equal(button.textContent, "Copied!");
});

test("local assets, architecture labels and destinations", () => {
  const local = new Set(["index.html"]);
  const external = [];
  for (const [, url] of html.matchAll(/(?:src|href)="([^"]+)"/g)) {
    if (url.startsWith("https://")) external.push(url);
    else local.add(url);
  }
  assert.deepEqual([...local].sort(), readdirSync(root).sort());
  for (const file of local) assert.ok(readFileSync(root + file).length);
  const expected = ["https://rustdesk.com/download", "https://rustdesk.com",
    "https://github.com/rustdesk/rustdesk", "https://simon-ostendorf.de/imprint",
    "https://simon-ostendorf.de/privacy"];
  for (const ext of ["exe", "dmg", "deb", "AppImage"]) {
    for (const [arch, label] of [["x86_64", "x86-64"], ["aarch64", "ARM64"]]) {
      const url = `https://github.com/rustdesk/rustdesk/releases/download/1.5.5/rustdesk-1.5.5-${arch}.${ext}`;
      expected.push(url);
      assert.ok(html.includes(`href="${url}">${ext === "AppImage" ? ext : ext.toUpperCase()} · ${label}</a>`));
    }
  }
  assert.deepEqual(external.sort(), expected.sort());
});
