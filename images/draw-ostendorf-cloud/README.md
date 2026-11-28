# draw-ostendorf-cloud

[Excalidraw](https://github.com/excalidraw/excalidraw) as `draw.ostendorf.cloud`.
It is upstream's release, built from source with its own logo and name.

## What it does

- Serves the upstream whiteboard app under the name `draw.ostendorf.cloud`.
- Shows the own logo and the name on the welcome screen, in the page title, in the favicons and in the installed app.
- Runs as a non root user on port 8080.

## Install

```sh
docker pull ghcr.io/ostendorf-cloud/images/draw-ostendorf-cloud:<version>
docker run --rm -p 8080:8080 ghcr.io/ostendorf-cloud/images/draw-ostendorf-cloud:<version>
```

- The image is built for `linux/amd64` and `linux/arm64`.
- The runtime base is `nginx-unprivileged`, uid 101, pinned by digest.

## Use

Open `http://localhost:8080`.
Nothing else is configured.
The image version comes from release-me and is independent of the upstream version.
The upstream version and commit are in the image labels `org.opencontainers.image.version` and `org.opencontainers.image.revision`.

## How the rebrand works

The image is built from the upstream source at a release tag.
It does not patch the built bundle.

- The welcome screen draws its logo and name as an SVG component inside the JavaScript bundle.
  A text replacement in minified output cannot reach it, and it breaks with every upstream build.
- The source has stable seams for the brand: one logo component, `index.html` and the PWA manifest in the Vite config.
- `rebrand.sh patch` changes exactly those, and fails the build when a seam moved.
  A change upstream stops the build instead of shipping the old name.

What `rebrand.sh` does:

- Reads the product name from `NAME` and the installed app's name from `SHORT_NAME`, both build arguments of the Dockerfile.
  They may contain only letters, digits, dot, space and hyphen.
  The script rejects anything else before it changes a file, because the values are written into source code unescaped.
- Replaces `packages/excalidraw/components/ExcalidrawLogo.tsx` with `ExcalidrawLogo.tsx` from this directory.
  The welcome screen renders that component, so the own icon and name appear there.
  The build fails when the welcome screen no longer uses it.
- Sets the title and the `title`, `og:site_name`, `og:title` and `twitter:title` tags in `excalidraw-app/index.html`.
- Sets `name` and `short_name` of the PWA manifest in `excalidraw-app/vite.config.mts`.
- Overwrites the favicon, touch and manifest icons in `public/` with PNG, ICO and SVG files rendered from `icon.svg`.
  The Vite config serves that directory from the repository root, not from `excalidraw-app/`.

Every file and string it changes must exist upstream and must differ afterwards, or the build fails.

`rebrand.sh verify` checks the built output after the build:

- Every icon in the output is byte for byte the branded icon, so upstream's icons fail the build.
- A JavaScript bundle in `assets/` contains the new name, so the logo component made it into the build.
- `index.html` carries the new title.
- The PWA manifest carries the new name and short name.

Left as upstream ships it:

- Texts inside menus and dialogs that mention Excalidraw.
- Links to upstream's services.

## Development

A new upstream version:

1. In the Dockerfile, set `EXCALIDRAW_VERSION` to the release tag and `EXCALIDRAW_COMMIT` to its commit:
   `git ls-remote --tags https://github.com/excalidraw/excalidraw.git <tag>`.
   For an annotated tag, take the `^{}` line.
2. Compare upstream's `Dockerfile` with this one: the install and build commands and the build output directory.
3. Build the image. A failure from `rebrand.sh` names the file upstream moved.
4. Commit with a Conventional Commit scoped to `draw-ostendorf-cloud`. release-me derives the image version from it.

Renovate does not see the upstream version and commit, because they are `ARG` values.
They stay a manual bump until a Renovate custom manager covers them.

Change the logo by editing `icon.svg`.
Change how the logo is drawn by editing `ExcalidrawLogo.tsx`.

## License

The files in this directory are Apache-2.0, see [LICENSE](../../LICENSE).

The image also contains [Excalidraw](https://github.com/excalidraw/excalidraw), which is MIT licensed.
Copyright (c) 2020 Excalidraw.
Its license text is in the image at `/usr/share/licenses/excalidraw/LICENSE`.
The image label `org.opencontainers.image.licenses` is `Apache-2.0 AND MIT`.
