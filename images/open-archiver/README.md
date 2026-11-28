# open-archiver

[Open Archiver](https://github.com/LogicLabs-OU/OpenArchiver), the email archive, built from source.
Upstream version: **v0.6.0** (commit `704a586ff9c1b99dc00d96c11b4219297a96d664`).

## What it does

Builds Open Archiver from the tagged upstream source.
It runs as a non root user and reaches npm only at build time.

Upstream's image `logiclabshq/open-archiver` runs as root.
Its entrypoint runs `pnpm install --prod` against npm on every container start, because the image ships no `node_modules`.
A start then depends on npm being reachable and installs whatever it serves at that moment.
This build:

- clones the tag, and fails when it is not the commit in `OPEN_ARCHIVER_COMMIT`
- installs every dependency with `pnpm install --frozen-lockfile` and runs upstream's `pnpm build:oss` at build time
- installs the production dependencies once, on the target platform, into the image
- runs as `node` (uid 1000, gid 1000) and removes npm, npx, corepack and yarn from the image
- starts the processes with `node` directly (`docker-entrypoint.sh`), without pnpm, dotenv-cli or concurrently

Two deviations from upstream's sources, both in the Dockerfile's `source` stage.
The build fails when they no longer apply.

- **pnpm 10.34.6** instead of upstream's pin 10.13.1, which has published advisories (fixed in 10.34.5).
  - `packageManager` and `engines.pnpm` in the root `package.json` are set to it.
  - pnpm refuses to run with another `engines.pnpm`.
  - `PNPM_VERSION=10.13.1` gives upstream's pin back.
- **xlsx integrity**: the backend takes SheetJS' xlsx 0.20.3 from `cdn.sheetjs.com`.
  - Upstream's lockfile has no integrity for it, which pnpm refuses since 10.34.1.
  - The Dockerfile adds the sha512 from `XLSX_INTEGRITY`, so the tarball is verified on download.

## Install

```sh
docker pull ghcr.io/ostendorf-cloud/images/open-archiver:<version>
```

- The image is built for `linux/amd64` and `linux/arm64`.
- The base image `node:22-alpine3.24` is pinned by digest.
- The image version comes from release-me and is independent of the upstream version.
- The upstream version is in the image labels `org.opencontainers.image.version` and `org.opencontainers.image.revision`.

## Use

`docker-entrypoint.sh` runs the migration and exits when it fails.
The migration is `pnpm db:migrate`, which is `node dist/database/migrate.js` in `packages/backend`.
Then it starts what `pnpm docker-start:oss` starts:

| Name | Command | Directory |
| --- | --- | --- |
| backend | `node apps/open-archiver/dist/index.js`, API on `PORT_BACKEND` (4000) | `/app` |
| frontend | `node build/index.js`, SvelteKit on `PORT` (3000) | `/app/packages/frontend` |
| ingestion | `node packages/backend/dist/workers/ingestion.worker.js` | `/app` |
| indexing | `node --max-old-space-size=${INDEXING_WORKER_MAX_OLD_SPACE_MB:-2048} packages/backend/dist/workers/indexing.worker.js` | `/app` |
| scheduler | `node packages/backend/dist/jobs/schedulers/sync-scheduler.js` | `/app` |

- When one of them exits, the script sends SIGTERM to the others, waits for them and exits.
  - The exit status is that process' status, or 1, so Kubernetes restarts the container.
  - Upstream's concurrently restarted a crashed worker in place instead.
- SIGTERM and SIGINT to the container are passed on to all five as SIGTERM.
  The workers and the frontend shut down cleanly on it.
- The output is not prefixed with the process name.
- With arguments, the container runs them instead (`exec "$@"`, no migration).
- Only port 3000 is exposed. The frontend proxies `/api/*` to the backend on `localhost:4000`.
- The backend still listens on every address, so a network policy should admit only 3000.
- Run one replica only. The migration takes no lock, and every replica would run its own workers and scheduler.

### Kubernetes

- Runs as uid 1000, gid 1000. `runAsNonRoot` works, the user is numeric.
- Read only root filesystem with writable emptyDirs at:
  - `/tmp`: `HOME` points there (image default), and PST and EML imports and temporary email files are written there.
    Size it for the largest import.
  - `/var/data/open-archiver` (`STORAGE_LOCAL_ROOT_PATH`): the archive itself with `STORAGE_TYPE=local`, small with `s3`.
- Nothing else is written. `/app` is owned by root.
- Health: `GET /api/v1/settings/system` on port 3000. It is public and goes through frontend, backend and database.
- Outbound: PostgreSQL, Valkey, Meilisearch, Tika, the S3 endpoint, the mailboxes and `api.github.com`.
  The frontend looks there for new releases once an hour, a failure is only logged.

## Configuration

Set by the deployment. Upstream has no `*_FILE` variables, so secrets come as plain environment variables from a Secret.

| Variable | Value |
| --- | --- |
| `NODE_ENV` | `production` (image default) |
| `PORT_BACKEND` | `4000` (image default), required by the backend |
| `APP_URL` | public URL, `https://<host>`, used for CORS and the OAuth redirect URI |
| `ORIGIN` | the same as `APP_URL`, SvelteKit's CSRF check needs it |
| `BODY_SIZE_LIMIT` | largest upload through the frontend, for example `100M` or `Infinity` (default 512K) |
| `DATABASE_URL` | `postgresql://user:password@host:5432/db`, required |
| `JWT_SECRET` | long random string, required by backend and frontend |
| `JWT_EXPIRES_IN` | for example `7d`, required |
| `ENCRYPTION_KEY` | 32 bytes hex (`openssl rand -hex 32`), required, encrypts ingestion credentials |
| `STORAGE_TYPE` | `s3` or `local` |
| `STORAGE_S3_ENDPOINT`, `STORAGE_S3_BUCKET`, `STORAGE_S3_ACCESS_KEY_ID`, `STORAGE_S3_SECRET_ACCESS_KEY`, `STORAGE_S3_REGION`, `STORAGE_S3_FORCE_PATH_STYLE` | for `s3`, the first four are required |
| `STORAGE_ENCRYPTION_KEY` | 32 bytes hex, without it the archive is stored unencrypted |
| `STORAGE_LOCAL_ROOT_PATH` | `/var/data/open-archiver` (image default), required even with `s3` |
| `MEILI_HOST`, `MEILI_MASTER_KEY` | Meilisearch |
| `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD` | Valkey or Redis, leave `REDIS_USER` unset unless the server has ACL users, `REDIS_TLS_ENABLED=true` for TLS |
| `TIKA_URL` | Apache Tika, unset uses the built in extractors |
| `SYNC_FREQUENCY` | cron for continuous sync, default `* * * * *` |
| `ALL_INCLUSIVE_ARCHIVE` | `true` archives Junk and Trash too, default `false` |
| `ENABLE_DELETION` | `true` allows deleting emails and sources, default `false` |

Optional tuning, upstream's `.env.example` explains them:
`INDEXING_WORKER_MAX_OLD_SPACE_MB` (read by the entrypoint, default 2048),
`INGESTION_WORKER_CONCURRENCY`, `INGESTION_EMAIL_CONCURRENCY`,
`INDEXING_WORKER_CONCURRENCY`, `MEILI_INDEXING_BATCH`, `MEILI_INDEXING_CHUNK`,
`ARCHIVE_DRAFTS`, `LOG_LEVEL`, `RATE_LIMIT_WINDOW_MS`, `RATE_LIMIT_MAX_REQUESTS`.

## Development

A new upstream version:

1. In the Dockerfile, set `OPEN_ARCHIVER_VERSION` to the tag and `OPEN_ARCHIVER_COMMIT` to its commit:
   `git ls-remote --tags https://github.com/LogicLabs-OU/OpenArchiver.git <tag>`.
   For an annotated tag, take the `^{}` line.
2. Compare upstream's `apps/open-archiver/Dockerfile`, `docker/docker-entrypoint.sh` and the scripts
   `db:migrate`, `docker-start:oss`, `start:oss` and `start:workers` in the root `package.json`
   with the Dockerfile and `docker-entrypoint.sh` here: copied paths, process commands and their working directories.
3. If the xlsx dependency changed, set `XLSX_TARBALL` and compute `XLSX_INTEGRITY` with the command in the Dockerfile.
   If upstream raised its pnpm pin past `PNPM_VERSION`, raise that too.
4. Commit with a Conventional Commit scoped to `open-archiver`. release-me derives the image version from it.

Renovate does not see the upstream version, the commit or the xlsx pins, because they are `ARG` values.
They stay a manual bump until a Renovate custom manager covers them.

## License

Apache-2.0, see [LICENSE](../../LICENSE).
