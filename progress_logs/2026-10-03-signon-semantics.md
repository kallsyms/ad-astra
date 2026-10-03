# October 3, 2026 — SignOn consumer semantics

Baseline: `b4d663e`. The requested production cleanup is already committed in
that revision. This follow-up uses native consumers to distinguish recoverable
field meaning from stable captured values. It does not restore the removed
account-detail diagnostic mode.

## Findings and changes

Success field 9 was modeled as three unknown uint32 values. Native
`0x0028d9ec` loads/stores them with `lfs/stfs`, and `0x00340f08` retrieves the
three floats. `0x0048fe18` copies them to network-profile `+0x38`;
`0x00344730` publishes them in session telemetry. The captured vector is
consistent with geographic positioning, but no native axis/unit names were
recovered. The type is now `NetworkProfileVector`, with float32 X/Y/Z
components. No transformed capture-specific location is included in this log.

The old default contained captured player data. `0x0028ce0c` initializes a
fresh session's components to zero, and the optional-field check at
`0x0028db24` skips overwrite when field 9 is absent. Normal replies now omit
it; explicit codec callers may supply `Options.NetworkProfileVector`. Absence
preserves existing native state on refresh, rather than forcibly clearing a
previous value. This is static evidence for the default, not a dynamic login
acceptance claim.

Content wrapper field 1 is copied to session `+0x4460` and sent unchanged as an
eight-byte request by `0x0053506c` and the timed refresh at `0x00535290`.
Native `0x008c7f48` names `0x12/0x13` as client-config request/response.
The field is now `RequestToken`; its internals remain opaque. The BAP handler
and builder also use client-config names. Their output behavior is unchanged.
Field 2 is a uint32 at session `+0x4468`, exposed by `0x0035af6c` and used in
profile-cache change detection by `0x00490474`; its name remains unknown.
The prior uint64 Go member was narrowed to the native width, preserving its
observed zero serialization.

Silo follow-up established that `0x00340ed8` ORs the low 12 bits of client
configuration `+0x80` into the runtime silo value. It did not recover the other
retail bit allocations or the platform/activity-interface contribution.
Root 10 passes through `0x0028e4a8` into authentication-manager array
`0x01c18dd4` (count `0x01c18ed4`), via `0x00c61520`; individual ID meanings
remain unknown. Root 13's copy to `+0x47cc` remains the only established role.
No speculative policy names were introduced for these fields.

The account-detail matrix, account-detail mode and synthetic blob generator
are all absent at baseline. `notes/signon.md` incorrectly described a retained
mode and is now corrected. The ordinary success field 4 bearer is a separate
server-issued authentication credential and was preserved unchanged.

## Native method and reproducibility

Ghidra MCP reported no live instances. Read-only headless Ghidra used a7950x's
existing `/dev/shm/d1-guardian-ship-re-20260927/project`, project `destiny`,
program `EBOOT.1.24.elf`, image `netbugz/ghidra-mcp:7.0.0`. Binary SHA256:
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No binary or project changes were retained.

The first headless invocation failed project-owner validation; setting
`JAVA_TOOL_OPTIONS=-Duser.name=nickgregory` resolves that ownership mismatch
inside the temporary container. Existing analysis incorrectly treats PS3 ABI
register-save calls as nonreturning. The existing `NearbyDecompile.java`
helper skips those prologue calls in discarded analysis memory; separate
instruction extraction preserves the original code. Raw PPC immediate/call
scans recovered consumers that existing xrefs missed.

The bounded pass inspected the constructor/copy/getter/profile/telemetry chain,
config request/refresh/header consumers, runtime silo composition, root-10
authentication forwarding and root-13 references. Repeated copies alone were
not treated as semantic proof.

Compact evidence and extraction script:
`captures/ps3/analysis/20261003-signon-semantics/`. `evidence.json` records
addresses, provenance, artifact hashes and limits. Reproduce the instruction
extract with this shape (create your own work directory and unique container):

```sh
docker run --rm --name d1-signon-readonly --memory 6g --cpus 4 --user 0 \
  -e JAVA_TOOL_OPTIONS=-Duser.name=nickgregory \
  -v /dev/shm/d1-guardian-ship-re-20260927/project:/project \
  -v /path/to/evidence:/work \
  --entrypoint /opt/ghidra/support/analyzeHeadless \
  netbugz/ghidra-mcp:7.0.0 /project destiny -readOnly -noanalysis \
  -process EBOOT.1.24.elf -scriptPath /work \
  -postScript ReadSignOnEvidence.java
```

## Validation in this lane

Passed:

- `go test ./internal/signon ./v2/internal/http ./v2/internal/app`
- `go test -race ./internal/signon ./v2/internal/http`
- `go test ./v2/internal/bap -run 'TestLocalSignOn|TestAuthenticatedBAPRejectsBypassAndBindsAccount'`
- gofmt on changed Go files and `git diff --check`.

An independent temporary baseline package compiled from `b4d663e` was compared
against current output for all eight retail-content/key/root combinations,
with explicit nonsecret times, endpoints and bearer. Supplying the original
float components reproduced the complete baseline byte stream. Omitting the
vector differed only by removal of success field 9 and its enclosing length;
all remaining fields, including both content headers, were byte-identical.
The compact receipt is `wire-audit.txt`; temporary audit source/packages were
removed. No full golden response test was retained.

A small behavior test protects default omission and explicit caller-supplied
vectors across both key modes. The initial test compile referenced a nonexistent
wire helper and missed an import. A subsequent BAP handler rename exposed three
test call sites still using its old name. Both were corrected before the final
passing checks.

No emulator or console was started in this RE lane. The root agent owns focused
native login acceptance of the changed default and aggregate validation.
No commit or push was made by this subagent.

## October 3 — root native acceptance

The production server with default success-9 omission passed signed RPCN login,
the ordinary account prompt, Titan character selection and populated Orbit on
a3950x's custom RPCS3, using both LLVM recompilers. The menu helper completed in
160.23 seconds, including compilation wait and content verification. Two ordinary Cross
acknowledgments dismissed the fixture's Venus/Mars destination notices; the final
reviewed screenshot shows the ship, character card and Set Destination control.
There were no player assists, memory writes or new client patches.

Read-only PINE observations at native session addresses `01aa8bd0/4/8` were all
zero after authentication and again in Orbit. The live trace contains request
`0x12` with token `004c5486fb7e3c00` and its successful `0x13` response. This
confirms the default's login acceptance, not geographic matchmaking semantics.

Server binary SHA256:
`184d0eeb29444e69265ac127a381b844a41dd6a268f7b15dcbce3b42de3eb04a`.
The durable source manifest records its exact input tree; it precedes the
nomenclature-only BAP function/test renames, which receive the final Go checks.
Client ELF provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Compact evidence, source hashes, menu receipt and screenshot:
`captures/rpcs3/analysis/20261003-signon-semantics/`.

Standard control stopped the owned emulator. Both dedicated containers stopped,
and all four baseline binary/start/config/launch hashes were restored. Bulk logs
and disposable DB remain in ignored remote trial state. No mission replay was
needed for this SignOn change.

The final SignOn tree, including BAP name changes, passed `go test ./...` and
the workflow-pinned staticcheck v0.8.1 on a3950x. Focused SignOn/HTTP/app checks
also passed locally. These supplement the lane's race and one-off wire checks;
no database behavior changed in this follow-up.
