// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Modified ID and relay hosts.
// RustDesk server config in its export format: JSON {host, relay, api, key},
// base64 encoded, the whole string reversed. See README.md.
const SERVER_SETTINGS = "9JSPJ10cFFWVqlndoN2MHdDMTF1czZldDNmMIl2aIF2YwwUQrUlTF1kT5NUUkJiOikXZrJCLiIiOikGchJCLiQWdvx2YuYmcvRmblR3cv5yazVGZ0NXdyJiOikXYsVmciwiIkV3bsNmLmJ3bk5WZ0N3bus2clRGdzVnciojI0N3boJye";

const FEEDBACK_MS = 2000;

// navigator.clipboard only exists in secure contexts (HTTPS or localhost),
// so plain HTTP falls back to selecting a hidden textarea.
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

async function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text);
      return;
    } catch (err) {
      console.warn("Clipboard API failed, trying fallback:", err);
    }
  }
  if (!copyWithTextarea(text)) {
    throw new Error("copy command was rejected");
  }
}

function showFeedback(button, text, copied) {
  clearTimeout(button.feedbackTimer);
  button.textContent = text;
  button.classList.toggle("copied", copied);
  button.feedbackTimer = setTimeout(() => {
    button.textContent = button.dataset.label;
    button.classList.remove("copied");
  }, FEEDBACK_MS);
}

document.querySelectorAll("[data-copy-server-settings]").forEach((button) => {
  button.dataset.label = button.textContent;
  button.addEventListener("click", async () => {
    try {
      await copyText(SERVER_SETTINGS);
      showFeedback(button, "Copied!", true);
    } catch (err) {
      console.error("Clipboard error:", err);
      showFeedback(button, "Failed to copy", false);
    }
  });
});
