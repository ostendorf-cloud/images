// SPDX-License-Identifier: Apache-2.0
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync, statSync } from "node:fs";
import test from "node:test";
import { copySettings } from "../build/remote-ostendorf-cloud/app/settings.mjs";

const root = "build/remote-ostendorf-cloud/.output/public";
const read = (path) => readFileSync(root + path + "index.html", "utf8");

test("clipboard rejection allows retry with the archived public key", async () => {
  let payload;
  globalThis.window = { isSecureContext: true };
  globalThis.document = {
    createElement: () => ({
      setAttribute() {},
      select() {},
      setSelectionRange() {},
    }),
    body: { appendChild() {}, removeChild() {} },
    execCommand: () => false,
  };
  navigator.clipboard = {
    writeText: async () => {
      throw Error("denied");
    },
  };
  await assert.rejects(copySettings(), /rejected/);
  navigator.clipboard.writeText = (text) => {
    payload = text;
  };
  await copySettings();
  const host = "rustdesk.ostendorf.cloud";
  for (const path of ["/", "/en/"]) {
    const html = read(path);
    const values = [...html.matchAll(/<code>([^<]*)<\/code>/g)].map(
      (m) => m[1],
    );
    const key = values[3];
    assert.deepEqual(values, [host, host, "", key]);
    assert.equal(
      createHash("sha256").update(key).digest("hex"),
      "d2f3c55a7a2434026c231e6836dc6739997596241d4786e4a7f3bc90a44ee18d",
    );
    assert.deepEqual(JSON.parse(atob([...payload].reverse().join(""))), {
      host,
      relay: host,
      api: "",
      key,
    });
  }
});

test("only the German start page follows a stored language", () => {
  const script = (path) =>
    read(path).match(/<script>([^<]*ui-locale[^<]*)<\/script>/)?.[1];
  for (const path of ["/en/", "/privacy/", "/en/privacy/", "/imprint/"]) {
    assert.equal(script(path), undefined, path);
  }
  const visit = (getItem) => {
    const targets = [];
    new Function("localStorage", "location", script("/"))(
      { getItem },
      { search: "?a=1", hash: "#b", replace: (url) => targets.push(url) },
    );
    return targets;
  };
  const stored = (value) => (key) => (key === "ui-locale" ? value : null);
  assert.deepEqual(visit(stored("en-US")), ["/en/?a=1#b"]);
  for (const value of [null, "de-DE", "https://example.com"]) {
    assert.deepEqual(visit(stored(value)), []);
  }
  const blocked = () => {
    throw Error("blocked");
  };
  assert.deepEqual(visit(blocked), []);
});

for (const [path, lang] of [
  ["/", "de"],
  ["/en/", "en"],
]) {
  test(lang + " prerenders both preferences on every page", () => {
    const de = lang === "de";
    for (const suffix of ["", "imprint/", "privacy/"]) {
      const html = read(path + suffix);
      const nav = html.match(/<nav>.*?<\/nav>/s)?.[0] ?? "";
      const language = de ? "Sprache: Deutsch" : "Language: English";
      assert.ok(nav.includes('aria-label="' + language + '"'));
      const theme = de ? "Farbschema" : "Theme";
      assert.ok(nav.includes('aria-label="' + theme + '"'));
      for (const choice of ["light", "dark", "system"]) {
        assert.ok(nav.includes("theme-icon-" + choice));
      }
      const alternate = (de ? "/en/" : "/") + suffix;
      assert.ok(nav.includes('href="' + alternate + '"'));
    }
  });

  test(
    lang + " has neutral static cards, drawings, assets and legal pages",
    () => {
      const html = read(path);
      assert.match(html, new RegExp('<html[^>]+lang="' + lang + '"'));
      assert.doesNotMatch(
        html,
        /ostendorf\.systems|<code>remote\.ostendorf\.cloud/,
      );
      assert.equal(html.match(/<article(?: |>)/g).length, 3);
      assert.doesNotMatch(html, /<article[^>]*class="[^"]*me/);
      assert.equal(html.match(/class="win"/g).length, 4);
      assert.ok(
        html.includes(
          lang === "de"
            ? "Serverkonfiguration importieren"
            : "Import server config",
        ),
      );
      for (const page of ["imprint", "privacy"]) {
        const url = path + page + "/";
        assert.ok(html.includes('href="' + url + '"'));
        const legal = read(url);
        assert.ok(legal.includes("data-ss-operator"));
        assert.equal(
          legal.includes('id="local-storage"'),
          page === "privacy",
        );
        assert.ok(
          legal.includes('href="https://simon-ostendorf.de/' + page + '"'),
        );
      }
      for (const [, url] of html.matchAll(/(?:src|href)="(\/[^"]*)"/g)) {
        assert.ok(
          statSync(
            root + url.split("?")[0] + (url.endsWith("/") ? "index.html" : ""),
          ).size,
          url,
        );
      }
      const external = [...html.matchAll(/href="(https:[^"]+)"/g)].map(
        (m) => m[1],
      );
      const expected = [
        "https://rustdesk.com/download",
        "https://rustdesk.com",
        "https://github.com/rustdesk/rustdesk",
      ];
      for (const ext of ["exe", "dmg", "deb", "AppImage"]) {
        for (const [arch, label] of [
          ["x86_64", "x86-64"],
          ["aarch64", "ARM64"],
        ]) {
          const url = `https://github.com/rustdesk/rustdesk/releases/download/1.5.5/rustdesk-1.5.5-${arch}.${ext}`;
          expected.push(url);
          assert.ok(
            html.includes(
              `href="${url}">${ext === "AppImage" ? ext : ext.toUpperCase()} · ${label}</a>`,
            ),
          );
        }
      }
      assert.deepEqual(external.sort(), expected.sort());
    },
  );
}
