# SPDX-License-Identifier: Apache-2.0
import json
import os
import re
import subprocess
import sys
from pathlib import Path

IMAGE = "ghcr.io/ostendorf-cloud/images/remote-ostendorf-cloud"
NUMBER = r"(?:0|[1-9][0-9]*)"
RELEASE = rf"remote-ostendorf-cloud/v({NUMBER}\.{NUMBER}\.{NUMBER})"
ARCHES = ("amd64", "arm64")


def version(event, ref, sha):
    if event == "workflow_dispatch" and ref == "refs/heads/main":
        return "candidate-" + sha[:12]
    if event == "release" and (match := re.fullmatch("refs/tags/" + RELEASE, ref)):
        return match[1]
    raise ValueError("Expected a stable component release or manual run on main")


def output(name, value):
    with open(os.environ["GITHUB_OUTPUT"], "a") as stream:
        print(f"{name}={value}", file=stream)


def digest(value):
    if not re.fullmatch(r"sha256:[0-9a-f]{64}", value):
        raise ValueError("Invalid image digest")
    return value


def lookup(tag):
    result = subprocess.run(["crane", "digest", tag], text=True, capture_output=True)
    if result.returncode and ": MANIFEST_UNKNOWN:" in result.stderr.strip().split("\n")[-1]:
        return None
    if result.returncode:
        sys.exit(result.stderr)
    return digest(result.stdout.strip())


def validate_index(index, arches):
    platforms = {}
    attestations = set()
    for entry in index["manifests"]:
        annotations = entry.get("annotations", {})
        if annotations.get("vnd.docker.reference.type") == "attestation-manifest":
            attestations.add(annotations["vnd.docker.reference.digest"])
        else:
            platform = entry["platform"]
            if platform["os"] != "linux" or platform["architecture"] in platforms:
                raise ValueError("Unexpected platform")
            platforms[platform["architecture"]] = digest(entry["digest"])
    if set(platforms) != set(arches) or set(platforms.values()) != attestations:
        raise ValueError("Missing or unexpected platforms or attestations")
    return platforms


def check_predicates(manifest):
    types = {layer.get("annotations", {}).get("in-toto.io/predicate-type", "")
             for layer in manifest["layers"]}
    if "https://spdx.dev/Document" not in types or not any(
            t.startswith("https://slsa.dev/provenance/") for t in types):
        raise ValueError("Both SBOM and provenance are required")


def inspect_index(ref, arches, tag, sha):
    index = json.loads(subprocess.check_output(["crane", "manifest", ref]))
    platforms = validate_index(index, arches)
    for entry in index["manifests"]:
        if entry["digest"] not in platforms.values():
            attestation = IMAGE + "@" + digest(entry["digest"])
            check_predicates(json.loads(subprocess.check_output(["crane", "manifest", attestation])))
    for value in platforms.values():
        config = json.loads(subprocess.check_output(["crane", "config", IMAGE + "@" + value]))
        labels = config["config"]["Labels"]
        if (labels["org.opencontainers.image.revision"] != sha or
                labels["org.opencontainers.image.version"] != tag):
            raise ValueError("Existing image belongs to a different build")
    return platforms


def merge(tag, sha, existing):
    target = IMAGE + ":" + tag
    current = lookup(target)
    if existing:
        if current != digest(existing):
            raise ValueError("Tag changed during retry")
    else:
        refs = []
        expected = {}
        for arch in ARCHES:
            value = digest(Path(f"digests/{arch}").read_text().strip())
            ref = IMAGE + "@" + value
            expected.update(inspect_index(ref, [arch], tag, sha))
            refs.append(ref)
        if current or lookup(target):
            raise ValueError("Refusing to overwrite an existing version")
        subprocess.run(["docker", "buildx", "imagetools", "create", "-t", target, *refs], check=True)
        current = lookup(target)
    ref = IMAGE + "@" + digest(current)
    platforms = inspect_index(ref, ARCHES, tag, sha)
    if not existing and platforms != expected:
        raise ValueError("Index differs from scanned images")
    output("digest", current)


def sign(value, ref):
    target = IMAGE + "@" + digest(value)
    identity = "https://github.com/ostendorf-cloud/images/.github/workflows/publish.yaml@" + ref
    verify = ["cosign", "verify", "--certificate-identity", identity,
              "--certificate-oidc-issuer", "https://token.actions.githubusercontent.com", target]
    result = subprocess.run(verify, text=True, stderr=subprocess.PIPE)
    if result.returncode:
        if "Error: no signatures found" not in result.stderr.splitlines():
            sys.exit(result.stderr)
        subprocess.run(["cosign", "sign", "--yes", target], check=True)
        subprocess.run(verify, check=True)


if __name__ == "__main__":
    sha = os.environ["GITHUB_SHA"]
    ref = os.environ["GITHUB_REF"]
    tag = version(os.environ["GITHUB_EVENT_NAME"], ref, sha)
    match sys.argv[1]:
        case "prepare":
            if tag.startswith("candidate-"):
                head = subprocess.check_output(["git", "ls-remote", "https://github.com/ostendorf-cloud/images.git",
                                                "refs/heads/main"], text=True).split()[0]
                if head != sha:
                    sys.exit("Main moved. Start a new candidate.")
            output("tag", tag)
            output("existing", lookup(IMAGE + ":" + tag) or "")
        case "merge":
            merge(tag, sha, os.environ["EXISTING"])
        case "sign":
            if tag.startswith("candidate-"):
                sys.exit("Candidates stay unsigned")
            sign(os.environ["DIGEST"], ref)
        case _:
            sys.exit("Unknown operation")
