<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup>
import { settings, copySettings } from "../settings.mjs";
const { de } = defineProps(["de"]);
const systems = [
  { name: "Windows", files: ["x86_64.exe", "aarch64.exe"] },
  { name: "macOS", files: ["aarch64.dmg", "x86_64.dmg"] },
  {
    name: "Linux",
    files: ["x86_64.deb", "aarch64.deb", "x86_64.AppImage", "aarch64.AppImage"],
  },
];
function label(file) {
  const [cpu, ext] = file.split(".");
  return (
    (ext === "AppImage" ? ext : ext.toUpperCase()) +
    " · " +
    (cpu === "aarch64" ? "ARM64" : "x86-64")
  );
}
const mounted = ref(false);
const current = ref("");
const feedback = ref("");
let timer;
onMounted(() => {
  mounted.value = true;
  const platform = navigator.userAgentData?.platform || navigator.platform;
  if (
    /Android|iPhone|iPad/i.test(navigator.userAgent) ||
    (platform === "MacIntel" && navigator.maxTouchPoints > 1)
  )
    return;
  current.value = /^Win/.test(platform)
    ? "Windows"
    : /^Mac/.test(platform)
      ? "macOS"
      : /^Linux/.test(platform)
        ? "Linux"
        : "";
});
async function copy() {
  try {
    await copySettings();
    feedback.value = de ? "Kopiert!" : "Copied!";
  } catch {
    feedback.value = de ? "Kopieren fehlgeschlagen" : "Failed to copy";
  }
  clearTimeout(timer);
  timer = setTimeout(() => (feedback.value = ""), 2500);
}
onUnmounted(() => clearTimeout(timer));
const server = de ? "ID/Relay-Server" : "ID/Relay server";
const fields = [
  [de ? "ID-Server" : "ID server", settings.host],
  [de ? "Relay-Server" : "Relay server", settings.relay],
  [de ? "API-Server" : "API server", settings.api],
  ["Key", settings.key],
];
const password = de ? "Einmalpasswort" : "One-time password";
const network = de ? "Netzwerk" : "Network";
const ready = de ? "Bereit" : "Ready";
const importLabel = de
  ? "Serverkonfiguration importieren"
  : "Import server config";
</script>
<template>
  <div class="support">
    <header>
      <div class="br">
        <span
          ><svg viewBox="0 0 24 24">
            <rect x="2" y="3" width="20" height="14" rx="2" />
            <path d="M8 21h8M12 17v4M9 9l2 2 4-4" /></svg></span
        >{{ de ? "Fernhilfe" : "Remote support" }}
      </div>
      <h1><i>remote</i>.ostendorf.cloud</h1>
      <p>
        {{
          de
            ? "Mit RustDesk helfe ich dir an deinem Computer, während wir telefonieren. Das Programm ist kostenlos und läuft über meinen eigenen Server."
            : "With RustDesk I can help you on your computer while we talk on the phone. The app is free and connects through my own server."
        }}
      </p>
    </header>
    <section>
      <h2>{{ de ? "RustDesk herunterladen" : "Download RustDesk" }}</h2>
      <div class="os">
        <article
          v-for="system in systems"
          :key="system.name"
          :class="{ me: current === system.name }"
        >
          <header>
            <img alt="" :src="'/' + system.name + '.svg'" />
            <h3>
              {{ system.name
              }}<small v-if="current === system.name">{{
                de ? "Dein Betriebssystem" : "Your operating system"
              }}</small>
            </h3>
          </header>
          <div class="files">
            <a
              v-for="(file, i) in system.files"
              :key="file"
              :class="i ? 'secondary' : 'dl'"
              :href="
                'https://github.com/rustdesk/rustdesk/releases/download/1.5.5/rustdesk-1.5.5-' +
                file
              "
              >{{ label(file) }}</a
            >
          </div>
        </article>
      </div>
      <p class="more">
        <a href="https://rustdesk.com/download"
          >{{
            de ? "Alle Versionen und Systeme" : "All versions and platforms"
          }}
          ↗</a
        >
      </p>
    </section>
    <section class="st">
      <h2>{{ de ? "Einmal einrichten" : "One-time setup" }}</h2>
      <ol>
        <li>
          <span class="n">1</span>
          <div>
            <h3>{{ de ? "RustDesk öffnen" : "Open RustDesk" }}</h3>
            <p>
              {{
                de
                  ? "Links im Fenster findest du deine ID und dein Einmalpasswort. Du brauchst beides später für die Hilfe."
                  : "Find your ID and one-time password on the left. You’ll need both when you call."
              }}
            </p>
          </div>
          <div class="win" aria-hidden="true">
            <div class="tt"><i /><i /><i />RustDesk</div>
            <div class="bd">
              <div class="l">
                <h4>{{ de ? "Ihr Desktop" : "Your Desktop" }}</h4>
                {{
                  de
                    ? "Mit dieser ID und diesem Passwort kann auf Ihren Desktop zugegriffen werden."
                    : "Your desktop can be accessed with this ID and password."
                }}
                <div class="id">
                  ID<span class="dots hot">⋮</span><b>123 456 789</b>
                </div>
                <div class="id">{{ password }}<b>k7m2xp</b></div>
              </div>
              <div class="r">
                <div class="box">
                  <b>{{
                    de ? "Entfernten Desktop steuern" : "Control Remote Desktop"
                  }}</b><em>{{
                    de ? "Entfernte ID eingeben" : "Enter remote ID"
                  }}</em
                  ><span class="go">{{ de ? "Verbinden" : "Connect" }}</span>
                </div>
              </div>
            </div>
          </div>
        </li>
        <li>
          <span class="n">2</span>
          <div>
            <h3>{{ de ? "Netzwerk öffnen" : "Open Network" }}</h3>
            <p v-if="de">
              Klicke neben deiner ID auf die drei Punkte für
              <b>Einstellungen</b>. Wähle links <b>Netzwerk</b>. Entsperre bei
              Bedarf die Netzwerkeinstellungen und öffne <b>{{ server }}</b>.
            </p>
            <p v-else>
              Click the three dots next to your ID to open <b>Settings</b>.
              Select <b>Network</b> on the left. Unlock network settings if
              prompted and open <b>{{ server }}</b>.
            </p>
          </div>
          <div class="win" aria-hidden="true">
            <div class="tt">
              <i /><i /><i />{{ de ? "Einstellungen" : "Settings" }}
            </div>
            <div class="bd">
              <div class="l nav">
                <p>{{ de ? "Allgemein" : "General" }}</p>
                <p>{{ de ? "Sicherheit" : "Security" }}</p>
                <p class="on">{{ network }}</p>
                <p>{{ de ? "Bildschirm" : "Display" }}</p>
                <p>{{ de ? "Konto" : "Account" }}</p>
              </div>
              <div class="r">
                <b>{{ network }}</b>
                <div class="row hot">
                  <span>{{ server }}</span><span>›</span>
                </div>
                <div class="row">
                  {{ de ? "SOCKS5/HTTP(S)-Proxy" : "Socks5/Http(s) proxy" }}
                  <span>›</span>
                </div>
              </div>
            </div>
          </div>
        </li>
        <li>
          <span class="n">3</span>
          <div>
            <h3>{{ de ? "Server eintragen" : "Set up the servers" }}</h3>
            <p v-if="de">
              Kopiere die Einstellungen hier. Klicke in RustDesk oben rechts auf
              das Klemmbrett (<b>{{ importLabel }}</b
              >). Lass den API-Server leer und bestätige mit <b>OK</b>.
            </p>
            <p v-else>
              Copy the settings here. In RustDesk click the clipboard at the top
              right (<b>{{ importLabel }}</b
              >). Leave the API server blank and confirm with <b>OK</b>.
            </p>
            <button v-if="mounted" class="cp" aria-live="polite" @click="copy">
              {{
                feedback || (de ? "Einstellungen kopieren" : "Copy settings")
              }}
            </button>
            <p v-else>
              {{
                de
                  ? "Trage die Werte von Hand ein."
                  : "Enter these values manually."
              }}
            </p>
            <div class="kv">
              <div v-for="[name, value] in fields" :key="name">
                <span>{{ name }}</span><code>{{ value }}</code>
              </div>
            </div>
            <p class="migration">
              {{
                de
                  ? "Schon eingerichtet? Aktualisiere beide Server. Der Schlüssel bleibt gleich."
                  : "Already set up? Update both servers. The key stays the same."
              }}
            </p>
          </div>
          <div class="win" aria-hidden="true">
            <div class="tt">
              {{ server }}
              <svg class="hot" viewBox="0 0 24 24">
                <path d="M9 5H5v16h14V5h-4M9 3h6v5H9z" />
              </svg>
              <svg viewBox="0 0 24 24">
                <path d="M6 17H3V3h12v3M8 8h12v13H8z" />
              </svg>
            </div>
            <div class="r">
              <div class="f" v-for="[name, value] in fields" :key="name">
                {{ name }}<u>{{ value }}</u>
              </div>
              <div class="actions">
                {{ de ? "Abbrechen" : "Cancel" }}<span class="go">OK</span>
              </div>
            </div>
          </div>
        </li>
        <li>
          <span class="n">4</span>
          <div>
            <h3>{{ de ? "Fertig" : "All set" }}</h3>
            <p v-if="de">
              Warte, bis unten im Fenster <b>Bereit</b> steht. Ruf mich an und
              lies mir die ID und das Einmalpasswort vor.
            </p>
            <p v-else>
              Wait until you see <b>Ready</b> at the bottom of the window. Call
              me and read me your ID and one-time password.
            </p>
          </div>
          <div class="win" aria-hidden="true">
            <div class="tt"><i /><i /><i />RustDesk</div>
            <div class="r">
              <div class="id">ID<b>123 456 789</b></div>
              <div class="id">{{ password }}<b>k7m2xp</b></div>
            </div>
            <div class="ok">{{ ready }}</div>
          </div>
        </li>
      </ol>
    </section>
    <p class="note" v-if="de">
      <b>Nur wenn du mich selbst angerufen hast.</b> Lies die ID und das
      Passwort niemandem vor, der sich unerwartet bei dir meldet.
    </p>
    <p class="note" v-else>
      <b>Only share these details if you called me yourself.</b> Never give your
      ID or password to someone who contacts you unexpectedly.
    </p>
  </div>
</template>
