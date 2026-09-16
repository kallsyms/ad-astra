# Researched reward execution — 2026-09-15

Started from `3d463b0`, clean main. Connected the 31 reports from the earlier
web survey to executable server policy, without treating zero-valued package
reward declarations as quantities. Current model and native vendor table layout:
`notes/quest-reward-execution.md`.

## Implementation and RE

Added 15 normal mission XP policies, seven once-only Marks step policies and
nine vendor turn-ins. XP uses historical-guide fallback amounts except Dark
Within, whose capture-backed 3500 remains authoritative. No heroic scaling,
random armor pools or extra Stranger's Rifle grant was inferred.

Vendor request RE used read-only headless Ghidra on `EBOOT.1.24.elf`, checking
PPC disassembly where outlined save helpers confused decompilation. Builder
00473088 takes signed vendor/event/action/sale arguments. Dialog 007fadec uses
sale -1; inventory action 10 at 007e1760 passes its native sale index. Hardware
request examples for Zavala and Shipwright corroborate the decoded fields.

Extracted active investment `0131_4` vendor definitions on a7950x using the
existing tag_meta package reader. The old 808034ae vendor table was not the
active ordering. Root 80a5f24c / 8080193b has 57 entries and matches the wire
indices. Joined each selected quest objective selector to opcode-10 scalar
operands in native event predicates, then joined the event category to native
sales. This produces all nine turn-in bindings. Native Murmur sale is 16;
public API sale position 10 would be wrong. Native sale +0x14 is item level;
category is byte +0x34. Generated policies retain source tag and SHA256.

Transactions enforce current owned quest, class, choice and costs. They replace
the quest, initialize successor objectives, grant items/currency and persist a
once-per-character claim together. The final objective retry survives deletion
of the old step and server reopen. Outbound projection filters retired captured
rows; only a newly applied vendor claim emits a tombstone, after projection.
Repeated tombstones of absent client rows are deliberately avoided.

Marks use inventory currency hash 2534352370 (cap 200), not display token 3510203897.
Sword choices consume their individual manifest costs. Imported completed parent
quests are ineligible for regrant. Store copy includes the new claim table.

## Verification

- Full `go test ./...` and staticcheck passed after the code changes.
- SQLite and PostgreSQL DB suites passed, including all 16 quest reward policies,
  all 9 native vendor tuples, all 15 mission completion policies, duplicate
  handling, reopen persistence, currency cap and rollback/authorization failures.
- BAP test submits Murmur's native 0388 bytes, verifies inventory-before-ack,
  the single tombstone, retry stability, and stored Murmur identity/item level.
- Generator reproduced the checked-in JSON byte-for-byte from its inputs.

Live trial used headless custom RPCS3 `/run/state-audit-bin/rpcs3` in
`d1-tower-pair-1-20260913` on a3950x, controlled via tools/rpcs3ctl.py through
Remote. No game or emulator source edits. ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Isolated server/DB under a dedicated run directory; seeded Titan with final
Dark Below Talk to Eris step 39090 and zero talk objective for a Murmur trial.

Initial setup failures occurred before reward handling: stopped local RPCN
caused Buffalo, then an incorrect capture mount served a stub content manifest
and caused Nightingale. Started the existing RPCN and mounted the existing
server/captures directory with explicit captured content manifest. The next
attempt passed content verification and reached initial display settings.
Further live results are recorded below; the automated tests alone do not prove
that all nine offers are reachable in the current client projection.

## Scope

Mission policies run at the existing authorized completion transaction; this
does not implement fourteen additional full story mission scripts. Counter
awards depend on objective updates reaching persisted quest progress. Vendor
handlers implement the selected package-bound turn-ins, not a general predicate
VM or arbitrary vendor buying. See the current note for remaining uncertainties.

### Live comparison follow-up

The first candidate reached initial display settings, then Porcupine while
saving them, before character selection and any vendor request. A build from
unchanged `3d463b0` against the same DB reached character selection on the next
launch, which skipped the already-saved settings. Because those startup paths
were different, this alone does not establish a reward-code regression. Retried
the final candidate using the now-initialized state for a comparable check.

The final mission policy also preserves non-XP progression grants supplied by
the authorized completion event; only slots 3/5 are replaced by catalog XP.
Additional SQLite/PostgreSQL checks verified this and the imported-completed
quest rejection. Full Go tests and staticcheck passed again after final changes.

The final candidate also reached character selection with the same initialized
DB and client. The earlier Porcupine did not recur on the equivalent startup
path. This bounds the failure to the initial-settings trial; it does not prove
the cause of that separate failure. No reward requests had been sent then.

Final candidate reached orbit and the quest menu rendered the seeded Dark Below
step 10, Talk to Eris, alongside the existing Titan quests. The character was
level 2 / Light 8. The timing-only Tower menu script missed at roughly 15 FPS;
manual controller correction selected Tower and started the launch.

The Tower attempt ended in Baboon before entering the world. No native vendor
reward request was sent and no reward claim was persisted. Therefore the live
trial validates startup/orbit/quest display only, not Eris offer visibility or
redemption. The native request-to-inventory path is verified by automated tests,
and all nine turn-ins remain to be demonstrated through the actual vendor UI.
The cause of this Tower admission failure was not established in this reward
change; no client workaround or unrelated network changes were committed.

Cleanup: stopped the tracked emulator, isolated D1 server and ephemeral test
PostgreSQL container. Restored the exact RPCS3 config backup and verified it with
cmp. Stopped local RPCN, which had been stopped before this trial. PINE reports
RPCS3 not running; the trial DB confirms zero quest reward claims. Temporary
logs/DB/package extracts remain ignored; no game binaries or credentials added.
