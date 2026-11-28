# remote-ostendorf-cloud

The static support page at `remote.ostendorf.cloud`.
It explains how to install the RustDesk client and point it at the self hosted RustDesk server.
The ID server and the relay server is `rustdesk.ostendorf.systems`.

## What it does

- Serves one page: a download section and four steps to configure the custom server.
- The "Copy Server Settings" button in step 3 puts RustDesk's export string on the clipboard.
- Answers `/healthz` with `ok` for probes.
- Runs as the unprivileged nginx user 101 on port 8080.

## Use

```sh
docker run --rm -p 8080:8080 ghcr.io/ostendorf-cloud/images/remote-ostendorf-cloud:<version>
```

Open <http://localhost:8080>.
The copy button uses the Clipboard API where the browser offers it.
On plain HTTP it falls back to a hidden textarea.

## Configuration

The image has no environment variables. The server block is in `nginx.conf`.

The server settings appear twice and must change together:

- `index.html` shows ID server, relay server and public key in step 3.
- `script.js` holds the string the copy button copies.

That string is RustDesk's export format.
It is the JSON object `{"host":…,"relay":…,"api":"","key":…}` without spaces, base64 encoded, and the whole result reversed.
To change it, reverse the string, decode it, edit the JSON, then encode and reverse again.
Pasting it into the ID/Relay server dialog of a RustDesk client is the quickest test.

## Development

Preview the page from this directory:

```sh
python3 -m http.server
```

Then open <http://localhost:8000>.
The image is built for `linux/amd64` and `linux/arm64`.

## License

Apache-2.0, see [LICENSE](../../LICENSE).
