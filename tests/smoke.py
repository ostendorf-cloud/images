# SPDX-License-Identifier: Apache-2.0
import html as markup
import json
import re
import subprocess
import sys
import tempfile
import threading
import time
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

KEY = "smoke-test-key"
MARKER = "synthetic-query-marker"


def run_args(image, user, options=()):
    return ["docker", "run", "--detach", "--read-only", "--cap-drop=ALL",
            "--security-opt=no-new-privileges", "-p", "127.0.0.1::8080",
            *options, *(["--user", user] if user else []), image]


def wait_healthy(base, healthy, request, clock, sleep):
    deadline = clock() + 20
    while True:
        try:
            with request(base + "/healthz", timeout=2) as response:
                assert healthy(response.read())
            break
        except (URLError, ConnectionResetError):
            if clock() >= deadline:
                raise
            sleep(0.25)


def probe(base, request=urlopen, clock=time.monotonic, sleep=time.sleep):
    wait_healthy(base, lambda body: json.loads(body)["status"] == "ok", request, clock, sleep)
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


def not_found(url, language):
    try:
        urlopen(Request(url, headers={"Accept-Language": language}), timeout=10)
    except HTTPError as error:
        assert error.code == 404
        assert error.headers["Cache-Control"] == "no-store"
        assert error.headers["Referrer-Policy"] == "no-referrer"
        return error.read().decode()
    raise AssertionError("Expected 404")


def probe_error_page(base, configured):
    wait_healthy(base, lambda body: body == b"ok", urlopen, time.monotonic, time.sleep)
    address = "shop.example.com/a+b&c%2Fd"
    for language, heading in [("de", "Hier gibt es nichts zu sehen"), ("en", "Nothing to see here")]:
        html = not_found(f"{base}/?host=shop.example.com&path=/a+b&c%2Fd?token={MARKER}", language)
        assert f">{heading}</h1>" in html
        assert MARKER not in html
        assert (f">{address}</div>" in markup.unescape(html)) == configured
        assert ("mailto:reports@example.com?" in html) == configured
        assert ("https://images.unsplash.com/photo-1" in html) == configured
        assert ("Ada Example" in html) == configured
        bare = not_found(base + "/", language)
        assert f">{heading}</h1>" in bare and "shop.example.com" not in bare
        for path in re.findall(r'(?:src|href)="(/[^"]+)"', html):
            with urlopen(base + path, timeout=5) as response:
                assert response.read(), path


class FakeUnsplash(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200 if self.headers["Authorization"] == "Client-ID " + KEY else 401)
        self.end_headers()
        self.wfile.write(json.dumps({
            "urls": {"regular": "https://images.unsplash.com/photo-1?w=1080"},
            "links": {"html": "https://unsplash.com/photos/1"},
            "user": {"name": "Ada Example", "links": {"html": "https://unsplash.com/@ada"}},
        }).encode())

    def log_message(self, *args):
        pass


@contextmanager
def error_page_options():
    # The container reaches the fake through the bridge, so it cannot listen on localhost only.
    with ThreadingHTTPServer(("0.0.0.0", 0), FakeUnsplash) as server, tempfile.TemporaryDirectory() as directory:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        key = Path(directory, "key")
        key.write_text(KEY)
        key.chmod(0o444)
        try:
            yield ["--add-host=host.docker.internal:host-gateway",
                   "--volume", f"{key}:/run/unsplash-key:ro",
                   "--env", "UNSPLASH_ACCESS_KEY_FILE=/run/unsplash-key",
                   "--env", f"UNSPLASH_API_URL=http://host.docker.internal:{server.server_port}",
                   "--env", "ALLOWED_DOMAINS=example.com",
                   "--env", "REPORT_EMAIL=reports@example.com"]
        finally:
            server.shutdown()


def run(image, user, check, options=()):
    container = subprocess.check_output(run_args(image, user, options), text=True).strip()
    try:
        addr = subprocess.check_output(["docker", "port", container, "8080/tcp"], text=True)
        check("http://" + addr.strip())
        return subprocess.check_output(["docker", "logs", container], text=True, stderr=subprocess.STDOUT)
    except Exception:
        subprocess.run(["docker", "logs", container])
        raise
    finally:
        subprocess.run(["docker", "rm", "-f", container], check=True)


def smoke(component, image):
    config = json.loads(subprocess.check_output(["docker", "image", "inspect", image]))[0]
    assert config["Config"]["User"] == "65532:65532"
    for user in [None, "101:101"]:
        if component == "remote-ostendorf-cloud":
            run(image, user, probe)
            continue
        assert component == "404-ostendorf-cloud", component
        run(image, user, lambda base: probe_error_page(base, False))
        with error_page_options() as options:
            logs = run(image, user, lambda base: probe_error_page(base, True), options)
        for secret in [KEY, MARKER, "shop.example.com", "reports@example.com"]:
            assert secret not in logs, secret


if __name__ == "__main__":
    smoke(sys.argv[1], sys.argv[2])
