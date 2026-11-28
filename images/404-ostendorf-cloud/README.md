# 404-ostendorf-cloud

The catch all 404 page for unknown hosts and paths.
A small Go server shows "404 - Page Not Found" on a random landscape photo from Unsplash.
It credits the photographer and links the privacy policy and the imprint.

## What it does

Every path answers HTTP 404 with the page, except these two:

| Path | Answer |
| --- | --- |
| `/healthz` | 200 `ok`, never calls Unsplash, meant for probes |
| `/static/*` | the embedded stylesheet |

- The template and the stylesheet are embedded in the binary.
- The only external request a browser makes is the photo on `images.unsplash.com`.
- The Content Security Policy allows no other image source.

## Photos and the rate limit

- The demo rate limit of Unsplash is 50 requests per hour.
- The server keeps the current photo for `PHOTO_CACHE_TTL` and asks the API at most once per TTL.
- A failed refresh is logged once and the last good photo stays.
- The next attempt waits a full TTL as well.
- Without a photo, or without an access key, the page shows a gradient and no credit.
- The page hotlinks `urls.regular` and asks for a wider rendition (`w=2400`, `q=80`).
- Both credit links carry `utm_source=404.ostendorf.cloud&utm_medium=referral`, as the Unsplash API guidelines require.
- The API is asked with `content_filter=high`, since the page is public.

## Use

```sh
docker run --rm -p 8080:8080 ghcr.io/ostendorf-cloud/images/404-ostendorf-cloud:<version>
```

Without `UNSPLASH_ACCESS_KEY_FILE` the page shows the gradient.
To see photos, put an access key into a file and mount it into the container.

## Configuration

| Variable | Default | Required | Meaning |
| --- | --- | --- | --- |
| `LISTEN_ADDR` | `:8080` | no | address the server listens on |
| `UNSPLASH_ACCESS_KEY_FILE` | unset | no | file holding the Unsplash access key, read once at start and trimmed |
| `UNSPLASH_QUERY` | `landscape` | no | search term for the random photo |
| `PHOTO_CACHE_TTL` | `15m` | no | how long a photo is kept, as a Go duration |

- An unset or unreadable key file means no photos.
- The key is never logged.
- Logs are JSON on stdout: one line at start, one per failed refresh, one at shutdown.
- There are no per request logs.
- The server shuts down gracefully on SIGTERM.

## Development

Run from this directory:

```sh
LISTEN_ADDR=127.0.0.1:8080 go run .
go vet ./...
go test ./...
```

- The tests are hermetic.
- A fake Unsplash handler and a fake clock stand in for the API and the time.
- The Dockerfile runs `go vet` and `go test` on the build platform.
- It cross compiles a static binary for the target platform.
- It copies the binary and the CA bundle into a scratch image that runs as user 65532.
- The image is built for `linux/amd64` and `linux/arm64`.

## License

Apache-2.0, see [LICENSE](../../LICENSE).
