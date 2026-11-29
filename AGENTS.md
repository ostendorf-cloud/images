# images

The container images of the ostendorf.cloud home cluster. One directory per image, each released on its own.
This succeeds `old_images`, which published to both Harbor and ghcr and used release-please.

The global baseline already applies here and is not repeated below.

## Layout

- `images/<name>/` is one image: its `Dockerfile`, its sources and its own `README.md`.
- Nothing is shared between two image directories.
- `Taskfile.yaml` holds the checks. `mise.toml` pins every tool.
- An image that grows into a product of its own moves into its own repository.

## Scope

Decided by the owner on 2026-11-29. The images arrive in later pull requests, one per image.

- Kept: `ip-ostendorf-cloud`, `404-ostendorf-cloud`, `kubectl`, `open-archiver`, `remote-ostendorf-cloud`.
- `remote-ostendorf-cloud` drops `image_2_old.png` when it moves over.
- `draw-ostendorf-cloud` is upstream Excalidraw with its own logo, served as `draw.ostendorf.cloud`.
- Dropped: `more-ostendorf-link` and `ostendorf-dev` live in their own repositories.
- Dropped: `otp-ostendorf-cloud`.

## Commands

```sh
mise install
task check
```

- `task check` runs the lint tasks one after another. CI calls the small `lint:*` tasks.
- The remote include of `lint:agents-md` needs `--trusted-hosts github.com` without a terminal and in CI.

## Image rules

- Every image ships `linux/amd64` and `linux/arm64`. See `container-images`.
- Every base image is pinned by its manifest list digest.
- Every image runs as a non root user.
- The registry is ghcr only. No Harbor push, no second registry.
- One release-me component per image, so a change to one image releases only that image.
- A tag is never overwritten.
- A change to an image is a Conventional Commit scoped to that image.
- `hadolint` must pass on every Dockerfile once the first image lands.

## Workflows

- `checks.yaml` runs one job per lint task and builds images on both platforms without pushing.
- A pull request builds only the images with changed files under `images/<name>/`.
- A change to `.github/workflows/checks.yaml` or `scripts/` builds every image. A push to `main` does too.
- A pull request that changes no image builds nothing, and `docker-build` is skipped.
- `publish.yaml` runs on a published release and pushes only the image the tag `<name>/v<version>` names.
- `scripts/list-images.sh` discovers the images from `images/*/Dockerfile`. No workflow lists an image by hand.
- `scripts/changed-images.sh <base ref>` narrows that list to the changed images.
- The `images` job checks out with full history, because the script diffs against the merge base.
- `release-me.yaml` lists one component per image directory. A new image adds its component there.
- Every `task` call in CI passes `--trusted-hosts github.com`, because of the remote include.
- No `docs/adr` or `docs/concepts` exists until a record needs one.
