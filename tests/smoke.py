# SPDX-License-Identifier: Apache-2.0
import json
import subprocess
import sys
import time
import re
from urllib.error import HTTPError, URLError
from urllib.request import urlopen


def run_args(image, user):
    return ["docker", "run", "--detach", "--read-only", "--cap-drop=ALL",
            "--security-opt=no-new-privileges", "-p", "127.0.0.1::8080",
            *(["--user", user] if user else []), image]


def probe(base, request=urlopen, clock=time.monotonic, sleep=time.sleep):
    deadline = clock() + 20
    while True:
        try:
            with request(base + "/healthz", timeout=2) as response:
                assert json.load(response)["status"] == "ok"
            break
        except (URLError, ConnectionResetError):
            if clock() >= deadline:
                raise
            sleep(0.25)

    assets = set()
    for prefix in ["/", "/en/"]:
        for page in ["", "imprint/", "privacy/"]:
            with request(base + prefix + page, timeout=5) as response:
                html = response.read().decode()
                assert "__ss_" not in html
                if not page:
                    assert html.count("<code>rustdesk.ostendorf.cloud</code>") == 2
                else:
                    assert "https://simon-ostendorf.de/" + page.rstrip("/") in html
                assets.update(re.findall(r'(?:src|href)="(/[^"]+)"', html))
    for path in assets:
        with request(base + path, timeout=5) as response:
            assert response.read(), path
    try:
        request(base + "/missing", timeout=5)
    except HTTPError as error:
        assert error.code == 404
    else:
        raise AssertionError("Expected 404")


def smoke(image):
    config = json.loads(subprocess.check_output(["docker", "image", "inspect", image]))[0]
    assert config["Config"]["User"] == "65532:65532"
    for user in [None, "101:101"]:
        container = subprocess.check_output(run_args(image, user), text=True).strip()
        try:
            addr = subprocess.check_output(["docker", "port", container, "8080/tcp"], text=True)
            probe("http://" + addr.strip())
        except Exception:
            subprocess.run(["docker", "logs", container])
            raise
        finally:
            subprocess.run(["docker", "rm", "-f", container], check=True)


if __name__ == "__main__":
    smoke(sys.argv[1])
