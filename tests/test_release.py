# SPDX-License-Identifier: Apache-2.0
import io
import subprocess
import unittest
from unittest.mock import Mock, call, patch
from urllib.error import URLError

from scripts import publish
from smoke import probe, run_args

SHA = "1234567890abcdef" * 2 + "12345678"
DIGEST = "sha256:" + "a" * 64
REF = "refs/tags/remote-ostendorf-cloud/v1.1.0"


class ReleaseTests(unittest.TestCase):
    def test_only_stable_component_or_main_candidate(self):
        self.assertEqual(publish.version("release", REF, SHA), "1.1.0")
        self.assertEqual(publish.version("workflow_dispatch", "refs/heads/main", SHA),
                         "candidate-1234567890ab")
        for ref in [REF + "-rc.1", REF + "+build", REF + "\n", REF.replace("1.1", "01.1"),
                    "refs/tags/other/v1.1.0", "refs/heads/main"]:
            with self.assertRaises(ValueError):
                publish.version("release", ref, SHA)
        for event in ["pull_request", "workflow_dispatch", "push"]:
            with self.assertRaises(ValueError):
                publish.version(event, REF, SHA)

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
            publish.merge("1.1.0", SHA, DIGEST)
            with self.assertRaises(ValueError):
                publish.merge("1.1.0", SHA, "sha256:" + "b" * 64)
        run.assert_not_called()

    @patch("scripts.publish.subprocess.run")
    def test_sign_only_when_absent(self, run):
        run.return_value = subprocess.CompletedProcess([], 0)
        publish.sign(DIGEST, REF)
        self.assertEqual(run.call_count, 1)
        run.reset_mock()
        run.return_value = subprocess.CompletedProcess([], 1, stderr="Error: unexpected identity")
        with self.assertRaises(SystemExit):
            publish.sign(DIGEST, REF)
        self.assertEqual(run.call_count, 1)
        run.reset_mock()
        run.return_value = subprocess.CompletedProcess([], 1, stderr="Error: no signatures found\n")
        publish.sign(DIGEST, REF)
        self.assertEqual([call.args[0][1] for call in run.call_args_list], ["verify", "sign", "verify"])
        self.assertIn("publish.yaml@" + REF, " ".join(run.call_args.args[0]))


class SmokeTests(unittest.TestCase):
    def test_hardened_run(self):
        ref = "ghcr.io/ostendorf-cloud/images/remote-ostendorf-cloud@" + DIGEST
        self.assertEqual(publish.IMAGE + "@" + DIGEST, ref)
        for user in [None, "101:101"]:
            args = run_args(ref, user)
            self.assertEqual(args[:7], ["docker", "run", "--detach", "--read-only",
                                         "--cap-drop=ALL", "--security-opt=no-new-privileges", "-p"])
            self.assertEqual(args[7:], ["127.0.0.1::8080", *(["--user", user] if user else []), ref])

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
