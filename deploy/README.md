# Ad Astra services and CI

The Go module is `github.com/kallsyms/ad-astra`. The active game service is
`v2/cmd/d1-v2-server`; it includes the Destiny API, game protocols, STUN and
operator metrics. `v2/cmd/ad-astra-auth` is the independent account/OAuth
service.

## Checks

`.github/workflows/ci.yml` runs on pull requests and pushes to `main`:

- `gofmt` checks every tracked Go file.
- Staticcheck v0.8.1 checks all packages with its default checks enabled.
- `go test ./...` runs with SQLite and again with PostgreSQL 17. The existing
  database/auth test helpers isolate PostgreSQL tests in temporary schemas.

Reproduce the checks from the repository root, using the Go version in `go.mod`:

```sh
git ls-files -z '*.go' | xargs -0 gofmt -l
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...
go test ./...
D1_TEST_POSTGRES='postgres://user:password@localhost:5432/ad_astra_test?sslmode=disable' go test ./...
```

The first command must print nothing. Format with `gofmt -w` before committing.
Use a disposable database for the PostgreSQL tests. The few `SA1019` exceptions
are line-scoped and explain the unsupported legacy curves: RPCN secp224k1 and
Demonware P-224 ECDH. No check is globally disabled.

## Images

After the checks pass on each push to `main`, CI builds and smoke-tests Linux
AMD64 and ARM64 images, then publishes one multi-platform tag per service:

- `ghcr.io/kallsyms/ad-astra/d1-server:sha-<full-commit-sha>`
- `ghcr.io/kallsyms/ad-astra/auth:sha-<full-commit-sha>`

After both image jobs succeed, CI automatically redeploys enabled services (currently accounts and
sandbox) on the configured VM through the restricted SSH deployment workflow.
The exact successful commit tag is pulled; failed checks and PRs never deploy.
Superseded main builds are skipped before SSH. See [VM operations](vm/README.md).

Commit tags let deployments select exactly what was tested. There is no mutable
`latest` tag and no run cancellation that could skip a main build. Publishing
uses the repository's `GITHUB_TOKEN` with `packages: write`; no personal access
token or additional registry secret is needed. Actions must be enabled and
repository policy must permit that permission. Set package visibility in GHCR
if anonymous image pulls are desired. Creating these workflows does not push
the local Git commits or publish images until they reach GitHub.

Both architectures must pass the same non-root, read-only SQLite/HTTP/metrics
smoke test before a tag is published. CI also reads the published manifest back
from GHCR and checks that both architectures are present. Docker selects the architecture matching
the deployment host when pulling that tag. The Go build stages run on
`BUILDPLATFORM` and use `TARGETOS`/`TARGETARCH` to cross-compile static binaries;
QEMU is used only to run the ARM64 smoke test on the AMD64 CI runner. See
[Docker's cross-compilation documentation](https://docs.docker.com/build/building/multi-platform/#cross-compilation).

`setup-go` caches Go dependencies/build output for checks. Image builds cache
module downloads in a Docker layer and export intermediate layers with
`type=gha,mode=max`, separately scoped per service. The Go compiler cache mount
is also saved/restored with `actions/cache` and `buildkit-cache-dance`: ordinary
[GHA layer caching does not preserve cache mounts](https://docs.docker.com/build/ci/github-actions/cache/#cache-mounts).
Go's compiler cache distinguishes target architectures. Smoke testing loads
each architecture under its own local tag; the subsequent multi-platform
publish step reuses both builds and exports their layers to the same service
cache. Keeping publication in one job per service avoids competing cache
exports or publishing a tag with only one tested architecture.
All workflow actions are pinned to commit SHAs.

Build and test the same images with any local Docker/Buildx daemon:

```sh
python3 tools/export_git_history.py .build-history
docker buildx build --load --target d1-server -t ad-astra:d1-server .
docker buildx build --load --target auth -t ad-astra:auth .
python3 tools/check_container_image.py d1-server ad-astra:d1-server
python3 tools/check_container_image.py auth ad-astra:auth
```

To cross-build and test ARM64 on an AMD64 Docker host, first configure QEMU
binfmt support (Docker Desktop includes it), then use:

```sh
docker buildx build --load --platform linux/arm64 --target d1-server -t ad-astra:d1-server-arm64 .
docker buildx build --load --platform linux/arm64 --target auth -t ad-astra:auth-arm64 .
python3 tools/check_container_image.py d1-server ad-astra:d1-server-arm64 --platform linux/arm64
python3 tools/check_container_image.py auth ad-astra:auth-arm64 --platform linux/arm64
```

`--platform` checks the image's declared architecture before running it. Use
`linux/amd64` and corresponding tags to test that target explicitly. Publishing
both architectures requires a Buildx builder with multi-platform support and
`--platform linux/amd64,linux/arm64 --push`; older Docker image stores cannot
`--load` a multi-platform manifest, so the smoke tests load one image at a time.

The smoke script creates temporary configuration and containers, tests real
SQLite/HTTP/metrics startup with UID 65532 and a read-only root filesystem,
checks that anonymous item mutation fails, then removes the containers/state.
It uses a test **public** key, not an RPCN account or private key. It does not
launch RPCS3 or claim to test gameplay.

## Runtime configuration

Both images are static Go binaries with CA certificates, run as UID/GID 65532,
and contain no shell. `/data` is writable state; mount a volume there for
SQLite. Decrypted BAP tracing is disabled by default; enable `-trace-dir`
explicitly for a bounded diagnostic run. PostgreSQL can instead be selected with `D1_DATABASE_URL`
(game) or `AD_ASTRA_DATABASE_URL` (auth). Mounted configuration and certificates
must be readable by UID 65532. Scratch images support overriding arguments;
`docker run --rm ad-astra:d1-server -h` and `ad-astra:auth -h` list all flags.
The game entrypoint already includes `serve`.

The game image also includes `/app/history.git`, a sanitized bare Git repository
containing all commits reachable from the build's HEAD. It keeps original hashes,
messages and parents, with no file trees/blobs, remotes, hooks or credentials.
CI fetches full history and runs `tools/export_git_history.py .build-history`
before building. For local builds, run that command first from a full checkout;
remove only the generated `.build-history` directory before regenerating it for
a new commit. Auth images do not include this history. The game reads it through
Go's Git library without a Git executable or network fetches; image smoke tests
require successful history loading. Normal Git checkouts also work with
`-changelog-git-dir /path/to/repo`; `-changelog-git-dir ''` disables notices for
isolated diagnostics.

The game generates protocol responses from current state and embedded authored
catalogs; no capture files or runtime fixture bundle are required. Its default
content manifest serializes embedded metadata and verifies the retained signed
content set. Optional `-content-manifest-file` overrides are parsed and validated;
mount retail game packages separately when using `-package-dir`. Images do not
include retail package binaries. `.dockerignore` excludes captures, emulator
state, private keys, databases and raw Git history; only the explicit commit-only
changelog export is included.

A game container needs its trusted RPCN public key and TLS files. An example
argument list (replace addresses/content options with the deployment's values):

```sh
docker run --rm --name ad-astra-game \
  -v ad-astra-game-data:/data \
  -v /path/to/config:/config:ro \
  -p 8080:8080 -p 8443:8443 -p 10000:10000 -p 30001:30001 \
  -p 3478:3478/udp -p 3074:3074/udp \
  --env-file /path/to/game.env \
  ad-astra:d1-server \
  -http 0.0.0.0:8080 -https 0.0.0.0:8443 \
  -bap-main 0.0.0.0:10000 -bap-activity 0.0.0.0:30001 \
  -stun 0.0.0.0:3478,0.0.0.0:3074 \
  -cert /config/signon.crt -key /config/signon.key \
  -rpcn-public-key /config/rpcn-public.pem -seed none
```

Passing any arguments replaces the image's default argument list, so include
the container listen addresses explicitly. Defaults leave metrics on loopback;
set `-metrics 0.0.0.0:9091` (game) or `:9092` (auth) and expose that port only on
the operator network when using an external Prometheus server. The image never
enables sandbox or insecure game authentication automatically.

Auth needs `AD_ASTRA_ENCRYPTION_KEY` (base64 of 32 random bytes), its consumers
JSON, and Bungie/RPCN configuration. For example:

```sh
docker run --rm --name ad-astra-auth \
  -v ad-astra-auth-data:/data -v /path/to/config:/config:ro \
  --env-file /path/to/auth.env -p 127.0.0.1:8090:8090 \
  ad-astra:auth -listen 0.0.0.0:8090 \
  -origin https://ad-astra.ghost.enterprises \
  -consumers /config/consumers.json -rpcn-public-key /config/rpcn-public.pem
```

Put auth behind HTTPS. See [account/API configuration](../notes/ad-astra-api-and-accounts.md)
and [RPCN, STUN and database configuration](../notes/server-auth-and-storage.md)
for consumer registration, trusted proxies, DNS redirection and reachable
advertised endpoints. A Docker port mapping alone does not configure client
DNS or STUN alternate-source routing.

## Current VM

See [single-VM deployment](vm/README.md) for the Compose stack, private runtime
content configuration, restricted Actions deployment, backup timer, monitoring, and current
network prerequisites for `ad-astra.ghost.enterprises`.
