# 2026-12-02: native charge ownership and allocation lifetimes

This is offline source support for the raid worker. No emulator, controller,
player vitality, shared raid runtime or account state was changed. The source
is the installed build56578 ELF, normalized SHA-256
`672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833`.
The independent retained native asset trial is still a forced-endpoint/no-AI
control, not earned generator or raid progress.

## Ownership field order is now qualified

The local `80802864` / `fc154781` event has three eight-byte EntityRefs:

| Offset | Meaning |
| --- | --- |
| 0 | Entity owning the carry component: the ground charge allocation |
| 8 | Previous carrier entity |
| 16 | New carrier entity |

This order comes from the state setter and two independent removal paths,
rather than the observed timing of native717. Setter `6615d0` preserves the
current 48-byte runtime descriptor at carry+490, replaces it with the supplied
descriptor, then calls `660780(carry, previous, new)`. Removal functions
`660600` and `662110` preserve the previous descriptor, clear it and the
runtime+488 flag, then pass `(previous, null)` to the same producer.

Producer `660780` resolves both carrier entities and emits the event only when
they differ. It constructs the fields in the order above and delivers copies
to the carry and non-null carrier participants. Constructor `72050` preserves
the complete native lifetime handle in EntityRef+4; its first word comes from a
native lookup table and is not assigned a speculative network-allocation name.
An absent ref is all64 bits set. These runtime offsets refer to live carry
state, not coincidentally similar offsets in the separate source definition.

The [source contract](roi-raid-charge-lifecycle-source.json.gz) retains the
actual bounded instruction witnesses and full function hashes. Six
[mutation controls](roi-raid-charge-lifecycle-validation.json.gz) reject changed
old/new arguments, null removal, swapped payload fields and a lost lifetime
handle. The reusable exporter is
[`roi_raid_charge_lifecycle_contract.py`](../../tools/ps4/roi_raid_charge_lifecycle_contract.py).
Run it on the analysis host with the existing cached Capstone environment:

```sh
~/.local/bin/uv run --offline --with capstone python3 \
  tools/ps4/roi_raid_charge_lifecycle_contract.py \
  --native-image /private/56578-normalized.elf \
  --observation progress_logs/ps4-port/roi-raid-native-charge-observation.json.gz \
  --output /private/charge-lifecycle-source.json.gz \
  --validation /private/charge-lifecycle-validation.json.gz
```

This is a local event with allocation-bearing refs. It is not a proven C12
publisher or authorization to accept native717. A null new carrier also occurs
on generic removal paths, so carrier loss alone does not distinguish throwing,
dropping, destruction, death or another cleanup cause.

## The retained throw has one concrete retirement, but no selected-object join

The retained021 observation contains multiple simultaneous ground charges.
Carry component `0ffacb82`, entity `10fb831c`, is still present at
1796195551.019. It disappears by1796195551.677, when the held effects also
withdraw. By1796195553.958 the same object slot has a new full handle
`11fb831c` with carry component `32facb9b`. This is a retired/reused lifetime,
not an unchanged object found under a shorter slot index.

Another charge, `51facbc2` / `21fb831a`, disappears in one sample and returns
with the exact same full handles. That is a direct negative control against
equating a missing enumeration with retirement. The exporter preserves every
retained charge/effect sample without adding a pickup or consumption count.

Those snapshots did not record runtime+490 or the local2864 payload. They
therefore cannot identify the selected object among the concurrent charges or
exclude autonomous expiration as the cause of the retired lifetime. The
source-backed F4 allocation path creates a new object; these autonomous drops
cannot be adopted as that managed allocation from shared source identity alone.

## Remaining chain

The existing receipts establish ordinary R2, held-effect withdrawal and a
ground explosion. They do not establish a boss-target hit. The next source
lead is held entity `817ec390`: its component `817ec39c` has definition
`808028b6`, runtime `8080230c`, and pattern reference `817ec3be`. Its actual
pattern/release consumers still need to be joined to the original allocation,
fresh throw, impact target and subsequent retirement. Native717 and generic
attack-label reports remain insufficient independently.

## Extended source pass: middle reference and clear-state lifetime

The [version-3 source](roi-raid-charge-lifecycle-source-v3.json.gz) adds the
actual common carry component, SHA-256
`a897b9732408ea4001c89a64f11935d00593eee8beda0c4f205afd39fa2e460a`.
The definition has no alternate configurations. Its three references are:

| Definition offset | Source entity |
| --- | --- |
| +490 | `817ec390` |
| +4a0 | `817ec391` |
| +4b0 | absent |

The earlier carry exporter retained +490/+4b0. The middle reference is a
separate dependency. In setter `6615d0`'s FALSE-state branch, `661a73` calls
`32ea00(original entity, 817ec391, original entity)`. That helper builds a
construction context, writes the original entity at context+40/+44, then
delegates to `32e4f0` / `30ae30` using the existing entity. This is distinct
from the canonical F4 fresh-entity path `32e080` / `32dbf0`. It is not called a
parent assignment or independently identified as R2 here.

The actual default flag bytes are253/1. At `661a15` the second flag's bit0
branches past the code which could set R15B. It remains zero after the source
application step, and `661ba9` therefore skips the original entity retirement
call `32e340`. The setter then emits its old/new carrier event. Thus this
carrier-clear branch does not itself consume the original allocation. Any
later impact, expiration or other terminal needs a separate current-life
witness. This does not exclude behavior executed by the still-unread
`817ec391` dependency. This establishes call order, not completion of queued
initialization or physical effects.

Version3 passes thirteen
[rejected mutation controls](roi-raid-charge-lifecycle-validation-v3.json.gz),
including source reference, alternate configuration, lifetime flag and skipped
retirement branch. Add the actual extracted component to reproduce that mode:

```sh
  --carry-component /private/817ec384_ref-80800861_type-10_subtype-00.bin
```

The ELF's separate named `biped_throw_initiate` simulation event is also
retained as a limited lead. Its consumer `bb8ba0` resolves its first word with
the existing `6ed9f0` player helper, copies its second word into local
command0d+38, and dispatches through `36e2d0`. Table slot `1935978` resolves to
object `1933268`, vtable `19331b0`, callback `37d250`. That callback separately
requires a resolvable command+20 reference. No SIVA-specific R2 producer,
original-charge reference or target is inferred from the event's name.

## Exact extraction boundary and remaining observations

Metadata resolves both the missing72-byte pattern `817ec3be` and the missing
2,260-byte entity `817ec391` to
`ps4_cosmo_plaguelands_destina_07f6_3.pkg`, compressed block49. The pattern
extraction aborted inside the native Oodle bridge. The original helper path
and the raid worker's qualified helper path are byte-identical binaries and
decompressors, so the two attempts are not independent decoder controls. The
entity was checked with metadata only; the known failing block was not retried.
[The compact failure record](roi-raid-charge-lifecycle-extraction-negative.json)
retains tool, library and package hashes without game payloads.

New source-triggered F4 creation remains a possible managed-allocation avenue;
the existing Source constructor is not categorically unusable. It creates a
new object rather than adopting an autonomous drop. Any such reconstruction
must avoid duplicate emission and preserve exact current allocation, owner and
consumption semantics. Whether the original SIVA entity becomes directly
attached to the Guardian, as required by common bound-parent feedback, remains
unqualified; merged held-child effects are insufficient to answer it.

The retained no-AI throw supplies no boss-target impact observation. The
remaining acceptance chain needs the selected allocation's current EntityRef,
its actual carrier transition, an independently qualified R2/release witness,
then the same source's attributed target hit and later retirement. Neither
generic717, the named simulation event, effect withdrawal nor a ground
explosion alone supplies that chain. No runtime permission was added.

## 2026-12-02: block 49 recovered with the existing decoder dependency

The earlier extraction failure is resolved. The
[recovery receipt](roi-raid-charge-block49-recovery.json) preserves the metadata,
hashes and independent native shapes; the earlier negative record remains as
run history. The selected revision is `_07f6_3.pkg`, but its block 49 entry
references stored data in `_07f6_0.pkg`. All four installed revisions have
identical target entries and block metadata: file offset 7,694,336, stored
length 63,765, flags 1. The expected and actual stored SHA-1 both equal
`ccfa374dff66e3617485dd8fa415ebeb8b7dce3e`. There is no evidence here of a
truncated target block or a wrong patch dependency.

The scratch working directory lacked the existing Oodle bridge's companion
`oo2core_3_win64.dll`. Adding a scratch symlink to the already-present companion
made normal `tag_meta` extraction succeed, without changing package, helper or
library bytes. Its SHA-256 is
`205e34a75c796ded46127d472a80adb0eb848ead6184e5eba71c8e37906046e5`.
The whole 262,144-byte uncompressed block has SHA-256
`ec3add184f5237f7c4aeccc0f8175990cd71a2df312ee3f21f7933ce2322030e`.
All three target slices equal the ordinary extractor outputs, and the
`817ec384` slice equals the earlier independently retained extract byte for
byte. The whole-block invocation uses the same decoder, so it is not a second
decompression algorithm. Registered native ELF types independently validate
the recovered entity array, pattern array and four-byte action leaf.

| Tag | Bytes | Recovered fact |
| --- | --- | --- |
| `817ec384` | 3,328 | Exact earlier charge-component control |
| `817ec391` | 2,260 | Components `80aae3a4`, `817ec39d`, `80aade40` |
| `817ec3be` | 72 | One `80802761` action, identifier `316c179f` / native717 |

Component `817ec39d` contains one `808028a6` action with raw kind 26. Its
target-payload array is empty. This does not qualify a damage, throw or impact
producer; neither its raw kind nor the clear-state entity's name supplies that
meaning. The recovered tags, raw block and decoder remain private on the
analysis host; only compact numeric evidence was copied into this repository.

## 2026-12-02: held pattern and owner context

The [version-4 source contract](roi-raid-charge-lifecycle-source-v4.json.gz)
joins held entity `817ec390` through component `817ec39c` to the recovered
pattern. Definition `808028b6` references `817ec3be` at +68. Its concrete
runtime class is `8080230c` / GUID `805bb277`. Reflected source bindings are:

| Definition offset | Adapter | Runtime method | Native callback |
| --- | --- | --- | --- |
| +80 | `80aafee1`, `80800581` / `808008fe` | `8080230c:2` | `003eea60` |
| +90 | `80aafee2`, `808007e9` / `808004cd` | `8080230c:3` | `003eebb0` |

Callback `003eea60` checks the owning entity's occupancy bitmap, constructs
context through `003e1740(component+24)`, appends the component's owning entity
at +2c through `00111680`, then executes definition+68 through `001116b0`.
The context constructor copies its resolved owner into actor+4/+8. The
independent [named-incident publisher contract](roi-raid-named-incident-source-v2.json.gz)
qualifies this action class's player-only incident producer. The periodic
pattern list consumed by the other callback is empty in this held definition.

This closes the source-to-owner-context callback, not its generic invocation
timing or a once-per-possession lifetime. The callback has no local
once-per-possession guard, and its bitmap test does not independently compare a
full generation handle. The emitted player payload carries no original charge
allocation. Native717 remains insufficient for pickup permission, throw,
boss-target impact or consumption credit. No raid runtime was changed.

Version 4 rejects all twenty
[mutation controls](roi-raid-charge-lifecycle-validation-v4.json.gz), including
changed context/target sources, a lost occupancy guard, the wrong pattern call,
a changed incident identifier and a nonempty clear-state target list. Reuse the
existing exporter with the extracted dependency directories:

```sh
  --charge-tags /private/held-dependencies \
  --charge-tags /private/recovered-dependencies
```

The smallest missing dynamic join is still a current-life ownership witness:
the exact original carry entity from local2864, its previous/new carrier refs
and the selected current Guardian. A fresh singleton held-effect query can
separately establish that Guardian's source-qualified SIVA attachment. It must
not choose one concurrent ground allocation by proximity or absence. An
observation-only callback sample could additionally bind the reflected method
to that component life; a later same-source R2 release, attributed target hit
and terminal/retirement remain separate requirements. No new gameplay was
requested or performed by this offline lane.
