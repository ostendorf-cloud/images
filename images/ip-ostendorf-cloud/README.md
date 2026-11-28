# ip-ostendorf-cloud

Answers with the address a request comes from.
It serves `ip.ostendorf.cloud` for both families, `ipv4.ostendorf.cloud` for IPv4 and `ipv6.ostendorf.cloud` for IPv6.
The three names differ only in DNS. The image is the same.

## What it does

| Path | Answer |
| --- | --- |
| `/` | the address as plain text |
| `/json` | `{"ip":"<address>"}` |
| `/healthz` | `ok` |

- Every other path answers 404.
- Every answer carries `Cache-Control: no-store`.
- Every answer allows any origin, since the address is public.

## Use

```sh
docker run --rm -p 8080:8080 ghcr.io/ostendorf-cloud/images/ip-ostendorf-cloud:<version>
curl http://localhost:8080/json
```

- The image is nginx and one config file, `nginx.conf`.
- The address comes from `$remote_addr`.
- Behind a proxy the address is only correct when nginx's realip module is configured to trust that proxy.
- The web-app chart mounts that configuration and trusts the pod subnets only.
- Without it the answer is the proxy's address.

## Configuration

The image has no environment variables.
It listens on port 8080 and runs as the unprivileged nginx user 101.
