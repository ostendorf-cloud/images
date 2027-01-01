// SPDX-License-Identifier: Apache-2.0
export default defineNuxtConfig({
  extends: ["@ostendorf-cloud/ui"],
  css: ["~/style.css"],
  compatibilityDate: "2026-01-01",
  devtools: { enabled: false },
  app: { head: { link: [{ rel: "icon", href: "/favicon.svg" }] } },
  nitro: {
    prerender: {
      routes: [
        "/",
        "/en/",
        "/imprint/",
        "/privacy/",
        "/en/imprint/",
        "/en/privacy/",
      ],
    },
  },
});
