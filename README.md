# images

The container images of the ostendorf.cloud home cluster, one directory each.

## What it does

- Holds the Dockerfile and the sources of every image the cluster runs and no public project ships.
- Builds each image for `linux/amd64` and `linux/arm64`.
- Publishes each image to ghcr, versioned on its own.

## Install

- Pull a released image:

  ```sh
  docker pull ghcr.io/ostendorf-cloud/images/<name>:<version>
  ```

## Use

- Every image runs as a non root user.
- Every base image is pinned by the digest of its multi-platform manifest list.
- An image is configured through the environment variables or arguments its own directory documents.

## Development

- Install the pinned tools:

  ```sh
  mise install
  ```

- Run every check:

  ```sh
  task check
  ```

- List the individual checks:

  ```sh
  task --list
  ```

Layout:

- `images/<name>/` holds one image: its `Dockerfile`, its sources and its own `README.md`.
- Nothing is shared between two image directories.
- `scripts/list-images.sh` lists the images from the tree. The workflows build and publish that list.
- `scripts/changed-images.sh <base ref>` lists only the images a pull request changes.
- Every image is one component in `release-me.yaml`, so a change to one image releases only that image.
- A pull request builds the images it changes for both platforms without pushing.
- A change to `.github/workflows/checks.yaml` or `scripts/` builds every image, and so does a push to `main`.
- A pull request that changes no image runs no build.

Releases are driven by release-me.
Merging a release pull request tags the component as `<name>/v<version>` and publishes its release.
The publish workflow then pushes that one image to ghcr as `<version>` and, except for a pre-release, as `latest`.
`CHANGELOG.md` of each image is generated and never edited by hand.

## License

Apache-2.0, see [LICENSE](LICENSE).
