# Objective HUD countdown research — October 15, 2026

Scope: recover the shared mission objective countdown request after Shadow
Call's authoritative four-minute timeout, retry and completion passed while no
race numeral appeared. The mission implementation/validation owner retains the
production and emulator lanes. This research used no emulator control, server
build, gameplay memory writes, commit or push.

## Provenance and method

- Read the repository guide, mission implementation skill/worker handoff and
  current protocol, encounter, objective-marker and Crota notes.
- Ghidra MCP discovery returned no running instance. Only bridge processes were
  present. The existing root `destiny` project was used headlessly with
  `-readOnly -noanalysis`, program `EBOOT.1.24.elf`, Ghidra12.0.4 and language
  `PowerPC:BE:64:A2ALT-32addr`.
- Program and independently read ELF SHA256:
  `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
  Its TLS-only patch provenance is
  `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
  The local filename ends in `.elf`, but the hash establishes the CA-patched
  build. No gameplay instruction patch was used.
- Local space initially remained about400MiB, so there was no repeated program
  opening after the preceding ENOSPC failure. Raw PPC inspection proceeded with
  Capstone. After the coordinator recovered about1.5GiB, bounded Ghidra queries
  succeeded and explicitly reported discarded project changes.
- `tools/GhidraDecompileRanges.java` now preserves the reusable bounded query.
  It temporarily removes known GCC register-save trampoline calls for analysis;
  it must run under `-readOnly -noanalysis`. The helper was exercised from an
  isolated ignored script directory against the exact program. The full tools
  directory produced an OSGi bundle-loading error for a separate reference
  query; the previously compiled isolated reference helper worked.

Durable native evidence is
`captures/ps3/analysis/20261015-hud-countdown/native-evidence.json` and
`native-decompilation.txt` in that directory. The JSON records exact instruction
bytes, function bounds, source/program hashes, interpretation and limits.

Ghidra cannot decode `lvewx` at003a7bb8/003a7bbc in an unrelated progress-count
fallback. The timer branch is separately decoded, and raw PPC bytes establish
its actual fallthrough. The decompilation warning is retained rather than
treated as a game instruction failure.

## Recovered presentation request

Schema80802a1b/root011b88bc is the F32 objective authority. Its native state
begins at sensor runtime+110:

| Authority field | Sensor runtime offset | Recovered use |
| --- | --- | --- |
| Phase+00 | +110 | Nonzero required by objective collector |
| Timer+10 | +120 | Existing80800ab3 scene-clock timer core |
| Boolean+2c | +13c | Requests timer presentation independently of Running |
| Completed/Required+30/+34 | +140/+144 | Existing progress fields |
| Waypoints+40 | +150 | Ten entries, native stride40 |

Constructor003a6520 explicitly clears the authority beginning at+110. Native
003a6e38 tests nonzero Phase, Boolean+13c and a resolved owning scene before
sampling the timer. It updates qualified waypoint progress fractions, remaining
seconds and a source-threshold predicate. There is no timer-expiry callback in
that gated path.

Native003a72a4 constructs a300-byte objective HUD record. Its timer path is
003a7bf0–003a7c4c:

1. Boolean+13c false or no owning scene sets HUD+110 to-1.
2. Otherwise it binds the core at+120 through00c15654 and reads00c15198.
3. Negative remaining becomes0; the value is stored at HUD+110.

`ShowTimer` describes the recovered opt-in without claiming every requested
timer is presently visible. `Running` controls clock advancement separately.
The production owner was given this evidence before changing the field name or
Shadow publication. Sparse omission and complete checkpoint clearing still
matter; preserving the previous persisted JSON key avoids silently losing
stored authority during the source-level rename.

## Clock, pause and expiry

Native00c15198 reads sampled remaining from core+10. If Running is true, it
computes elapsed advance from the current scene clock, sample tick and rate,
clamps elapsed to the authored minimum/maximum, then subtracts that advance
from remaining. It converts the resulting native ticks to **milliseconds** using
the owning scene frequency (`1000/frequency`). It does not assume a fixed30Hz.

Consequently, a shown paused timer retains sampled remaining; a running hidden
timer remains hidden; a shown expired timer can remain0 until the server changes
the presentation or objective phase. The observed server deadline/reconnect
policy is separate: final wire publication must sample the current deadline and
scene tick, and reconnect must not grant another full duration. This research
does not invent a new mission pause policy or client expiry behavior.

## Other gates and adjacent fields

- Collector003a7dac rejects Phase0. Source config+4c values1/3/5 share the third
  HUD slot; other values can occupy the first two. These numeric source-category
  values remain unnamed. Their slot-selection logic means ShowTimer alone is
  insufficient when an objective is absent or another objective owns its slot.
- Source categories1/5 additionally inspect runtime+404. In003a72a4, a false
  gate with output Phase1/3 suppresses the timer back to-1; other output phases
  clear that record. The precise category/gate names remain unresolved.
- 003a67ac uses authority+0c as an index into20-byte authored objective text
  records. It is not read by the timer gate.
- 003a6c28 copies authority+04's sensor reference into the Source fields of all
  ten waypoints. It is not read by the timer gate. No broader name was invented.
- Authority+2c0 is popcounted into HUD+40; +2c4/+2c8 feed HUD+34/+38. Their full
  application meanings remain unqualified.

The exact Shadow source is placed80cc1f39 → config80cc1f40/class80802590,
definition80802993 at payload464. The verified1460-byte file SHA256 is
`990830781a778b98817a20eba88d56623de5a9a59a5cb11b84e2ca160ceeb9b1`.
Its config+4c is0, so the category1/5 suppression path is not its presentation
path. The mission owner is preserving the compact source fixture.

## HUD data path and distinct timer families

00392d08 collects F32 records into three300-byte slots;00393180 returns that HUD
buffer. Native007659c8 copies the selected slot's+110 remaining milliseconds
into objective-provider+e0. The objective widget update at00814edc copies
provider+e0 into widget+180. Native00815bf4 tests this value against-1 and sets
a separate timer-present bit4000 when it is present. These observations link
the recovered Boolean to the HUD path rather than merely an internal clock.
The exact digit-format callback and rounding policy were not recovered in this
bounded trace; timer data and its presentation-presence flag are qualified.

Do not conflate this request with:

- F17/schema80800725 lifetime/activity clocks, which serve lifecycle timing.
- Object808027e9's Enabled/core/separate+20 presentation accessor, consumed by
  00c82fb8 and connected through object expressions/events. Its+20 flag has not
  been equated with the F32 request.
- Ir Yût's visible Liturgy countdown, started by the authored actor temper
  input; that positive native trial does not establish F32 publication semantics.
- The world-controller `countdown-timer` member registered at009110c0/00917fd0,
  which belongs to the distinct world-controller goal schema. Finding that
  literal did not identify the F32 formatter.

The mission owner's retail video comparison independently located Shadow's
digits beside the collapsed objective diamond. That is presentation evidence,
not a source of wire fields. Actual Shadow timer-enabled rendering remains the
targeted native acceptance boundary after implementation.

## Validation and teardown

The new helper compiled and produced the confirmed gate/core/collector
decompilations from the original existing project. Exact native bytes were
independently decoded before normalization. All queries used read-only project
mode and discarded changes. No persistent Ghidra instance or emulator was
started. The implementation owner retains gameplay acceptance, source fixture,
publication tests and final integration checks.

The final helper version also regenerated the provider/widget decompilations in
`native-hud-data-path.txt`. A consistency check verified all14 saved instruction
ranges against the hashed ELF, including each recorded instruction's bytes and
the helper/decompilation artifact hashes. Scoped `git diff --check` passed for
the research files. The exact digit formatter remains a bounded RE limit;
native timer-present propagation is recovered and supports the implementation
owner's focused rendering trial. The Ghidra lease was released after the final
read-only query completed.

## October15 addendum: category1/5 membership eligibility

The independent Moon Warsat display check reached an active timer publication
but exposed the additional category1/5 gate. Its installed F32 config is
`80d5e2b8`, SHA256
`3574022d26ffbf11ee579ce50668729ef8d438bcb21c9d4ee95983bdaee9a598`.
Definition80802993 begins at1124; the category byte at definition+4c, absolute
1200, is1 (`01000000`). This source category is still unnamed. Shadow's source
category0 and accepted native countdown receipt remain a separate, completed
boundary.

The resumed RE lane reopened only the existing Ghidra project read-only, after
confirming no active Ghidra instance or headless owner. It performed no emulator
control, memory writes, server build or production edit. No Codex session or
rollout file was read, modified, compressed or otherwise touched. Local scratch
space remained approximately973MiB; the bounded queries completed without an
ENOSPC retry.

New durable evidence:

- `captures/ps3/analysis/20261015-hud-countdown/category-eligibility-evidence.json`
- `captures/ps3/analysis/20261015-hud-countdown/category-eligibility-native.txt`

The JSON includes15 original-ELF instruction ranges, exact bytes/hashes, the
808009ed/808052fe/80800a39/80800c2d/80802a1b descriptors, and the category source
witness. The text preserves the bounded Ghidra query plus independent Capstone
decoding. Both use the already-qualified CA-patched ELF hash and manifest above;
all temporary Ghidra analysis changes were discarded.

### Exact mask domain

Authority+2c0, formerly `Unknown2C0`, is a **membership group eligibility
bitmask** for the recovered category1/5 presentation path. This follows the
complete native identity join:

1. Player constructor00134db0, handle replacement00134ed8 and identity
   replacement00134f94 initialize native player+04 to signed-1.
2. They resolve the active membership object through0012f134/001d56d0.
   Accessor001da88c returns object+68; the caller adds8 for the native808009ed
   membership base.
3. Lookup001dac78 searches the membership **reserved mask at+502c**, comparing
   exactly eight bytes at membership+8+groupIndex*250 with native player+08.
   These are the group's network identity bytes, represented by
   SelectedAccountJoinIdentity.HardwareID, not an F12 controller index.
4. The matching GROUP slot number is stored in native player+04. The descriptor
   independently places connected/reserved/entity-recipient masks at
   +5028/+502c/+5030; reserved is server Counters[1], with20 wire bits.
   This agrees with the earlier independent `notes/strike-admission.md` proof.

Original PPC compares against0x13 and scans indices0..18. Schema808052fe still
has20 group rows. This narrower native search limit is retained explicitly;
no reason for it or supported slot19 presentation is invented. Lookup returns
the first reserved eight-byte identity match. Duplicate reserved network
identities are therefore ambiguous even if a later row has matching full
account/character fields.

### Local gate reconstruction and HUD effect

Authority application003a68c0 copies F32 state into runtime+110 and clears both
runtime+400 and Boolean+404 on every update. For source category1/5 with a valid
owning scene/current local player, it enumerates16 native pool slots through
00136a3c. For each valid player with+04!=-1, it sets or clears local+400's
pool-slot bit from authority+2c0's **GROUP-slot** bit at player+04. It then tests
that projected local mask using current player+4c and stores the result at+404.

Player+4c is an independently supplied32-bit field with its own setter0013532c.
It is downstream of the GROUP-to-pool conversion; this evidence does not equate
it with a membership GROUP, F12 sensor index or bare ordinal. The original PPC
`slw` consumes its low6 shift-count bits; the high26 bits do not affect that
shift. Native player handles/pool order, F12 controller assignment and membership
GROUP indices remain separate domains.

HUD construction003a72a4 samples ShowTimer first, then applies the category gate.
When category1/5 has+404 false, output phases1/3 suppress the sampled timer to-1;
other phases clear the objective record. Thus ShowTimer=true with a zero
eligibility mask remains hidden for Warsat even though its core clock advances.
The existing popcount of authority+2c0 into HUD+40 is a second qualified consumer.
This identifies the field's bit domain and presentation effect, not the retail
policy for deciding which players have earned event participation or rewards.

Two Ghidra output artifacts are explicitly bounded by original instructions:
00136b68's decompilation incorrectly prints an unconditional-1 output, while raw
PPC copies the resolved handle from the stack;001dac78's decompilation loses a
loop induction value. Neither artifact is used to override the exact native
search, byte comparison, bound or return. The production owner received the
qualified GROUP mapping and durable evidence before implementing its identity
helper. The Warsat owner retains read-only live corroboration and rendering
acceptance. Current notes and production changes remain with their assigned
owners.

During read-only live corroboration, the Warsat owner first sampled F32 offsets
from the catalog's `sensor_address`. That is metadata/transport state, not the
F32 runtime component; the sampled timer words were a neighboring F5 identity.
All F32 phase/timer/mask/gate values from that read are excluded. The corrected
sampling contract in the new evidence uses `resource_address`, guards config
80d5e2b8/definition-offset1124/runtime-schema80802590, resolves its+104 sensor
handle back to the same metadata entry, and rechecks process/resource/sensor
identity before and after reading the F32 fields. The separate player-row read
showed the owned row's+04=0 and+18 matching the actual character; its+4c value
had nonzero high bits and low6bits0, reinforcing the decision to retain native
shift semantics without naming the whole field as a bare ordinal. Corrected
F32 live values and rendering acceptance belong to the Warsat owner's receipt.

The Warsat owner's tracked
`captures/rpcs3/analysis/20261015-hud-countdown-warsats/negative-observations.json`
now independently joins GROUP0's network identity prefix to native player+08 and
its character identity to native+18. Eleven shown/running wire publications
have a zero eligibility mask while deploy/defend screenshots lack digits. This
is the qualified hidden-countdown negative; it excludes the metadata-based F32
read and does not claim a corrected runtime sample or post-fix rendering pass.
