# Refinery state4 is independent of the filtered count — 2026-09-20

Trial X (server4b36fed) stalled in stage3a after 52 owned kills/4 primary/0
deaths. Parent confirmed the remaining Fallen cleared and only hive02 lacked
an accepted witness; no mission-state or NPC write was used. The lossless source
trace is the run's `live-x.jsonl` (subsequently gzip archived). The small durable
fixture is `v2/internal/game/testdata/devils_lair_x_hive02.json`, containing
changed reports, exact C06 bodies and activation metadata. Provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

## Actual ordering

Hive02 is `4c63792c:1:47`. S05 activation3178 at1789904366.5660992 precedes
all the following admitted primary reports:

| Frame | Sequence | Raw state7 | Other change |
|---|---:|---:|---|
|3212|3|1|field4=3|
|3234|12|3|no count|
|3237|14|3|field8=1|
|3242|15|4|no count|
|3263|24|4|field4=1|
|3320|39|2|field4=127|

**No hive02 report contains field3**, including its pre-activation reports.
The adapter does not invent a missing count. This is not an out-of-stage,
stale-epoch or missing-demand case. Only an old public conn2/frame300 batch
failed decoding (`too many sensed records`), before Refinery initialization.

Hardware July27 (capture `captures/ps3/traffic/20260727-105633/traffic.pcap`)
uses the same hive02 activation6192. Its field3 first becomes1 at6237/seq26,
state3 at6244/33, state4 at6266/37, counts2/3 at6267/38 and6284/42, and
count0/state2 at6522/79. X differs in never observing that reference-filtered
population, not in lacking the raw4 activity/clear lifecycle.

## Concrete native producer

Read-only disassembly of clean update ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`
(local `ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf`). No patch, memory read or
live control was needed.

- `20d668` enumerates squad members with mask0xf. `21c20c` accepts an actor
  if its auxiliary record is absent, its squad reference is invalid, or
  auxiliary+124 equals resolved squad+1d4. The latter comes from the authored
  AI-objective reference. Count is stored at+114, sensed buffer+0c/field3.
  This repeats the reference proof in
  `2026-09-18-squad-sensed-count-reference-filter.md`; it is not total members
  or a vitality predicate. `memberCount` remains a compatibility event name.
- Updater **245640** enumerates actual squad actor handles. After entity check
  `245778` and actor halfword bit0 check `245784..90`, it considers the signed
  actor byte+21d2 unless actor+2158 bit0 excludes it (`245794..b4`). The maximum
  starts0. `245828..86c` sets squad flag04 when the maximum reaches10, retaining
  an existing04 while maximum>=5. Flag08 is set for maximum>=4 at245874..80.
- `20d700..75c` projects flag04 to logical3/**wire4**, flag08 to logical2/wire3,
  then the latched flag02 to logical1/wire2. Constructor2453c0 clears flags.
  Thus fresh4 requires a stronger actual-actor activity value independently
  of field3's reference equality. The exact symbolic name of actor+21d2 is
  unresolved; do not label it health or claim a universal retail combat enum.
- Field8 is squad flag01 copied at20d708/718. Its semantic name is unresolved.
- Field4 is a float, not an integer count:20d704/710 copies squad+1d0 to sensed
  +10. Updater initializes it to2040 at2456a4. Otherwise137618 calculates the
  minimum Euclidean distance between supplied actor positions and positions
  at registry-record+80 (1376d0..7734);245914/245a80 store the bounded result.
  Raw field4=127 is therefore not proof of an empty squad.

## Narrow correction and validation

For Refinery, a fresh in-stage raw4 now establishes a witness independently
of field3; a newer raw2 completes it. The alternate raw3 witness still requires
same-report positive field3 and a later explicit zero. A later3 cannot downgrade
an already established4 witness. Stage reuse, scene epochs, stale sequences,
invalid input, death/late-dead reports and checkpoint resets keep their guards.
No total-kill thresholds, timers, fabricated counts or live bypasses are added.
This matches the already used native4->2 policy for the other mission groups.
G's rejected startup contained sparse3->2, not4; its negative fixture remains
unchanged. Historical J tests that conservatively required count for fresh4
now test the still-required raw3 safeguards. The production event name is not
mass-renamed.

Remote isolated RAM validation on current root source:
- New exact-X regression failed before the script change at3242/seq15:
  `X native state4 without field3 failed to witness activity` (0.093s).
- `go test -p 2 -ldflags=-s ./v2/internal/game ./v2/internal/bap -run
  TestDevilsLair -count=1 -timeout 60s`: PASS game0.440s, BAP0.266s.
- Exact raw C06 batches decode to fixture fields with no fabricated count;
  SQLite reopen/event dedup preserves the4 witness and advances once at39.
  Scope tests exercise stale/wrongscene/epoch, pre-stage, default-clear,
  death/late-dead, checkpoint and non-downgrade. G/F/hardware/J tests still pass.

Live confirmation requires a fresh run; X was preserved/stopped by the parent.

Root integration:8e4a393. Full BAP/game suites passed15.816s/1.421s. Y clean trial installed binary SHA2564d5117e0ee589328d5ba1ff3061edc29beb357f7c0af475b330df6237bd98563 built from root source8e4a393, including results-drain971899d and Lair-global78d43d4. Held Sepiks routing candidate remains excluded. X was stopped without forced progression; its DB and wire evidence remain preserved.
