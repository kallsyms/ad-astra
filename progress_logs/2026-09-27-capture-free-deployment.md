# Capture-free deployment and validation — September 27, 2026

Completed the requested packaging cleanup without starting gameplay, replacing
serving binaries, deploying, committing or pushing. Existing dirty work is
preserved. Root's orchestration log is untouched.

## Changes and supporting inputs

- Removed both `runtime/captures` mounts and captured-manifest arguments from
  `deploy/vm/compose.yml`. Expanded Sandbox arguments into a reviewable list.
- Removed `tools/build_runtime_fixtures.py` and its obsolete test. Updated
  `deploy/README.md`, `deploy/vm/README.md`, `tools/README.md` and current capture
  replacement notes. Captures and independent offline tooling remain intact.
- Fixed `mission_trial_preflight.open_readonly` with `uri=True`. Its existing
  behavioral test covers an escaped filename, rejected writes, no auth-column
  reads and absent-file noncreation. No duplicate tests added.
- Updated the route test's stale `analyze` mock to `read_activity_sessions`,
  preserving primary-connection survival and stale-traffic rejection assertions.
- Image smoke now requests `/content/manifest` on the SignOn Host and checks
  successful generated-manifest delivery. Optional `--qemu-static` executes the
  image's original Entrypoint with the same explicit smoke options through a
  read-only-mounted standard static userspace emulator. No image mutation.

No production Go or embedded data changed in this lane. All 713 production
inputs under `internal/`, `v2/`, plus Go modules are byte-identical to the prior
command-delta source manifest `b247c995febd6d6c6e21152e36537937ff2bc95a1199e9c13dc44b3ea4e474b2`.
This includes schema/catalog/manifest/UI assets, not just Go files.

Runtime dependencies are explicit configuration (RPCN trust public key, TLS
certificate/key, auth consumers and encryption/OAuth configuration), current
SQLite or PostgreSQL state, system CA roots and optional trace output. The game
image also has commit-only changelog history. Typed catalogs, schema, scripts
and signed manifest metadata are embedded in the binaries. Explicit validated
manifest overrides and package-directory content serving remain supported;
retail package binaries are not part of either image. Operator-supplied bindings
and diagnostic gate/config paths remain opt-in inputs, not captured responses.
No fixture directory, replay trace, game ELF or decryption material is required
by the smoke-tested services. Image success does not imply all gameplay works.

## Exact source and reproducibility

Owned remote base: `a3950x:/home/nickgregory/d1-generated-acceptance-20260926`.
Final checkout: `check-deployment-final`.
Archive: `source-deployment-checked.tar.gz`, SHA256
`10cfc8e2d009787d674da1ff0d1d7091c5287953f7967b74086a9217f6d5a5f5`.
Manifest: `source-deployment-checked-manifest.json`, SHA256
`13b733a4b6ba36cc80752f6d7a2f2007f23d7a5c24fbcc65a736e3201c4377fc`.
All 1,859 files were hash-verified remotely. The snapshot includes current
tracked/untracked surviving source, tools, Dockerfile, .dockerignore, deploy,
.github and the 702-file commit-only history export. Deletions are reflected.
The source archive is streamed directly over SSH; no local bulk archive.
Notes, stage logs and compact evidence are outside this build-source manifest.

`tools/export_git_history.py` exported 700 commit objects at
`69fe05b9b800e02674244abc00c8de62729898c1`; no trees/blobs, remotes or secrets.
This HEAD identifies changelog ancestry only, not the dirty implementation.
Independent test captures/progress evidence remain linked to the previously
verified test checkout, outside the Docker context. Full Python native schema
checks use the existing remote ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`
through an ignored `.d1/ps3-capture/EBOOT.1.24.elf` link; it never enters an image.

## Checks

- Prior full SQLite Go tests and staticcheck v0.8.1 are reused only after exact
  equality of all 713 production inputs and 637 Go/module entries. Their logs
  and hashes are in `2026-09-27-offline-command-deltas.md`.
- PostgreSQL17 full `go test ./...` passed with `D1_TEST_POSTGRES` pointing to an
  isolated loopback ephemeral port, disposable `ad_astra_test` DB and CI-only
  credentials. Container `d1-deployment-pg-20260927` and its anonymous volume
  were removed after completion. Log `deployment-postgres-tests.log`.
- All present Go files pass gofmt; final `git diff --check` passes.
- `deployment-python/bin/python -m unittest discover -v -s tools/tests`: all276
  pass, zero skipped. Log `deployment-tools-tests-with-prereqs.log`.
- `node --test tools/tests/inventory_model.test.mjs`: 11 pass.
- Playwright1.63.0, `install --only-shell chromium`, then
  `tools/tests/inventory_browser.py --offline-icons --output-dir ...` passes.
  Final artifact directory `deployment-inventory-ui-ready`; browser and fixture
  logs, result and screenshots stay remote. It uses only disposable real APIs.
- Both server/auth images build and pass smoke on AMD64 and ARM64. Final logs:
  `deployment-server-amd64-smoke-final.log`,
  `deployment-auth-amd64-smoke-final.log`,
  `deployment-server-arm64-standard-smoke.log`,
  `deployment-auth-arm64-smoke.log`.
- Compose config validates with live profile, `IMAGE_TAG=validation`,
  `PUBLIC_IP=192.0.2.1` and empty disposable auth/live/sandbox env placeholders.
  Compose still requires files with `--no-env-resolution`; placeholders were
  immediately removed. No production secret files were read. Resolved output
  `deployment-compose-resolved.yml` retains all non-capture mounts/arguments.

Image commands from the final checkout:

```sh
docker buildx build --builder default --platform linux/amd64 --target d1-server --load -t d1-generated-validation-20260927:server-amd64 .
python3 tools/check_container_image.py d1-server d1-generated-validation-20260927:server-amd64 --platform linux/amd64
docker buildx build --builder default --platform linux/arm64 --target auth --load -t d1-generated-validation-20260927:auth-arm64 .
python3 tools/check_container_image.py auth d1-generated-validation-20260927:auth-arm64 --platform linux/arm64 --qemu-static ../deployment-standard-qemu/usr/bin/qemu-aarch64-static
```

The symmetric server-arm64/auth-amd64 commands also passed. ARM uses an extracted
Ubuntu `qemu-user-static` package without installing it on the host; executable
SHA256 `e4f8d99e9ff69c3cefffab71cee358ce2af1ecba1282d04c3eeb44ef76f5a71e`.
Original image Entrypoint/Cmd are recorded in the durable summary. Smoke options
replace image Cmd exactly as normal CI does; no claim of native ARM hardware or
unchanged CI binfmt execution. Standard QEMU preserves the service argv; an
initial tonistiigi interpreter attempt dropped argv0 and failed before service
startup, so it is not counted as a pass.

## Actual image and build-context audit

`audit-deployment-images.py` and full `deployment-image-audit.json` remain in the
owned remote base. It exported each original image filesystem without mounting
captures or the validation emulator. Server images contain binary, CA roots,
700 commit objects plus HEAD/config; auth has binary and CA roots. Empty Docker
container scaffolding (.dockerenv, dev/console, hostname/hosts/resolv.conf) is
explicitly classified. Every history object decompresses as a commit, with
matching SHA1 object name. No game binaries, captures, DBs, keys, source tree,
Git trees/blobs or QEMU binary occur in service images.

An actual BuildKit `FROM scratch; COPY . /context/` export under the repository's
.dockerignore audited all1,110 transferred files. Only allowlisted build inputs
and commit-only history occur; no captures, .d1, raw.git, tests/testdata, secrets
or deployment/operator state. This inspects the real context rather than only
reading ignore patterns. Four original image IDs and per-image/context manifest
hashes are in `captures/rpcs3/analysis/20260927-deployment-validation/image-summary.json`.
Full audit SHA256: `f85696aa2993523ab85316a396d9b9a378d9fb1dcaed9d76d6cf7d95dd2c8273`.
Other validation hashes are beside that summary.

## Environment failures and recovery

Python lacked ensurepip. Installed virtualenv into a task-only target and used
an isolated venv with Playwright1.63.0, Pillow, PyYAML and NumPy. Initial missing
ELF/NumPy skips were eliminated before the final276-test run. Node-based browser
downloads timed out; curl fetched the same official Chromium1243 archive,
verified its advertised MD5, extracted preserved permissions, then Playwright's
installer completed against that cache. FFmpeg1011 likewise came from the
official download. Chromium SHA256
`a9da028861a0cf789ff25c2fed45f5f1aaf969ed9247835b6a7821a4f7af9d1d`;
FFmpeg SHA256 `ebc74fc5b94830176a3c2914ae96bd8bc7f6a91f4f33890230f84a172ee61ccc`.
No system package installation or unrelated process cleanup.

A task-caused host incident occurred while setting up ARM emulation: a unique
binfmt registration was written with raw NUL-containing magic instead of escaped
bytes. The kernel truncated its matching prefix and intercepted native ELF
execs, producing ELOOP. Existing processes kept running, but new SSH shells
failed. Validation was paused and root immediately informed. Docker API access
survived through a task-owned SSH Unix-socket forward. Direct Docker archive
write to the control file failed because extraction tries to unlink it first.

With root's explicit scoped recovery authorization, retained exact zsh bytes,
SHA256, owner/mode/mtime, changed only its ELF identification version byte6
from1 to0 (independently checked as kernel-loadable with a harmless exit42
probe), and invoked a task-owned fixed-purpose syscall ELF to write `-1` solely
to `d1-validation-arm64-20260927`. Immediately restored zsh from the original
archive and verified byte-for-byte/metadata equality through the same API.
The temporary setuid helper and recovery containers were removed. Restored zsh
SHA256 `f88db3dd0a2909ed62cdb645dbb7b56a6bee5abbe310751dc0f549a811222f46`,
uid/gid0:0, mode0755, mtime1712593460. Native SSH and binaries work normally;
root independently verified restoration. Original qemu-aarch64 registration
remains unchanged (PO, original interpreter/magic/mask). No host/SSH/Docker
restart and no unrelated-container modification. No further host registration
was attempted; final ARM checks use only an explicit userspace interpreter.
Recovery scripts/archive/metadata stay ignored in the owned task workspace.

Local ENOSPC interrupted one edit attempt before modification. Reclaimed only
six redundant task source archives after verifying exact remote hashes,
30,085,340 bytes; manifests/final archives remain. Cleanup receipt
`deployment-archive-cleanup.json` is in the ignored local run directory.

## End state and limits

Task PostgreSQL, smoke, export and recovery containers are removed; browser
fixtures exited. Original owned game server/client containers remain stopped,
with old serving binaries/config/DBs untouched. Unrelated containers stay up.
Images, isolated checkouts, standard-QEMU executable and bulk validation logs
remain remote for reproducibility. No publishing, deployment or gameplay pass
is implied. Remaining protocol/scene parity and live progression gaps remain
in the prior offline reports and capture-replacement ledger; this lane resolves
packaging and validation plumbing only.

### Next targeted trial handoff

The local a3950x image `d1-generated-validation-20260927:server-amd64` is ready
for the next isolated trial; image ID
`sha256:dd074fd566a49889b93c99a7c170d7a39de4ea139c72017943ce77fe83efcc47`,
server binary SHA256
`efe4dfa66130be11b4fc49042809b59824cf0ebf045f2ba5f4bd64e932d3d123`.
It contains the latest admitted/current-state/sparse-publication implementation,
not the old stopped serving binary. Use the existing owned trial's explicit
network/trust/auth/DB configuration with a new disposable DB copy and no capture
or captured-manifest mount. Do not infer the image's listen defaults are suitable
for the isolated client network. No trial configuration was changed here.

Current tools are in remote `check-deployment-final/tools` (preflight URI fix,
current guarded reader and route test correction included). Existing emulator
container `/run/tools` copies were deliberately not replaced during packaging;
the next supervisor must explicitly update/use this checked source rather than
assuming old copied helpers include it. The prior bootstrap/Guardian handoffs
remain the source for stopped overlay/profile and DB backup paths. The temporary
Docker recovery SSH forwarding process has been stopped; no assists/controllers
or task services remain active.
