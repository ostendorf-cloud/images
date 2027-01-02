<div align="center">
<h1><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg"><img src=".github/assets/wordmark.svg" height="48" alt="images"></picture></h1>

**Container images for the remote support page and the 404 page of ostendorf.cloud.**

[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE) [![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/images/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/images/actions/workflows/check.yaml) [![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/images?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/images)

**[📚 Documentation](#-development)** · [Remote support](https://remote.ostendorf.cloud) · [404 page](#-404-page)
</div>

---

## 📦 Remote support

Open [remote.ostendorf.cloud](https://remote.ostendorf.cloud), choose the format and processor for your computer and install RustDesk. Use **Copy settings** and paste the settings into the RustDesk ID/Relay server dialog. Both servers use `rustdesk.ostendorf.cloud`. Leave the API server blank.

The [archived page](https://github.com/ostendorf-cloud/images-old/tree/9eed647bd5bbf9b9d8fda542ae015ff49b4a5bb2/images/remote-ostendorf-cloud) and [Apache-2.0 license](LICENSE) came from images-old. The static Nuxt site keeps the favicon and import format. German is at `/` and English at `/en/`. Both work without JavaScript. After loading, the browser highlights the detected desktop system and enables copying. A language chosen in the menu is stored as `ui-locale` in the local storage. If it is English, `/` opens `/en/` on the next visit. A light or dark theme is stored as `ui-color-mode`.

The drawings follow the [RustDesk 1.5.5 desktop source](https://github.com/rustdesk/rustdesk/tree/1.5.5/flutter/lib/desktop/pages). Compare the ID menu in `desktop_home_page.dart`, the network list in `desktop_setting_page.dart` and the connection status in `connection_page.dart`. Check the server dialog in `mobile/widgets/dialog.dart` and the import and export buttons in `common/widgets/setting_widgets.dart` under `flutter/lib`. Check labels in `src/lang/de.rs` and `src/lang/en.rs`.

The imprint and privacy pages use the shared blocks from [ui](https://github.com/ostendorf-cloud/ui). Its legal texts are all rights reserved. At deployment set `STATIC_SERVER_VAR_OPERATOR_NAME`, `STATIC_SERVER_VAR_OPERATOR_STREET`, `STATIC_SERVER_VAR_OPERATOR_POSTAL_CODE`, `STATIC_SERVER_VAR_OPERATOR_CITY` and `STATIC_SERVER_VAR_OPERATOR_EMAIL`. Set the applicable hosting and Cloudflare flags from [the manifest](build/remote-ostendorf-cloud/static-server.yaml) with the same `STATIC_SERVER_VAR_` prefix and uppercase names. Without operator details the pages still link to the original legal pages.

The clipboard holds compact JSON with `host`, `relay`, `api` and the original public `key`. Encode the JSON as Base64, then reverse the characters. The page test checks the SHA-256 fingerprint of the archived key text.

## 🧭 404 page

The image `404-ostendorf-cloud` answers every path with status 404 and a page in German or English. Redirects of unknown hosts lead to it. The page shows the address that was requested, offers a report by email and links five other sites. The Go server came from [images-old](https://github.com/ostendorf-cloud/images-old/tree/9eed647bd5bbf9b9d8fda542ae015ff49b4a5bb2/images/404-ostendorf-cloud).

### Settings

The server reads the environment and the key file once at start. An invalid value stops it with an error that names the variable.

| Variable | Default | Meaning |
| --- | --- | --- |
| `ALLOWED_DOMAINS` | empty | Domains whose addresses the page may show, separated by commas, for example `example.com,example.org`. Subdomains are included. Without it the page shows no address. |
| `REPORT_EMAIL` | empty | The one address that receives reports, for example `reports@example.com`. Without it the page has no report button. |
| `UNSPLASH_ACCESS_KEY_FILE` | empty | File with the Unsplash access key. User 65532 must be able to read it. Without a readable key the page shows a plain background. |
| `UNSPLASH_QUERY` | `landscape` | Search term for the photos. |
| `PHOTO_CACHE_TTL` | `15m` | Time until the server asks for the next photo, as a Go duration. |
| `UNSPLASH_API_URL` | `https://api.unsplash.com` | Origin of the photo API. Tests replace it. The server sends the key there. |
| `LISTEN_ADDR` | `:8080` | Address on which the server listens. |

### Redirects

A redirect to the page has the form `https://404.example.com/?host=<host>&path=<path>`. Both fields are required in this order. The path is the raw path of the request and runs to the end of the query, so `&`, `+` and percent escapes stay as they are. The page cuts it at a literal `?` or `#`, then after 256 characters.

The host must be a valid name without a port and belong to `ALLOWED_DOMAINS`. For any other input the page looks like a visit without an address. Anyone can write such a link, so a shown address does not prove that a redirect happened.

The server writes no log line for a request and sends `Referrer-Policy: no-referrer`. The gateway in front of it sees the query and needs its own log setting.

### Report, language and colors

The report button opens the mail program of the visitor with a fixed recipient and subject. The text holds the shown address. The server itself sends no mail.

The server picks the language from `Accept-Language` and falls back to English. The colors follow the system. A choice in the two menus is stored in the local storage as `ui-locale` and `ui-color-mode`, and **System** removes the second entry. The page sets no cookie. Without JavaScript the menus are hidden and everything else works.

### Photos and health

The server asks Unsplash at most once per `PHOTO_CACHE_TTL`. If that fails, the last photo stays and the next attempt waits for the same time. The demo limit of Unsplash is 50 requests per hour. The browser loads the photo from `images.unsplash.com`. The footer links the photo, the photographer and Unsplash.

`/healthz` answers 200 with `ok` and never asks Unsplash.

### Work on the page

```sh
cd build/404-ostendorf-cloud
ALLOWED_DOMAINS=example.com REPORT_EMAIL=reports@example.com LISTEN_ADDR=127.0.0.1:8080 mise exec -- go run .
```

Open [an example address](http://127.0.0.1:8080/?host=shop.example.com&path=/light). To see photos, set `UNSPLASH_ACCESS_KEY_FILE` too.

The logos on the cards are copies of the logos of the five sites. Four are files in `static/logos`. The one of simon-ostendorf.de is in `templates/index.html`, because its tile follows the color mode chosen on the page. Update the copy when a site changes its logo.

Run `mise exec -- task check:error-page` for the Go tests and `mise exec -- task check:error-page-browser` for Chromium and Lighthouse. The second one downloads Chromium. Lighthouse rates Best Practices at 96, because Chrome logs the 404 status of the page itself as an error. The test fails on any other finding. With Docker, `mise exec -- task check:error-page-container` scans and tests the image, and `mise exec -- task dev COMPONENT=404-ostendorf-cloud` starts it with `ALLOWED_DOMAINS` and `REPORT_EMAIL` of your shell.

### Handoff to infrastructure

The repository [infrastructure](https://github.com/ostendorf-cloud/infrastructure) rolls the image out. Nothing here deploys it. Check these points there.

- [ ] Set `ALLOWED_DOMAINS` from the list of zones and `REPORT_EMAIL`. Neither value belongs in this repository.
- [ ] Mount the access key as a file that user 65532 can read.
- [ ] Confirm that the gateway leaves the query of `404.ostendorf.cloud` out of its logs.
- [ ] Deploy the image by the digest of the signed index.

## 🛠️ Development

Install mise and Docker with Buildx. For both platforms, use a builder with native nodes or QEMU support. After reviewing the tool pins, run these commands. `image`, `build` and `dev` use the remote support page unless you add `COMPONENT=404-ostendorf-cloud`.

```sh
mise trust
mise install
mise exec -- task check
mise exec -- task image
mise exec -- task dev
```

Open [localhost on port 8080](http://127.0.0.1:8080). The preview uses a read-only filesystem. The two-platform build stays in the local build cache. Without Docker, run `mise exec -- task check:page`, both checks of the 404 page above and `mise exec -- task check:actions-lint`. On a pull request, CI skips the page and image checks of a component that the change does not touch. The signature check needs a GitHub pull request.

`mise.lock` holds the download address and checksum of every tool for Linux on x64 and ARM64. CI installs with `--locked` and fails when a pin has no entry for its platform. After changing a pin in `mise.toml`, refresh the lockfile and commit both files together.

```sh
mise lock --platform linux-x64,linux-arm64
```

The job `dependency-review` runs only on pull requests and has no local task. It fails when the change adds a dependency with a known vulnerability of moderate or higher severity. It does not report dependencies that were there before.

Three entries under `overrides` in `build/remote-ostendorf-cloud/package.json` replace vulnerable build dependencies until their parents accept the fixed major version. After removing one, run `npm install --package-lock-only --omit-lockfile-registry-resolved` through `mise exec --` in that folder.

- `tar` 8 for `@mapbox/node-pre-gyp`: [GHSA-25mm-r35j-6hgm](https://github.com/advisories/GHSA-25mm-r35j-6hgm), [GHSA-2h56-6pjq-xv8m](https://github.com/advisories/GHSA-2h56-6pjq-xv8m), [GHSA-343g-5v7x-x325](https://github.com/advisories/GHSA-343g-5v7x-x325), [GHSA-3wwj-8j6r-q339](https://github.com/advisories/GHSA-3wwj-8j6r-q339), [GHSA-4pf9-5fpx-xmr6](https://github.com/advisories/GHSA-4pf9-5fpx-xmr6), [GHSA-5mp5-f8vr-fwgg](https://github.com/advisories/GHSA-5mp5-f8vr-fwgg), [GHSA-5qxq-cgm8-6j7r](https://github.com/advisories/GHSA-5qxq-cgm8-6j7r), [GHSA-5vw7-xqq4-x9hg](https://github.com/advisories/GHSA-5vw7-xqq4-x9hg), [GHSA-6wwr-g865-f46r](https://github.com/advisories/GHSA-6wwr-g865-f46r), [GHSA-72fp-85cc-g945](https://github.com/advisories/GHSA-72fp-85cc-g945), [GHSA-7c32-79xj-j3jp](https://github.com/advisories/GHSA-7c32-79xj-j3jp), [GHSA-8282-h5g3-523j](https://github.com/advisories/GHSA-8282-h5g3-523j), [GHSA-844h-fxvq-x544](https://github.com/advisories/GHSA-844h-fxvq-x544), [GHSA-9239-v992-p74f](https://github.com/advisories/GHSA-9239-v992-p74f), [GHSA-98v3-7xjr-fg83](https://github.com/advisories/GHSA-98v3-7xjr-fg83), [GHSA-9hmx-4f52-v64x](https://github.com/advisories/GHSA-9hmx-4f52-v64x), [GHSA-9pfw-68pj-348w](https://github.com/advisories/GHSA-9pfw-68pj-348w), [GHSA-ffhw-4r4q-5cwv](https://github.com/advisories/GHSA-ffhw-4r4q-5cwv), [GHSA-fv35-hr65-fh5c](https://github.com/advisories/GHSA-fv35-hr65-fh5c), [GHSA-gvrf-jx37-rjv5](https://github.com/advisories/GHSA-gvrf-jx37-rjv5), [GHSA-hjrx-998g-jwmr](https://github.com/advisories/GHSA-hjrx-998g-jwmr), [GHSA-hqgx-p3r3-2cfg](https://github.com/advisories/GHSA-hqgx-p3r3-2cfg), [GHSA-jmj2-9c5q-vw73](https://github.com/advisories/GHSA-jmj2-9c5q-vw73), [GHSA-mhqm-9wj8-w7r4](https://github.com/advisories/GHSA-mhqm-9wj8-w7r4), [GHSA-mpg7-vg3p-wc3m](https://github.com/advisories/GHSA-mpg7-vg3p-wc3m), [GHSA-p4w4-63wp-74wq](https://github.com/advisories/GHSA-p4w4-63wp-74wq), [GHSA-p96f-8xj2-g85p](https://github.com/advisories/GHSA-p96f-8xj2-g85p), [GHSA-q375-c72j-q2hj](https://github.com/advisories/GHSA-q375-c72j-q2hj), [GHSA-qm2x-gh7j-rqqf](https://github.com/advisories/GHSA-qm2x-gh7j-rqqf), [GHSA-qv2w-fc3h-pm27](https://github.com/advisories/GHSA-qv2w-fc3h-pm27), [GHSA-rgjp-p5j7-w36x](https://github.com/advisories/GHSA-rgjp-p5j7-w36x), [GHSA-wpwg-r92p-fjjh](https://github.com/advisories/GHSA-wpwg-r92p-fjjh) and [GHSA-xm6h-2993-3ch9](https://github.com/advisories/GHSA-xm6h-2993-3ch9). Remove it when `@mapbox/node-pre-gyp` asks for `tar` 8.1.4 or later, or when `@vercel/nft` no longer needs that package. The install and package commands of `@mapbox/node-pre-gyp` 2.0.3 do not work with `tar` 8. The build uses only its path lookup, so check this again before adding a package that installs binaries with it.
- `readdir-glob` 4 for `archiver`: [GHSA-c859-jr93-m5j4](https://github.com/advisories/GHSA-c859-jr93-m5j4) and [GHSA-g3hv-75wg-m249](https://github.com/advisories/GHSA-g3hv-75wg-m249) in `minimatch`. Remove it when `archiver` asks for `readdir-glob` 4 or later.
- `glob` 15 for `@vercel/nft`: [GHSA-ph72-6qx5-m2gq](https://github.com/advisories/GHSA-ph72-6qx5-m2gq) and [GHSA-w4g8-mp59-hhc3](https://github.com/advisories/GHSA-w4g8-mp59-hhc3). Remove it when `@vercel/nft` asks for `glob` 15.0.14 or later.

For a download update, compare the [RustDesk release files](https://github.com/rustdesk/rustdesk/releases/tag/1.5.5) with the links under `build/remote-ostendorf-cloud/app/components/Support.vue`. Change the version in the links, this reference and the page test together. Follow each redirect and compare the attachment filename with the selected format and architecture. Check the cards on a phone and desktop and open the imprint and privacy pages.

## 🚀 First publish

Before merging into `main`, check the following settings.

- [ ] Install the release GitHub App on `ostendorf-cloud/images` with write access to contents, pull requests and issues. In organization or repository Actions settings, expose the client ID as variable `GH_APP_RELEASE_CLIENT_ID` and the private key as secret `GH_APP_RELEASE_PRIVATE_KEY`.
- [ ] In the GHCR package settings, grant this repository Actions write access to `ghcr.io/ostendorf-cloud/images/remote-ostendorf-cloud` and `ghcr.io/ostendorf-cloud/images/404-ostendorf-cloud`. Check pull access for consumers including the Harbor GHCR proxy. Confirm native runners are available on `ubuntu-latest` and `ubuntu-24.04-arm`.

After the merge, watch the first [release workflow run](https://github.com/ostendorf-cloud/images/actions/workflows/release.yaml) on `main`. When release-me prepares the release pull request, it checks for missing labels and creates them with the App token. Confirm that the run succeeds and that [the repository labels](https://github.com/ostendorf-cloud/images/labels) include `release: pending` and `release: tagged`.

## 🔖 Releases

Main pushes and release label changes run the shared release-me workflow. It maintains a changelog, a release pull request and tags for each component. Run `mise exec -- release-me next -component remote-ostendorf-cloud` or the same with `404-ostendorf-cloud` to check the proposal. The first tags are `remote-ostendorf-cloud/v1.1.0` and `404-ostendorf-cloud/v2.1.0` because infrastructure already uses 1.0.0 and 2.0.0.

Before approving the release pull request, run **release-candidate** manually on main and choose the component. Require a green run for the current main base. The unsigned image uses only `candidate-<first 12 SHA characters>`. The workflow tests the assembled candidate and leaves deployment to infrastructure. A person merges the release pull request.

Only a published stable component release starts publication. Actions supplies the workflow token for GHCR. Each native job pushes by digest with SBOM and provenance, scans with Trivy (HIGH and CRITICAL block publication) and tests the read-only container as 65532 and 101. The merge job combines both digests under the numeric version in the package of the component. The shared image workflow of `workflows` v0.3.0 rejects package names with a folder such as `images/`, so this repository keeps its own jobs. Only the signing job requests an OIDC token. Cosign verifies the index digest against the publish workflow at the release tag and the GitHub Actions issuer.

Retry the workflow after a failure. Existing tags go through scans and index checks again without rebuilding. Only a missing signature permits signing. Confirm both Linux platforms, their attestations, scans and signature before handing the immutable GHCR digest to infrastructure.
