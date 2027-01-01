<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { localeKey, storeLocale } from "#ui/locale";
definePageMeta({ key: (route) => route.path });
const path = useRoute().path;
const de = !path.startsWith("/en/");
const page = path.split("/").filter(Boolean).at(-1) ?? "";
const legal = ["privacy", "imprint"].includes(page);
// Also in the Nuxt state, which Nuxt keeps when it has to reload a page.
const locale = useState<string>("locale");
locale.value = de ? "de-DE" : "en-US";
const home = de ? "/" : "/en/";
const languages = [
  { code: "de-DE", name: "Deutsch" },
  { code: "en-US", name: "English" },
];
const alternate = (de ? "/en/" : "/") + (legal ? page + "/" : "");
function switchLanguage(code: string) {
  storeLocale(code);
  if (code !== locale.value) window.location.assign(alternate);
}
const title = legal
  ? page === "privacy"
    ? de
      ? "Datenschutz"
      : "Privacy"
    : de
      ? "Impressum"
      : "Imprint"
  : de
    ? "Fernhilfe"
    : "Remote support";
useHead({
  htmlAttrs: { lang: de ? "de" : "en" },
  title: title + " · remote.ostendorf.cloud",
  // The start page has no language in its address, so a stored choice decides before the first paint.
  script:
    path === "/"
      ? [
          {
            innerHTML: `try{if(localStorage.getItem('${localeKey}')==='en-US')location.replace('/en/'+location.search+location.hash)}catch(e){}`,
            tagPosition: "head",
          },
        ]
      : [],
});
</script>
<template>
  <main class="w">
    <nav>
      <a v-if="legal" :href="home">← remote.ostendorf.cloud</a>
      <div class="preferences">
        <CustomLanguageSwitch
          :model-value="locale"
          :locales="languages"
          :label="de ? 'Sprache: Deutsch' : 'Language: English'"
          @update:model-value="switchLanguage"
        />
        <CustomThemeSwitch
          :label="de ? 'Farbschema' : 'Theme'"
          :light-label="de ? 'Hell' : 'Light'"
          :dark-label="de ? 'Dunkel' : 'Dark'"
          system-label="System"
        />
      </div>
      <a class="fallback-language" :href="alternate" :lang="de ? 'en' : 'de'">{{
        de ? "English" : "Deutsch"
      }}</a>
    </nav>
    <LegalInfo v-if="legal" :page="page" :title="title" :de="de" />
    <Support v-else :de="de" />
    <footer>
      <span>© 2026 Simon Ostendorf</span
      ><a href="https://rustdesk.com">rustdesk.com</a
      ><a href="https://github.com/rustdesk/rustdesk">GitHub</a
      ><a :href="home + 'imprint/'">{{ de ? "Impressum" : "Imprint" }}</a
      ><a :href="home + 'privacy/'">{{ de ? "Datenschutz" : "Privacy" }}</a>
    </footer>
  </main>
</template>
