# Resource lifecycle generation — September 26, 2026

## Scope and result

Completes resource stage (b), R6/R7 and E2 from
`notes/capture-replacement-plan.md`, following
`progress_logs/2026-09-26-resource-snapshot-generation.md`.
No commits, pushes, RPCS3 runs or remote trials were performed by this agent.
Existing uncommitted changes were preserved.

All runtime resource capture loaders, named fixture pushes, destination fixture
policies, resource prewarming and the 526-row Mars catch-up schedule are removed.
The seven child families now have shared codecs/current-state construction:
account, selected, runtime item, world character, compact activity, world account
links and compact account links. The latter two use the same layout.

Converted callers include:

- Initial/create p0/p2 resources and common resource subscription acknowledgement.
- C02be participation, compact joinability, current owned roster and live target.
- Director initialization clocks and current activity selection/retirement.
- Local activity preparation/service binding; Guardian, City Arrival,
  Restoration, Dark Within, Warmind, Strike, Patrol and Venus interleave callers.
- External activity `.setup`/readiness gate using current C03 instead of captured
  request matching, token/clock bit patches or historical timing.
- Guardian grant/equipment and City completion resources from persisted state.
- Debug quest refresh (including Zavala/Restoration marker requests): current
  persisted p4 and optional p0, with actual revision in generated completion.
  The debug operation does not claim to grant or complete a historical quest.
- Offline demo export: explicit file reader moved to the catalog executable;
  `DecodeDemoInventorySeed` is a pure decoder in BAP.

Resource evidence loaders remain only in `_test.go`; obsolete destination policy
and Mars schedule tests were removed along with their subject implementation.
Old capture-delay flags, per-destination ordinal resource pending flags and
unreachable duplicate create-ACK paths are removed. Sensor/selected-account
phase replay remains R1 work and was not represented as completed here.

## Reverse engineering and provenance

Read-only Ghidra analysis used `EBOOT.1.24.elf`, the CA-only 1.24 image with SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No new binary patch was made.

Command shape (isolated script directory avoids the tools-directory OSGi issue):

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath .d1/resource-re-scripts \
  -postScript GhidraDecompileFunction.java 0xADDRESS \
  -log /dev/null -scriptlog /dev/null
```

Additional isolated helper scripts read descriptors and native references. PPC
shared-prologue entries sometimes decompile only a thunk; querying the body at
+8 supplied the actual function. Raw local output is working evidence, not a
durable dependency or justification for a field name by itself.

### Account links, compact state and participation

Both 81-byte account links have native size 0x50. Schema roots are 0119af84
(world 80801921) and 011ab808 (compact 808018b7). Native +00/+08 are account
and character keys. +10 is **27 UTF-16 units**, +46 is **5 UTF-16 units**:
clan name and tag, including zero terminator/padding, encoded XOR 0x8000 per
unit. Wrappers 80805af2/root 011859c4 and 80804712/root 0117982c establish
widths. Across 240 full captured rows there were nine patterns, 196 empty;
nonempty patterns decode real clan names/tags, including accents and ®. This
corrects the earlier unknown-array interpretation; historical logs are retained.
The server currently has no clan membership model and emits empty strings.

Compact 80801810/root 01187eec has native key +00, activity short ID +08,
class +0a, level/display +0c and joinability +20. Display 80801923 is shared
with broad/world character resources; level wrapper is 808016f8. All current
values come from owned character/items/progression, not destination snapshots.

Joinability 808018db/root 01163570 contains policy +00, signed Unknown04
and signed Unknown08. Policy 808018e5/root 011e1958 describes public/friend
capacities, privacy and blocking flags. Consumer 0074bc84 uses friendship to
choose capacity, handles negative capacity as unavailable and translates
privacy/flags into admission denial; flag bit 0 is loading. Unknown08 is compared
with local platform selection via 00c36754, but its full enum is not established.
Unknown04 was retained after bounded consumer attempts rather than renamed as
an unsupported revision. The same policy codec serves compact field 4 and
selected field 7.

Participation roster 80801927/root 01168ef0 contains 20 members of native
stride 0x30. Member 808016d7 has account +00, emblem +08, display name at
+0a (17 UTF-16 units) and unresolved four-bit Unknown2C. Consumer 007a6644
copies these into account/UI state, establishing the name interpretation.
Generated display names reserve a NUL and truncate by rune to preserve surrogate
pairs. Native trailing roster scalars +3c0/+3c8/+3d0/+3d4/+3d8/+3d9 remain
independently optional; +3d9 is the client's readiness value.

Target 808018fe has a byte string capacity of 128 and a stamp. Live join data is
exactly 78 bytes: a shared `worldwire.PeerRecord` (security ID, typed address,
security key) followed by Unknown3C [18]byte. Consumer 00c4f04c copies the native
144-byte containing object; tracing did not establish subfields inside the tail.
The native transmitted unit and its exact length are established; the tail is
preserved only from live input. Missing descriptors stay absent/clear, never
filled with captured player identity. The public roster currently supplies the
owned local player; R1 should add admitted server-owned peer membership.

### Activity activation and service bindings

Selected field 6 is 808017b9/root 011d7a8c, native 32 bytes: activity short ID,
Unknown02, Unknown04, authored mission level, service token and activation flag.
Selected object native +29a0 is the tuple and +29b8 its activation flag.
0047f8b8 detects a false-to-true edge and calls 0048269c through manager call
004801c0, constructing desired state 52. Consumers 0037062c/003706c0 feed
world state. This is distinct from authored level (root 3) and mission completion.
The old Mars 190/12 and 192/13 tuples belonged to earlier historical activities;
they are not prerequisites to selecting the current Exclusion Zone 193/15.

Generated state uses selected activity + current live service preparation + a
new current readiness report. Selection generations reject retired callbacks;
new connection identities invalidate old readiness even if the service token is
unchanged. Repeated Director selection/admission/preparation is idempotent.
The activation edge is natively established; choosing current prepared-service
readiness as its server policy is an inference pending orchestrated live trials.
No captured request count or elapsed row schedule remains in that policy.

Account field 23 at +6d48 is 32 bindings of 80801eb7/native 16 bytes: selector
at +00 and token at +08. Selector 0 binds live connection identity; selector 1
binds the live activity token. Field 24 at +6f48 is a fixed 32-key array, field
25 at +7048 an optional scalar. Bounded native reference/offset searches were
inconclusive (many BSS/vtable false positives); no invented revision semantics.
Unowned optional values remain absent. Clock state uses current Unix seconds,
global 8 Hz ticks and selected-character 4 Hz ticks, shared across callers.

### C03 and the corrected C08 envelope

Native sender 002742dc/+8 uses PTR018dedd4 -> 01aabd60. Registration at
012ec698 references that BSS slot and token 6085e283; embedded handle 80800e98
has root 011bc108. The native C03 object is allocated as 256 bytes, copies 0xfe:

- Root 0/native +00: CorrelationID. Constructor 003388b8 generates four random
  bytes; result consumer 00270e54 compares this word.
- Root 1/+08: ServiceToken.
- Root 2/+10: identity 80800c2d/root 01172948: HardwareID [8], Unknown08 [8],
  account key +10, character key +18 and required connection identity +20.
- Root 3/+38: profile 80800b1f/root 0116fb94: four-bit Unknown00; 128 biased
  client-tag bytes; Unknown88/90/98 uint64; optional repeated connection identity
  +a0; UnknownA8/AC int32; optional hardware ID +b0. Other names remain unknown
  after native constructor/copy/consumer inspection. Byte tag wrappers are
  80804056 -> 80804008.
- Root 4/+f0 boolean, root 5/+f4 unsigned 17-bit value, root 6/+f8 uint32,
  root 7/+fc uint16. Widths are enforced; no invented meanings.

The former `UnkBody30` is the required connection identity; old
`UnkBodyD1[9]` straddles the optional repeated value and is not an aligned uint64.
Typed parsing checks repeated identity consistency and outer/inner service token
consistency, all lengths and zero-only final alignment bits.

**C08 actual layout:** token [8], variant [1], kind [4], body length [4],
UnknownHeader [4] at +17, schema body at +21. There is no trailer. All 81 captured
C03 requests parse to the full 1903-bit/238-byte native body and reserialize
exactly with this boundary. All inspected C08 kinds use the +21 boundary; C09
has its separate +17 response body. C03 header word was zero in all 81 samples;
other C08 kinds vary (e.g. C06 0/2/6, C23 3/11/409). Its intent is unresolved.

Native serializer 00276744 initializes the bit writer and calls 001db184 ->
00278b98 -> 00277cc4 -> 00e30084. Type table 01898580 maps ordinary scalar
writers through 00e3f7e8/00e3f868/00e3f924; 00bee7cc writes uint64 and 00bee444
starts at bit zero. There is no extra four-byte integer padding. The sender
passes selected-account +6ba4 through the transport virtual call at +18, but
tracing did not conclusively identify the final envelope writer/word semantics.
`UnknownHeader` is therefore intentionally not called a sequence.

## Validation and retained behavior

One-off complete parity checks passed for representative link/compact/activity/
service layouts, then were removed. C03 parity passed all 81 captured requests,
then the temporary corpus assertion was removed. No huge expected byte arrays
or permanent whole-resource golden tests were added.

Retained tests cover fresh account/character identity, empty clan state,
current class/level/equipment, capture-free working directory, live public
joinability, descriptor length/clear/sparse merge, UTF-16 boundaries, malformed
C03/truncation/token/repeated-identity conflicts, current activation and retired
selection generations, failed preparation retry, repeated admission, and a
same-token reconnect with changed connection identity. Existing mission
progression/reward receipt/dedupe tests remain and pass.

The reconnect test caught a real integration issue: legacy outbound
`projectAccountPreferences` deliberately removes fields >=7 from captured
account state. It was deleting generated field 23 service bindings. The typed
`ownedResourceMessages` boundary now marks `generatedOwnedResource`, bypassing
historical projection for already owned DB/session pages. Captured/legacy
messages retain their existing scrubbers pending R1 migration. Completion uses
the actual sent p4 sequence, not a global cached estimate.

Focused checks passed for `internal/bapwire`, `internal/worldwire`,
`v2/internal/bap`, `v2/internal/debugapi`, `v2/internal/app`,
`v2/cmd/d1-fixture-catalog`, `v2/cmd/d1-v2-server`; staticcheck v0.8.1 over these
packages, gofmt and `git diff --check`. Full-tree, PostgreSQL/browser checks and
remote gameplay remain orchestrator responsibilities. No live success is claimed.

## Exact R1 and adjacent handoff

Use `ParseSelectedAccountEnvelope`, `ParseSelectedAccountJoinRequest`,
`SelectedAccountJoin`, `worldwire.JoinDescriptor`, `participationRoster`,
`fireteamTarget`, `BuildCharacterSessionResources`, `observeResourceJoin`,
`publishActivityPreparation` and `activateResourceActivity`. All dynamic inputs
come from current owned DB state, live client setup/participation and selection.
The local world-host `worldhost.Identity` must remain distinct from client peer
credentials; existing Director/BAP/STUN sharing is unchanged.

R1 must remove `legacySelectedAccountRequestView`, its inverse
`SelectedAccountRequest.nativeEnvelope`, old Body-at-17/Trailer assumptions,
`SelectedAccountSetup03Body` raw span rewriting and remaining selected response
replay. Only the compatibility adapter feeds old consumers; new resource code
never uses it. Remove legacy outbound account/inventory/level projection once
all remaining senders build owned state, preserving the explicit generated-owned
boundary until then. Do not remove checks by broadly skipping legacy projection.

Remaining serving capture readers: `fixtures.go:loadSelectedAccountBurstFixture`
(R1), `bubble_sensors.go:capturedTowerAdmission` (R8), Guardian/story projection
readers (R9/R10), Devils encounter/private-scene/checkpoint readers (R11–R13).
Probe body injection remains E1. `resolveRepoRelativePath` is in `fixtures.go`
solely for these readers and test evidence; no resource serving path reaches it.
External `<gate>.setup` is current live C03 input (E2 complete), not historical
capture data. Offline demo export explicitly opens its documented capture paths.
