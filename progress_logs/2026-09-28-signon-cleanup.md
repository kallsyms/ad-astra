# September 28, 2026 — shared SignOn cleanup

Baseline: investment manifest `3ec75b9949d0c55b025d314f7b7361bdb1a3a340a38640679cf40b6d7fb241e3`, copied to a3950x `/home/nickgregory/d1-generated-acceptance-20260926/check-signon-cleanup`. No game runtime, deployment, commit or push in this lane.

## Initial implementation and evidence

Shared `NormalizeOptions` owns current time, four-hour default refresh, expiry and root flag fallback. Explicit retail refresh/root flag overrides win over general options. HTTP overwrites stale configured timestamps per request, normalizes once at whole-second wire precision before issuing the credential, and serializes the same values. The existing HTTP expiry test now checks the issuer's exact expiry and credential against the response. Removed the redundant v2 SignOn facade and unused matrix probe that emitted guessed fields in multiple wire types. The remaining account-detail field 4 blob is explicitly diagnostic and unsupported by a recovered native codec.

Fixed SignOn-advertised BAP envelope keys now have one shared owner returning independent slices. Fresh login bearers remain distinct. The historical session-envelope decoder is named `DecodeCapturedSessionLogin`; its full-key/first-16 MAC compatibility remains offline/test-only. Live credential authentication is unchanged.

The six hardware runs in `captures/ps3/analysis/20260928-signon-cleanup/corpus.json` provide nine independent responses across May and September. Root 5/10/13/14, success 9, and content wrapper headers agree; all absolute expiry values equal root time plus 172800 seconds. Agreement alone does not establish environmental invariance: root 14 equals the household public IPv4 observed independently in transport captures, and its consumer is under focused review.

Read-only native work uses the existing owned a7950x project `/dev/shm/d1-guardian-ship-re-20260927/project`, `netbugz/ghidra-mcp:7.0.0`, temporary container `d1-signon-re-20260928` (6 GiB, four CPUs, `--rm`). ELF SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`; patch provenance `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`. No project mutations retained.

Native `0x0028d9ec` copies success field 9's three fixed32 values from hexadecimal offsets `+0x254/+0x258/+0x25c` to session `+0x41d8/+0x41dc/+0x41e0`. Their downstream meanings remain unresolved. Root field 10 is two ordered repeated uint32 values; typed serialization preserves order. A raw branch scan found the success consumer call at `0x0028dcf0`, enclosed by response handler `0x0028dbd4`. Initial generic xrefs were absent in this partially analyzed project; instruction scanning recovered the real call.

First remote focused run passed shared SignOn/BAP wire, HTTP and app. BAP setup failed on two test-only imports of the deleted facade; both imports were corrected. This is not a passed complete check. Subsequent checks and final hashes follow below.

## Observed address correction and native scope

Root review identified `1803707146 = 0x6b82630a = 107.130.99.10`, matching the transport capture's public endpoint. The initial stability-based classification was insufficient. Native root descriptor `0x012e6850` ends with field 14 uint32. Handler `0x0028dbd4`, instructions `0x0028dc80–0x0028dca4`, reads its presence/value at stack `+0x7f9/+0x7fc` (root `+0x789/+0x78c`), constructs a zeroed 20-byte address, sets family/length 4 at `+0x12`, and copies the uint32 without swapping. `0x00132cb4` validates through `0x00134214` (type 4 requires a nonzero first word; type 16 checks eight uint16 words) and stores the address at network singleton `+0x184`. This is an observed IPv4 address, not a configuration timestamp. HTTP now derives it from the direct socket peer; explicit shared codec input supports offline use. Absent/non-IPv4 input omits the optional field. No default address and no arbitrary forwarded-header trust. Unlike BAP success field 6, root 14 uses network byte order.

The existing root handler also copies root field 10's array (count `+0x634`, values `+0x638`) into session `+0x4578`. The array semantics remain unknown. Root 5 is copied and ORed with the result of the platform/activity interface at `0x0012efb8`; no supported decomposition into a newly invented ID format was established. Root 13's string is copied to session `+0x47cc`. Typed observed defaults remain for these fields and for the content envelope; the apparent 500 overlap is not treated as proof of a bit allocation.

Provenance check: hardware capture metadata uses the `ps3_capture_mitm.py` format and real SignOn hostname; its relay opens TLS directly to that upstream and pumps response bytes unchanged. May 29 and September 11 responses carry `Server: Microsoft-HTTPAPI/2.0` and contemporary Date headers. `progress_logs/2026-09-11-ps3-p2p-keylog.md` documents the September 11 MITM launch. These support retail-forwarded provenance, rather than a local synthetic SignOn response. The nine responses are from six independent runs, not nine independent runs, and all share one household endpoint; address invariance is explicitly rejected.

## Completed validation and handoff

The address test's first compile attempt missed its `net` test import; corrected before final checks. All results below use the final exact 1167-file source manifest:

- Manifest SHA256: `9d4dec9d8e3ac0030e9355765c8173ebdcf669017e6621096d18240c7a5683c1`.
- a3950x checkout: `/home/nickgregory/d1-generated-acceptance-20260926/check-signon-cleanup`.
- Manifest: `source-signon-final-manifest.json` in that checkout.
- Remote archive: `/home/nickgregory/d1-generated-acceptance-20260926/source-signon-final.tar.gz`, SHA256 `0f35ac4a5b9d112127c885c3d6011198874bfd0f4b2c33d40350643d86761cea`.
- Every manifest file hash verified; no extra Go source files; all present manifest Go files pass gofmt; local `git diff --check` passes.

Checks from the checkout:

```sh
go test ./internal/signon ./internal/bapwire ./v2/internal/http ./v2/internal/bap ./v2/internal/app ./v2/internal/observability
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./internal/signon/... ./internal/bapwire/... ./v2/internal/http/... ./v2/internal/bap/... ./v2/internal/app/... ./v2/internal/observability/...
go test -race ./internal/signon ./internal/bapwire ./v2/internal/http
go test -race ./v2/internal/bap -run 'TestAuthenticatedBAPRejectsBypassAndBindsAccount|TestLocalSignOn'
```

All pass. Staticcheck selected Go 1.26.8 as required by its pinned version. Full PostgreSQL/browser checks were not repeated for this protocol-only lane. No native client acceptance claimed here; that remains scheduled after housekeeping.

One-off audit: nine capture-derived clock/metadata cases plus eight retail/local option combinations produce byte-identical complete replies against the investment baseline when all changing fields are explicitly supplied. It also compares typed field 9/10 values against independent hardware extracts. The 17 normalized hash lines have SHA256 `f2d4dd1985462b66948cdfdf7fc74ebc82100757dda9a9c6fe0390c17fcc0f34`. Temporary Go audit files were removed from both checkouts. The script is retained only in remote `signon-audit/parity.py`; it is audit wiring, not a production reader or permanent golden test.

Check log hashes (under the remote workspace above):

| Log | SHA256 |
| --- | --- |
| `signon-focused-final.log` | `9229d7b7ffc5d52c72996bdea487e2f7104c4b912cf22c89bd5187deb6c03cdb` |
| `signon-staticcheck-final.log` | `c874d151f98fc794aad587ac2f7ee751e4f7120de5cf894660a848966d27f9b5` |
| `signon-race-final.log` | `3e9fb2987755ca34b5eb283d040fb3b3e4080bc0e8c047bcc6827e9514733f8d` |

Native scripts/output are archived remotely in `signon-audit/native.tar.gz`, SHA256 `cdb05eef95bb3da0f0e5a16c052f4387804c83829ecb08f32b3a9f343108c7cc` (9386 bytes). The temporary `--rm` RE container is absent; all owned checks/jobs completed. No live server/emulator/assist was started, no private console access was needed, and unrelated containers/project state were untouched.

Current source-of-truth: `notes/signon.md`, linked from `notes/network-observations.md` and `notes/embedded-payload-layouts.md`. The remaining unknown metadata meanings and diagnostic account-detail blob limitation are explicit. Current lane files: shared SignOn `signon.go`, `options.go`, `metadata.go`, `content_config.go` and focused tests; BAP wire `token_keys.go`/test and capture decoder naming; direct shared imports in app/HTTP/BAP/observability tests; deleted v2 SignOn facade/tests. Earlier lane diffs are preserved.
