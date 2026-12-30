<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup>
definePageMeta({ key: (route) => route.path });
const path = useRoute().path;
const de = !path.startsWith("/en/");
const page = path.split("/").filter(Boolean).at(-1);
const legal = ["privacy", "imprint"].includes(page);
const home = de ? "/" : "/en/";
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
});
</script>
<template>
  <main class="w">
    <nav>
      <a v-if="legal" :href="home">← remote.ostendorf.cloud</a>
      <a
        :href="(de ? '/en/' : '/') + (legal ? page + '/' : '')"
        :lang="de ? 'en' : 'de'"
        >{{ de ? "English" : "Deutsch" }}</a
      >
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
