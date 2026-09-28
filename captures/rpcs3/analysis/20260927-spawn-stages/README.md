# Generated population acceptance — September 27

The staged-publication candidate passed bounded dynamic spawning checks on the
owned a3950x custom RPCS3 instance (PPU/SPU LLVM, Vulkan). No full mission pass is
claimed. The [current mechanism](../../../../notes/enemy-spawning.md) separates
native findings, observed behavior and unresolved details; the
[trial log](../../../../progress_logs/2026-09-27-spawn-stages-gameplay.md) records setup and assists.

## Evidence

| Boundary | Evidence |
| --- | --- |
| Ordinary non-carrier control | `ordinary-vandal-before.png`, `ordinary-vandal-after.png`; C12 kill frame 2581 |
| First carrier allocation | `first-drop-native-summary.json`: coherent generation/demand, phase 3, members 0→4, phase 5→0; 24.947 Hz, median 12.607 ms reads, no rejected samples |
| First drop rendered and fought | `first-drop-ground-enemies.png`, `first-drop-dreg-before.png`, `first-drop-dreg-killed.png`: owned Dreg 1526432593, ammo 25→14, collapse/+55, kill frame 10441 |
| Sensed feedback | `divide-sense-milestones.json`: actor 5 and 11 independent path/passenger acknowledgments; squad 14 field 3 changes 4→3 at 10444 after the deliberate kill |
| Second carrier | `divide-squads-before-kill.json`: distinct current squad 15 has two members, 16 has three; `second-drop-aim-identity.json` binds aimed owner 2096857956 to squad 16; `second-drop-ground-enemies.png` shows attackers |
| Actual publication boundaries | `wire-stage-neighborhoods.json`: first effect frames 9295 (objective/route), 9296 (cohort/demand); second effect 9872 (actor 11 and squads 15/16), plus unload/departure neighborhoods |
| Harness and cleanup | `observer-preflight.json`, `carrier_watch.py`, `stages-vitality-restored.json`, `acceptance.json`, `final-artifact-hashes.json` |

The compact wire index retains full small effect messages and all message boundary
headers/hashes. Repeated full refresh bodies remain in the hashed remote decoded
report and raw trace. It is an evidence index, not a normalized parity oracle.
The C06 index retains complete selected records; all 3,748 inspected sense batches
decoded without failures. Native member identity alone does not establish life:
rendered attacks substantiate it. An earlier transient sensed 4→3→4 is not credited
as a kill. The weapon verifier's `usability_verified:false` is its scoped contract;
independent controller fire supplied visual usability proof.

The observer followed storage through stable handles on each coherent read,
with three storage epochs and double identity checks. It ended when the carrier
lifetime retired. Its samples do not prove every transient instruction, reservation
or slot-filter result. Both actor and squad initial_pending flags were false before
trigger 29. The original pre-carrier observer was deliberately renewed before
activation to retain sufficient wait budget; both raw logs are preserved.

## Provenance and reproducibility

Production source manifest:
`0542c6ddb2b00fed1474dfc77ea9ef197ae4f316a7cbfe9a253b04e4fcab7b5c`.
Linux binary:
`ecb17303564aa5f34dae9666f1b1cd31d0e3dbe15050f8107bde901204b29ecc`.
Raw trace:
`e6cc2dc973678d4556eec0175970687c2ea2e22eb002584bb74e6287ac96681c`.
ELF patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Remote base is `a3950x:/home/nickgregory/d1-generated-acceptance-20260926`:

- Exact source: `check-mission-stages`; source manifest/archive names are in the trial log.
- Candidate binary, full observer output, all sense history and analysis scripts:
  `spawn-stages-20260927/`.
- Authoritative full trace: `server/spawn-stages-20260927-traces/decrypted_bap.jsonl`.
- Disposable earned state: `server/spawn-stages-20260927.sqlite`. Immutable
  `server/fresh-created-before-intro.sqlite` remains unchanged.
- Supervisor routes, write journals, driver conversation and screenshots:
  `spawn-stages-20260927/local-supervisor-evidence/`. Earlier full opening and
  connector screenshots are also in the run's `early-route/` and `to-divide/`.
- Player assist journals: `client2/shots/stages-vitality-{baseline,restored}.json`
  and `stages-vitality-{1,2,3,4}.jsonl`.

Read-only trace decoding can be reproduced from the exact checkout:

```sh
go run ./v2/cmd/d1-sensor-inspect \
  -input ../server/spawn-stages-20260927-traces/decrypted_bap.jsonl \
  -conn 1 -key 9243dffb -history
python3 ../spawn-stages-20260927/compact_senses.py
python3 ../spawn-stages-20260927/final_evidence.py
```

Generated-state serving used an empty working directory and explicit binary,
certificate and state mounts. No capture input/mount or manifest override was
present. The trial used a disposable copy of the actual-created female Awoken
Titan's pre-intro backup, not a presumed persistent in-memory checkpoint.
Known guarded travel, bounded 100× player vitality/refresh assistance and camera
aim assistance were disclosed; attacks and triggers used ordinary controller
input. No enemy health, objective, completion or mission sensor writes occurred.
Original vitality limits, binary/start script and unchanged client config were
restored; owned runtime containers and helpers are stopped. No commit or push.
