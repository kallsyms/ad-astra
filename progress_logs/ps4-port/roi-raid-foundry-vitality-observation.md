# Foundry Vosik native vitality observation — December 2, 2026 UTC

Build 56578 samples both F2 vitality channels without a telemetry request flag.
The retained solo Titan pull contains no body or shield field for Foundry Vosik.
An omitted field provides no vitality measurement. Neither the two ordinary
weapon shots nor the reported retirement state establish whether Vosik's
shield or body took damage.

## Native source

Normal Foundry map21 uses registry `9248431d`, F2:50 `sq_machine__boss`,
placed controller `8179ee2e`, configuration `8179ee67`, class `80800810`,
sense `808005d9` and authority `80800868`. The
[installed encounter catalog](roi-raid-encounter-source.json.gz) preserves
that join. The
[independent network descriptors](../../v2/internal/bap/testdata/roi-raid-native-authority.json.gz)
put normalized, optional four-bit fields8/9 at sensed offsets `+3c/+40`,
with separate presence indices16/17. Retirement is mandatory field10.

In the pinned 56578 executable, the class ordinal resolves to native GUID
`f8b3d457`. The relocations at `0197df90` and `01974798` both reach that
registered class handle `028bab90`. Initializer `00bddd63–83` associates it
with nine reflected entries at `01972700`. Entry `019727a8`, method hash
`12d35ead`, resolves to getter `001bf200`. That getter calls `001bf2a0`
and exposes the block at actor `+1ac` through the exact `808005d9` schema
handle. For a bound actor, the updater uses the handle at `+218` and writes
both vitality values without a request mask:

- `001bf57a–7f` uses the actor body interface at `00bddb90` and writes
  actor `+1e8` (sensed `+3c`).
- `001bf591–94` uses activity-game-system service virtual `+28` and writes
  actor `+1ec` (sensed `+40`). Registration at `004174e4` uses the
  service subobject at system `+18`, whose vtable `01935f70` is installed
  at `0041814b–56`. The relocation at `01935f98` selects `003d94e0`.
  It reads output `+18` from `004f2e80→004f61b0`. The aggregation routes
  damage-section kind1 at `004f63f6` and normalizes its aggregate at
  `004f683d`. A failed damage-component query also returns zero.

The unbound branch checks authoritative Enabled byte `+6` and the sensed
retirement latch. When enabled and unbound, both fields become 1.0 before
retirement or 0.0 afterward. The branch and the two outputs match the known
[older fixed-actor getter](../2026-09-18-restoration-actor-producer.md) and
[PS3 shield consumer](../../notes/crotas-end.md). None of these fallback
values independently witnesses a bound boss or damage.

## Native wire comparison

The private retained Titan traces-002 activity C06 prefix through frame4006
decoded 2,366 batches without errors. Of 244 exact `9248431d:2:50` records,
the generation occurred in frame189 and was 1. All 244 carried the mandatory
retirement field. Fields8 and9 were absent throughout. The records bounding
native action023
were sequence171/frame2684 and sequence172/frame2978, both nonretired with
both vitality fields omitted. Actual R2 at 1796224714.27 and 1796224716.05
spent two rounds (16 to 14) while aimed at visible Vosik. This remained the
opening charge state `[0,1,0]`; the served source projected opening
invincibility until the all-full charge gate. Seeing the model and spending
ammunition supplies no hit or damage credit.

The same Titan C06 stream contained three explicit field9 zeros on the three
Voltage Eaters, F2:56/58/66, with no field8 on any F2. The independent
King of the Mountain upper6 activity stream had 42 F2 records with field8
and 16 with field9. Living `898e3eb8:2:48` reported interior body codes
14 through5 in that interval and later a retired body zero. These controls
verify that the decoder receives sparse native vitality when the client emits
it. The common committed-actor receiver fills only an acknowledged generation
on a sparse delta and preserves the absence of vitality fields.

## Next ordinary observation

After the real all-full gate and its delivered selective-shield-only holder
state, keep the native scene/load, F2 generation, exact bound actor lifetime
and holder publication alongside the C06 rows. Preserve a positive living
shield sample and a subsequent explicit zero on that same live allocation,
bracketed by the real carried original's release/contact witness. If an
unchanged positive shield produces no initial wire delta, a read-only bound
getter sample can discriminate it from an unbound fallback or a section with
no measurable shield. A fresh zero, absent field, retirement or new lifetime
cannot establish depletion. Keep the release/contact witness independent of
the vitality transition so a depleted shield cannot assign impact credit.

No runtime changes or emulator action were made by this audit. The private
evidence was decoded with the repository's `d1-sensor-inspect -client-build
orbis-56578 -variant 2 -history`, filtered by `-key 9248431d -index 50`
and independently by `-native-field 8/9/10`. The normalized executable
SHA-256 is `672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833`.
The frozen Titan prefix and King trace SHA-256 values are
`aba1cb892e4f39f6a1955618ee283ecceafad617a6d12ddb06cd83370e4a49db`
and `41867b671670c276e25230ddd222f77be45fa0ef0d20944e6bcbec8a913e89b9`.

## December 2, 2026 UTC — committed shield receiver

The Foundry adapter now reads the shield directly from the shared committed
F2 batch. An interior field9 value (codes1–14) witnesses the bound Vosik
even when the unchanged body field is omitted. A full endpoint alone
cannot seed that witness. Each sample carries the exact selected-account
admission, resource join, native load epoch, actor generation and sequence.
The receiver requires an explicit nonretired flag and a present field9.
An explicit retirement is a separate event that invalidates a saved
witness for its own lifetime, including when field9 is absent.

The selective gate flag requires the actual written F33:86 include for
Foundry F2:50, F24:73 attached to that filter, and F24:74 withdrawn with a
null filter and no target collection. Staged changes from a failed write
cannot establish that flag. The reducer can open the damage gate from a
later explicit zero on the same living scope after an interior positive
under this gate. Charge ownership, throws, and individual impact credit
remain separately qualified inputs. This bridge supplies the observed
outcome, which the retained Titan captures did not reach.

### 2026-12-02 UTC — solo native shield depletion and body damage

After twelve earned station quarters, the native Titan repeatedly collected SIVA Charges from the rearmed right dispenser and threw them at Vosik. On successive real throws F2:50 field 9 fell through positive values to zero at connection 1 frame 3589. The server advanced to the Foundry damage phase. A subsequent sniper hit reported field 8 value 14 at frame 4303. Ordinary scout fire also produced visible damage numbers, including 2167. A normal Titan death and Square respawn preserved the earned station and shield state. The read-only backup after the first body damage has SHA-256 089ade23113087bd513a5b43d560f112d2cdfa0490cc90790aa94c9d14249520. This trial uses bounded player vitality assistance. The first encounter remains in progress at this point.

### 2026-12-02 UTC — solo retreat threshold and packet correction

After native scout, sniper and Hammer of Sol hits, the living Vosik body reached code 3 at frame 12163 and code 2 at frame 13417, sequence 192. The second packet also carried F12 sequence 640. The original server journal recorded code 3 and missed code 2. The selected-account ingress had already normalized the Orbis packet before the raid decoder tried to normalize it again. Decoding the canonical selected-account sense once admits the missing update. On a separate revision-750 backup, replaying that exact native packet against the original reducer produced a damage receipt at revision 753, the retreat at 754, and the delivered exit at 755 with no pending writes. This earns a continuation at the Foundry retreat. The downstream Nest, Siege Engine and Aksis encounters still require native play.
