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

Planned layout:

- `images/<name>/` holds one image: its `Dockerfile`, its sources and its own `README.md`.
- Nothing is shared between two image directories.
- Every image is one release-me component, so a change to one image releases only that image.
- A pull request builds every changed image for both platforms.

Releases are driven by release-me.
Merging the release pull request tags the component and pushes its image to ghcr.
`CHANGELOG.md` is generated and never edited by hand.

## License

Apache-2.0, see [LICENSE](LICENSE).
