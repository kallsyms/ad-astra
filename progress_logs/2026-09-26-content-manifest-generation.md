# September 26: structured content manifest generation (E4)

Replaced the final default content-response capture read with an embedded,
normalized typed catalog. Normal serving no longer finds the original manifest
under captures or scans the local RPCS3 package directory. No deployment mounts
were removed yet; that remains sequenced after remote gameplay validation.

## Recovered structure and signature

The original 52,344-byte response consists of a 264-byte signed envelope and a
52,080-byte protobuf body. Top-level fields are 35 entitlement messages (field 2),
855 package messages (field 3), and the 36-byte manifest GUID (field 5). There are
no captured namespace declarations (field 1) or content files (field 4).
Every actual entitlement has ID, scalar 0, nested PSN license content ID,
scalar 2 and bool false; the virtual-currency entitlement additionally has a
store product ID. Each package has namespace, filename, package ID and 64-bit
header identity. Package order and exact IDs are retained.

Headless Ghidra inspection used the existing CA-only 1.24 image, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The read-only project was not saved or patched. `NearbyDecompile.java` was used
where ABI save thunks otherwise truncated decompilation. Native evidence:

- `00c65c80` checks the signature-enabled flag, requires at least 0x108 bytes,
  and passes the remaining body plus wrapper to `00c05174`. It then parses the
  body with descriptor `013c9df0` into the bounded CdnContentManifest object.
- `00c05174` explicitly reads LE32 version 1 and LE32 zero from the wrapper,
  hashes the body with SHA256, imports an RSA public key, and verifies the
  following 0x100 bytes with PSS padding (LibTomCrypt mode 3), SHA256 and salt
  length 0x10. Header+04 has no established policy meaning beyond required zero.
- Public-key enumeration is `000fd35c`/`000fd368`. A bounded scan of the known
  ELF found DER RSA-2048 public material at `012b8160`. Independent cryptography
  verification of the original response succeeded with that public key and the
  exact PSS parameters. Only the public key is retained as PEM.
- Descriptor `013c9df0` gives namespace capacity 64/stride 0x110, entitlement
  capacity 64/stride 0xe4, package capacity 0x52d/stride 0x118, content-file
  capacity 0x320/stride 0x108, and GUID capacity 0x25 including termination.
  Child descriptors are `013c9cf9`, `013c9c74`, `013c9d58`, `013c9db7`.
- License descriptor `013c9c28` has platform branches; its PSN branch points to
  `013c9b90`, a nested content-ID string with capacity 0x31. Only this actual
  PS3 branch is supported, rather than inventing other platform semantics.
- `00c66458` finds entitlement by ID. `00366b88` tests entitlement native B0
  when deciding whether a locally unavailable content owner blocks registration.
  `00c65200` retains entitlement records through the local content manager.
  Queries of these consumers and `000da374` established storage/availability
  roles but not the full policy of native +04/+AC/+B0. They retain offset names.
  Descriptor queries establish namespace field 3/4 and content-file field 2
  boundaries; their specific policy is unresolved and field-number names remain.

The stored signature is explicit cryptographic metadata associated with typed
content. It is not an opaque response, wrapped body or generic wire-field dump.
The server verifies RSA-PSS against its own canonical serialization before
emitting a signed response. No private signing key exists here, and modified
content cannot silently retain an old signature.

## Implementation and compatibility

`internal/manifest/document.go` defines typed Document/Signature/Content,
Namespace, Entitlement, LicenseRequirement/PSNLicense, Package and ContentFile.
`internal/manifest/content/ps3-51273.json` is the embedded supporting catalog.
Default serving preserves the established registered content set from the
source-recovery stage. The app's cwd capture probe and implicit local package
directory fallback are removed.

Custom `-content-manifest-file` accepts catalog JSON or known signed/unsigned
protobuf. Both forms are decoded, validated and reserialized. Unknown wire
extensions are rejected instead of replayed. Invalid references, duplicate IDs,
unsafe filenames, malformed/truncated input and native-capacity violations fail.
Invalid HTTP configuration now returns 500. JSON fields are typed; package
header IDs retain full uint64 precision.

Explicit `-package-dir` remains an unsigned synthesis option. It now emits a
real package namespace instead of mistakenly reusing package ID as namespace,
retains all selected-locale patch revisions, and fails on unreadable headers
instead of silently skipping content. `-package-namespace` permits the existing
base/update distinction. No existing client signature policy was changed:
unsigned output requires the previously documented signature-bypass client;
the ordinary default stays signed. SignOn base URL/path overrides are unchanged.
Custom GUIDs must agree with the client's expected manifest token.

## Validation and handoff

A temporary full-reference test compared both normalized-default serialization
and parsed-reference serialization to every original byte; both were identical.
It was removed after the check. Permanent tests cover cryptographic tampering,
changed ordering/entitlements/header/signature, truncation, exact active
Cosmodrome patch-chain membership, empty-cwd default serving, custom namespaces
and license absence, invalid metadata, patch-chain/locale synthesis and malformed
custom files. HTTP behavior checks cover authenticated default routing and errors.
Existing SignOn base-URL tests are included in focused verification.

Deployment follow-up: remove both compose `-content-manifest-file` arguments
pointing to `/app/captures/ps3/content/cdn-manifest-51273.pb`. The binary then
uses its embedded default. Remove capture mounts and the legacy runtime-fixture
bundle in their scheduled task after all serving readers and remote validation
are complete. Custom catalogs can be mounted independently as support files.
`tools/build_runtime_fixtures.py` still includes the old captured manifest;
that bundler and historical compose configuration are deliberately untouched here.

No emulator/gameplay pass, commit, push or Docker cleanup is claimed by E4.

Final focused verification passed: `go test` and pinned staticcheck v0.8.1 for
`internal/manifest`, `internal/httpcommon`, `internal/signon`, `v2/internal/http`,
`v2/internal/app`, and `v2/cmd/d1-v2-server`. Formatting and `git diff --check`
passed. Existing unrelated dirty work remains intact.
