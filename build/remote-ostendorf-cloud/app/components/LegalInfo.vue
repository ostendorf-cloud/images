<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup>
import {
  operatorPlaceholders as operator,
  selfHostingPlaceholder as selfHosting,
  hetznerHostingPlaceholder as hetznerHosting,
  cloudflarePlaceholder as cloudflare,
} from "#ui/operator";
const props = defineProps(["de", "page", "title"]);
const locale = props.de ? "de-DE" : "en-US";
</script>
<template>
  <CustomLegalPage
    :title="title"
    :locale="locale"
    :operator="operator"
    :missing-label="
      de ? 'Betreiberangaben fehlen.' : 'Operator details are missing.'
    "
    :german-to="'/' + page + '/'"
  >
    <CustomLegalOperator
      v-if="page === 'imprint'"
      kind="imprint"
      :locale="locale"
      :operator="operator"
    />
    <template v-else>
      <LegalHosting
        :locale="locale"
        :self-hosting="selfHosting"
        :hetzner-hosting="hetznerHosting"
      />
      <LegalCloudflare :locale="locale" :cloudflare="cloudflare" />
      <LegalController :locale="locale" :operator="operator" />
      <LegalRights :locale="locale" />
      <LegalEncryption :locale="locale" :cloudflare="cloudflare" />
      <LegalLocalStorage :locale="locale" />
      <LegalServerLogs
        :locale="locale"
        :self-hosting="selfHosting"
        :hetzner-hosting="hetznerHosting"
      />
    </template>
  </CustomLegalPage>
  <p>
    <a :href="'https://simon-ostendorf.de/' + page"
      >{{ title }} · simon-ostendorf.de ↗</a
    >
  </p>
</template>
