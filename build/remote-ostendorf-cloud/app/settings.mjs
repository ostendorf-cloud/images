// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Modified for the Nuxt page and the new servers.
export const settings = {
  host: "rustdesk.ostendorf.cloud",
  relay: "rustdesk.ostendorf.cloud",
  api: "",
  key: "dQCyNMENU+AL0caHkiH2cCvVssQS07G3chvyjUaEsMI=",
};
function copyWithTextarea(text) {
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.setAttribute("readonly", "");
  textarea.className = "clipboard-fallback";
  document.body.appendChild(textarea);
  textarea.select();
  textarea.setSelectionRange(0, text.length);
  let ok = false;
  try {
    ok = document.execCommand("copy");
  } catch (err) {
    ok = false;
  }
  document.body.removeChild(textarea);
  return ok;
}

export async function copySettings() {
  const text = [...btoa(JSON.stringify(settings))].reverse().join("");
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text);
      return;
    } catch {
      // A browser may still allow the selection fallback.
    }
  }
  if (!copyWithTextarea(text)) {
    throw new Error("copy command was rejected");
  }
}
