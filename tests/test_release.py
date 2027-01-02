# SPDX-License-Identifier: Apache-2.0
import io
import json
import re
import subprocess
import tempfile
import tomllib
import unittest
from contextlib import chdir
from pathlib import Path
from unittest.mock import Mock, call, patch
from urllib.error import URLError

from scripts import publish
from smoke import probe, run_args

SHA = "1234567890abcdef" * 2 + "12345678"
DIGEST = "sha256:" + "a" * 64
REF = "refs/tags/remote-ostendorf-cloud/v0.1.0"
IMAGE = "ghcr.io/ostendorf-cloud/images/remote-ostendorf-cloud"


def index(platforms, attested=None):
    """An index with the given digest per architecture and an attestation for each digest."""
    return {"manifests": [
        *({"platform": {"os": "linux", "architecture": arch}, "digest": value} for arch, value in platforms),
        *({"digest": "sha256:" + "e" * 64, "annotations": {
            "vnd.docker.reference.type": "attestation-manifest",
            "vnd.docker.reference.digest": value}} for value in attested or [value for _, value in platforms]),
    ]}


class ReleaseTests(unittest.TestCase):
    def test_only_stable_component_or_main_candidate(self):
        for component in publish.COMPONENTS:
            ref = f"refs/tags/{component}/v0.1.0"
            with self.subTest(component=component):
                self.assertEqual(publish.version("release", ref, SHA, component), "0.1.0")
                self.assertEqual(publish.version("workflow_dispatch", "refs/heads/main", SHA, component),
                                 "candidate-1234567890ab")
                for bad in [ref + "-rc.1", ref + "+build", ref + "\n", ref.replace("v0.", "v00."),
                            ref.replace("v0", "0"), ref + "/v0.1.0", "refs/tags/v0.1.0",
                            ref.replace("refs/tags/", "refs/heads/"),
                            "refs/tags/other/v0.1.0", f"refs/tags/{component}/v1",
                            f"refs/tags/{component}/latest", "refs/heads/main"]:
                    with self.assertRaises(ValueError):
                        publish.version("release", bad, SHA, component)
                for event in ["pull_request", "workflow_dispatch", "push"]:
                    with self.assertRaises(ValueError):
                        publish.version(event, ref, SHA, component)

    def test_tag_and_destination_belong_to_the_selected_component(self):
        self.assertEqual([publish.image_name(name) for name in publish.COMPONENTS],
                         [IMAGE, "ghcr.io/ostendorf-cloud/images/404-ostendorf-cloud"])
        with self.assertRaises(ValueError):
            publish.version("release", REF, SHA, "404-ostendorf-cloud")
        for name in ["", "other", "404-ostendorf-cloud/v1", "../404-ostendorf-cloud", "404-ostendorf-cloud\n"]:
            with self.assertRaises(ValueError):
                publish.image_name(name)
            with self.assertRaises(ValueError):
                publish.version("workflow_dispatch", "refs/heads/main", SHA, name)

    def test_index_needs_exactly_both_platforms(self):
        other = "sha256:" + "b" * 64
        both = [("amd64", DIGEST), ("arm64", other)]
        self.assertEqual(publish.validate_index(index(both), publish.ARCHES), dict(both))
        for platforms, attested in [
            (both[:1], None), (both[1:], None), ([], None),
            ([*both, ("riscv64", DIGEST)], None), ([both[0], both[0]], None),
            (both, [DIGEST]), (both, [DIGEST, "sha256:" + "c" * 64]),
        ]:
            with self.subTest(platforms=platforms, attested=attested), self.assertRaises(ValueError):
                publish.validate_index(index(platforms, attested), publish.ARCHES)

    def test_merge_joins_the_scanned_digests_in_the_own_repository(self):
        digests = {"amd64": DIGEST, "arm64": "sha256:" + "b" * 64}
        joined = "sha256:" + "c" * 64
        for component in publish.COMPONENTS:
            image = publish.image_name(component)
            for final in [digests, {**digests, "arm64": "sha256:" + "d" * 64}]:
                with (self.subTest(component=component, final=final),
                      tempfile.TemporaryDirectory() as directory, chdir(directory),
                      patch.object(publish, "lookup", side_effect=[None, None, joined]),
                      patch.object(publish, "inspect_index", side_effect=[
                          {"amd64": digests["amd64"]}, {"arm64": digests["arm64"]}, final]) as inspect,
                      patch.object(publish, "output") as output,
                      patch("scripts.publish.subprocess.run") as run):
                    Path("digests").mkdir()
                    for arch, value in digests.items():
                        Path("digests", arch).write_text(value + "\n")
                    if final == digests:
                        publish.merge(image, "0.1.0", SHA, "")
                        output.assert_called_once_with("digest", joined)
                    else:
                        with self.assertRaises(ValueError):
                            publish.merge(image, "0.1.0", SHA, "")
                        output.assert_not_called()
                    self.assertEqual(run.call_args.args[0][4:], [
                        "-t", image + ":0.1.0", *(image + "@" + value for value in digests.values())])
                    self.assertEqual({entry.args[0] for entry in inspect.call_args_list}, {image})

    def test_attestation_must_reference_the_platform(self):
        entry = {"platform": {"os": "linux", "architecture": "amd64"}, "digest": DIGEST}
        annotation = {"vnd.docker.reference.type": "attestation-manifest",
                      "vnd.docker.reference.digest": DIGEST}
        index = {"manifests": [entry, {"annotations": annotation}]}
        self.assertEqual(publish.validate_index(index, ["amd64"]), {"amd64": DIGEST})
        with self.assertRaises(ValueError):
            publish.validate_index(index, publish.ARCHES)
        annotation["vnd.docker.reference.digest"] = "sha256:" + "b" * 64
        with self.assertRaises(ValueError):
            publish.validate_index(index, ["amd64"])

    def test_sbom_alone_does_not_prove_provenance(self):
        manifest = {"layers": [{"annotations": {"in-toto.io/predicate-type": "https://spdx.dev/Document"}}]}
        with self.assertRaises(ValueError):
            publish.check_predicates(manifest)
        manifest["layers"].append({"annotations": {"in-toto.io/predicate-type": "https://slsa.dev/provenance/v1"}})
        publish.check_predicates(manifest)

    @patch("scripts.publish.lookup", return_value=DIGEST)
    @patch("scripts.publish.subprocess.run")
    def test_retry_never_moves_tag(self, run, lookup):
        with patch.object(publish, "inspect_index"), patch.object(publish, "output"):
            publish.merge(IMAGE, "0.1.0", SHA, DIGEST)
            with self.assertRaises(ValueError):
                publish.merge(IMAGE, "0.1.0", SHA, "sha256:" + "b" * 64)
        run.assert_not_called()

    @patch("scripts.publish.subprocess.run")
    def test_sign_only_when_absent(self, run):
        run.return_value = subprocess.CompletedProcess([], 0)
        publish.sign(IMAGE, DIGEST, REF)
        self.assertEqual(run.call_count, 1)
        run.reset_mock()
        run.return_value = subprocess.CompletedProcess([], 1, stderr="Error: unexpected identity")
        with self.assertRaises(SystemExit):
            publish.sign(IMAGE, DIGEST, REF)
        self.assertEqual(run.call_count, 1)
        run.reset_mock()
        run.return_value = subprocess.CompletedProcess([], 1, stderr="Error: no signatures found\n")
        publish.sign(IMAGE, DIGEST, REF)
        self.assertEqual([call.args[0][1] for call in run.call_args_list], ["verify", "sign", "verify"])
        self.assertIn("publish.yaml@" + REF, " ".join(run.call_args.args[0]))


class WorkflowTests(unittest.TestCase):
    def test_both_images_start_at_0_1_0(self):
        config = Path("release-me.yaml").read_text()
        versions = re.findall(r"^  ([\w-]+):\n    path: [^\n]+\n    initial-version: (\S+)$", config, re.M)
        self.assertEqual(dict(versions), dict.fromkeys(publish.COMPONENTS, "0.1.0"))

    def test_every_file_lists_the_same_components(self):
        components = list(publish.COMPONENTS)
        read = lambda path: Path(path).read_text()
        self.assertEqual(re.findall(r"^  ([\w-]+):$", read("release-me.yaml"), re.M), components)
        self.assertEqual(re.findall(r"^ +path: build/([\w-]+)$", read("release-me.yaml"), re.M), components)
        candidate = read(".github/workflows/release-candidate.yaml")
        self.assertEqual(re.search(r"options: \[(.*)\]", candidate)[1].split(", "), components)
        publishing = read(".github/workflows/publish.yaml")
        self.assertEqual(re.findall(r"refs/tags/([\w-]+)/v'", publishing), components)
        self.assertIn("^(" + "|".join(components) + ")/v", publishing)
        for component in components:
            self.assertTrue(Path("build", component, "Containerfile").is_file())

    def test_every_filtered_job_has_paths(self):
        workflow = Path(".github/workflows/check.yaml").read_text()
        jobs = set(re.findall(r"^  ([\w-]+):$", workflow.split("\njobs:\n")[1], re.M))
        paths = json.loads(Path(".github/affected-checks.json").read_text())
        self.assertEqual(jobs - {"affected", "common", "dependency-review"}, set(paths) - {"always"})
        for job in set(paths) - {"always"}:
            self.assertIn(f"fromJSON(needs.affected.outputs.checks), '{job}')", workflow)
            self.assertIn(f"run: task check:{job}\n", workflow)

    def test_image_builds_with_the_checked_go_version(self):
        version = tomllib.loads(Path("mise.toml").read_text())["tools"]["go"]
        self.assertIn(f"golang:{version}-", Path("build/404-ostendorf-cloud/Containerfile").read_text())


class SmokeTests(unittest.TestCase):
    def test_hardened_run(self):
        ref = IMAGE + "@" + DIGEST
        for user in [None, "101:101"]:
            args = run_args(ref, user)
            self.assertEqual(args[:7], ["docker", "run", "--detach", "--read-only",
                                         "--cap-drop=ALL", "--security-opt=no-new-privileges", "-p"])
            self.assertEqual(args[7:], ["127.0.0.1::8080", *(["--user", user] if user else []), ref])
            self.assertEqual(run_args(ref, user, ["--env", "A=b"])[-len(args[8:]) - 2:],
                             ["--env", "A=b", *args[8:]])

    def test_probe_timeout_and_readiness(self) -> None:
        base = "http://127.0.0.1:8080"
        for error in (URLError, ConnectionResetError):
            with self.subTest(error=error.__name__):
                request = Mock(side_effect=error("starting"))
                with self.assertRaises(error):
                    probe(base, request, iter([0, 19, 20]).__next__, Mock())
                self.assertEqual(request.call_args_list, [call(base + "/healthz", timeout=2)] * 2)

    def test_probe_continues_after_startup_reset(self) -> None:
        base = "http://127.0.0.1:8080"
        request = Mock(side_effect=[
            ConnectionResetError("starting"),
            io.BytesIO(b'{"status":"ok"}'),
            ConnectionResetError("page"),
        ])
        sleep = Mock()

        with self.assertRaisesRegex(ConnectionResetError, "page"):
            probe(base, request, iter([0, 1]).__next__, sleep)

        sleep.assert_called_once_with(0.25)
        self.assertEqual(request.call_args_list, [
            call(base + "/healthz", timeout=2),
            call(base + "/healthz", timeout=2),
            call(base + "/", timeout=5),
        ])
