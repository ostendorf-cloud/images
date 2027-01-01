<div align="center">
<h1><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg"><img src=".github/assets/wordmark.svg" height="48" alt="images"></picture></h1>

**Download RustDesk and copy the server settings for remote support.**

[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE) [![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/images/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/images/actions/workflows/check.yaml)

**[📚 Documentation](#-development)** · [Remote support](https://remote.ostendorf.cloud)
</div>

---

## 📦 Remote support

Open [remote.ostendorf.cloud](https://remote.ostendorf.cloud), choose the format and processor for your computer and install RustDesk. Use **Copy settings** and paste the settings into the RustDesk ID/Relay server dialog. Both servers use `rustdesk.ostendorf.cloud`. Leave the API server blank.

The [archived page](https://github.com/ostendorf-cloud/images-old/tree/9eed647bd5bbf9b9d8fda542ae015ff49b4a5bb2/images/remote-ostendorf-cloud) and [Apache-2.0 license](LICENSE) came from images-old. The static Nuxt site keeps the favicon and import format. German is at `/` and English at `/en/`. Both work without JavaScript. After loading, the browser highlights the detected desktop system and enables copying. A language chosen in the menu is stored as `ui-locale` in the local storage. If it is English, `/` opens `/en/` on the next visit. A light or dark theme is stored as `ui-color-mode`.

The drawings follow the [RustDesk 1.5.5 desktop source](https://github.com/rustdesk/rustdesk/tree/1.5.5/flutter/lib/desktop/pages). Compare the ID menu in `desktop_home_page.dart`, the network list in `desktop_setting_page.dart` and the connection status in `connection_page.dart`. Check the server dialog in `mobile/widgets/dialog.dart` and the import and export buttons in `common/widgets/setting_widgets.dart` under `flutter/lib`. Check labels in `src/lang/de.rs` and `src/lang/en.rs`.

The imprint and privacy pages use the shared blocks from [ui](https://github.com/ostendorf-cloud/ui). Its legal texts are all rights reserved. At deployment set `STATIC_SERVER_VAR_OPERATOR_NAME`, `STATIC_SERVER_VAR_OPERATOR_STREET`, `STATIC_SERVER_VAR_OPERATOR_POSTAL_CODE`, `STATIC_SERVER_VAR_OPERATOR_CITY` and `STATIC_SERVER_VAR_OPERATOR_EMAIL`. Set the applicable hosting and Cloudflare flags from [the manifest](build/remote-ostendorf-cloud/static-server.yaml) with the same `STATIC_SERVER_VAR_` prefix and uppercase names. Without operator details the pages still link to the original legal pages.

The clipboard holds compact JSON with `host`, `relay`, `api` and the original public `key`. Encode the JSON as Base64, then reverse the characters. The page test checks the SHA-256 fingerprint of the archived key text.

## 🛠️ Development

Install mise and Docker with Buildx. For both platforms, use a builder with native nodes or QEMU support. After reviewing the tool pins, run these commands.

```sh
mise trust
mise install
mise exec -- task check
mise exec -- task image
mise exec -- task dev
```

Open [localhost on port 8080](http://127.0.0.1:8080). The preview uses a read-only filesystem. The two-platform build stays in the local build cache. Without Docker, run `mise exec -- task check:page` and `mise exec -- task check:actions-lint`. The signature check needs a GitHub pull request.

For a download update, compare the [RustDesk release files](https://github.com/rustdesk/rustdesk/releases/tag/1.5.5) with the links under `build/remote-ostendorf-cloud/app/components/Support.vue`. Change the version in the links, this reference and the page test together. Follow each redirect and compare the attachment filename with the selected format and architecture. Check the cards on a phone and desktop and open the imprint and privacy pages.

## 🚀 First publish

Before merging into `main`, check the following settings.

- [ ] Install the release GitHub App on `ostendorf-cloud/images` with write access to contents, pull requests and issues. In organization or repository Actions settings, expose the client ID as variable `GH_APP_RELEASE_CLIENT_ID` and the private key as secret `GH_APP_RELEASE_PRIVATE_KEY`.
- [ ] In the GHCR package settings, grant this repository Actions write access to `ghcr.io/ostendorf-cloud/images/remote-ostendorf-cloud`. Check pull access for consumers including the Harbor GHCR proxy. Confirm native runners are available on `ubuntu-latest` and `ubuntu-24.04-arm`.

After the merge, watch the first [release workflow run](https://github.com/ostendorf-cloud/images/actions/workflows/release.yaml) on `main`. When release-me prepares the release pull request, it checks for missing labels and creates them with the App token. Confirm that the run succeeds and that [the repository labels](https://github.com/ostendorf-cloud/images/labels) include `release: pending` and `release: tagged`.

## 🔖 Releases

Main pushes and release label changes run the shared release-me workflow. It maintains the component changelog. Run `mise exec -- release-me next -component remote-ostendorf-cloud` to check the proposal. The first tag is `remote-ostendorf-cloud/v1.1.0` because infrastructure already uses 1.0.0.

Before approving the release pull request, run **release-candidate** manually on main. Require a green run for the current main base. The unsigned image uses only `candidate-<first 12 SHA characters>`. The workflow tests the assembled candidate and leaves deployment to infrastructure. A person merges the release pull request.

Only a published stable component release starts publication. Actions supplies the workflow token for GHCR. Each native job pushes by digest with SBOM and provenance, scans with Trivy (HIGH and CRITICAL block publication) and tests the read-only container as 65532 and 101. The merge job combines both digests under the numeric version. Only the signing job requests an OIDC token. Cosign verifies the index digest against the publish workflow at the release tag and the GitHub Actions issuer.

Retry the workflow after a failure. Existing tags go through scans and index checks again without rebuilding. Only a missing signature permits signing. Confirm both Linux platforms, their attestations, scans and signature before handing the immutable GHCR digest to infrastructure.
