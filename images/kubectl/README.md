# kubectl

kubectl on Alpine, for Jobs that apply something to the cluster and then check that it arrived.

## What it does

- Upstream's `registry.k8s.io/kubectl` is distroless: no shell, no `wget`, no `sha256sum`.
- This image lifts the binary out of it onto Alpine.
- A Job can then download a manifest, verify its checksum, apply it and wait for a condition in one container.
- The `install-crds` chart uses it.

## Use

```sh
docker run --rm ghcr.io/ostendorf-cloud/images/kubectl:<version> version --client
```

- Runs as `65534:65534`.
- The entrypoint is `kubectl`. Pass the arguments after the image name.
- To reach the shell, override the entrypoint: `--entrypoint sh` in Docker, `command: ["/bin/sh", "-c"]` in a Job.
- Built for `linux/amd64` and `linux/arm64`.

## Version

- The image tag is the image's own version. release-me derives it from Conventional Commits.
- The tag does not carry the kubectl version, because release-me versions follow commits only.
- The kubectl version is the tag in the `FROM registry.k8s.io/kubectl` line of the `Dockerfile`.
- Read it from a running image with `version --client`.

## Version skew

- The kubectl minor version tracks the cluster's.
- Kubernetes supports one minor of skew, more is not supported.
- A cluster upgrade raises the kubectl `FROM` in the same change.

## Development

- Both bases are pinned by their manifest list digest.
- Renovate keeps the tags and digests current.
- Resolve a digest with `docker buildx imagetools inspect <image>:<tag>`.
- Pin the digest printed at the top, not one of the `Platform:` entries.
