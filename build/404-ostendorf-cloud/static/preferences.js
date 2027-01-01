// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0
(() => {
  const root = document.documentElement;
  const localeKey = "ui-locale";
  const themeKey = "ui-color-mode";
  const locales = ["de-DE", "en-US"];
  const themes = ["light", "dark"];

  // The browser can block the storage. A choice then lasts until the next visit.
  const read = (key) => {
    try {
      return localStorage.getItem(key);
    } catch {
      return null;
    }
  };
  const store = (key, value) => {
    try {
      if (value === null) localStorage.removeItem(key);
      else localStorage.setItem(key, value);
    } catch {}
  };

  const storedTheme = read(themeKey);
  const storedLocale = read(localeKey);
  root.dataset.themePreference = themes.includes(storedTheme)
    ? storedTheme
    : "system";
  if (locales.includes(storedLocale) && storedLocale !== root.lang) {
    root.dataset.pending = "";
  }

  const showLocale = (texts, locale) => {
    const text = texts[locale];
    root.lang = locale;
    for (const element of document.querySelectorAll("[data-text]")) {
      element.textContent = text[element.dataset.text];
    }
    for (const element of document.querySelectorAll("[data-label]")) {
      const label = text[element.dataset.label];
      element.setAttribute("aria-label", label);
      if (element.title) element.title = label;
    }
    const report = document.querySelector(".report");
    if (report) report.search = new URL(text.mail).search;
  };

  const connectMenu = (id, current, choose) => {
    const button = document.getElementById(id);
    const menu = document.getElementById(id + "-menu");
    const items = [...menu.querySelectorAll("button")];
    const isOpen = () => !menu.hidden;
    const close = () => {
      menu.hidden = true;
      button.setAttribute("aria-expanded", "false");
    };
    const open = (item) => {
      for (const entry of items) {
        entry.setAttribute("aria-checked", String(entry.value === current()));
      }
      menu.hidden = false;
      button.setAttribute("aria-expanded", "true");
      (item ?? items.find((entry) => entry.value === current())).focus();
    };

    button.addEventListener("click", () => (isOpen() ? close() : open()));
    button.addEventListener("keydown", (event) => {
      if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
      event.preventDefault();
      open(event.key === "ArrowDown" ? items[0] : items.at(-1));
    });
    menu.addEventListener("click", (event) => {
      const item = event.target.closest("button");
      if (!item) return;
      choose(item.value);
      close();
      button.focus();
    });
    menu.addEventListener("keydown", (event) => {
      const index = items.indexOf(document.activeElement);
      const target = {
        ArrowDown: items[(index + 1) % items.length],
        ArrowUp: items.at(index - 1),
        Home: items[0],
        End: items.at(-1),
        Escape: button,
      }[event.key];
      if (!target) return;
      event.preventDefault();
      if (target === button) close();
      target.focus();
    });
    for (const element of [button, menu]) {
      element.addEventListener("focusout", (event) => {
        const next = event.relatedTarget;
        if (next && next !== button && !menu.contains(next)) close();
      });
    }
    // Safari does not focus a clicked button, so focusout misses some clicks.
    document.addEventListener("pointerdown", (event) => {
      if (!button.contains(event.target) && !menu.contains(event.target)) {
        close();
      }
    });
  };

  document.addEventListener("DOMContentLoaded", () => {
    const texts = JSON.parse(document.getElementById("texts").textContent);
    if ("pending" in root.dataset) showLocale(texts, storedLocale);
    delete root.dataset.pending;

    connectMenu(
      "language",
      () => root.lang,
      (locale) => {
        showLocale(texts, locale);
        store(localeKey, locale);
      },
    );
    connectMenu(
      "theme",
      () => root.dataset.themePreference,
      (theme) => {
        root.dataset.themePreference = theme;
        store(themeKey, theme === "system" ? null : theme);
      },
    );
  });
})();
