# Warmind native interruption acceptance — October 4

The final repair candidate passed earned-door retention and unfinished room02
recovery through two actual enemy deaths and ordinary respawns. The final view
shows a live Vandal attacking the recovered player. This is a bounded
infiltration check, not a repeat of the full Warmind mission.

Source manifest `e338af625be199e04e6c70f74e2e74c10126819423360cc0068f4566a1dc89bc`
and server `859858274ded4c2a7b70c351aad81621cf1d7e33d01aedfec3ad0e1af9d5c4f6`
match the adjacent Guardian/Lair final-candidate proofs. See
[proof](proof.json), [source manifest](../source-manifest.json), and
[static validation](../static-validation.json). The client used the existing
[SignOn8443/signed-manifest patch](../../../../../progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json)
with custom RPCS3 and LLVM PPU/SPU.

Three actual primary kills appear at frames 2845, 3059, 3179. First-room squad 11's
native 4→2 at 2685/3062 earned the door, retained at sequence 34. Monitor 49 entered
at 3252; room02a/b were active and unfinished before death.

| Observation | Native frames | Persisted result |
|---|---|---|
| First actual owned death |3418|Revision141: both room02 squads inactive/uncleared despite cleanup state2; earned door retained |
| Ordinary respawn |3569|Revision157: stale state2 remains inactive/uncleared; no reinforcement |
| Fresh re-entry |3713/3715|Revision166: a4/sequence51, b3/sequence28, both active/uncleared |
| Second actual melee death |3759|Revision179: cleanup invalidates both witnesses again; second death counted |
| Second ordinary respawn and re-entry |3920,4039/4041|Revision219: a4/sequence82, b3/sequence42, both active/uncleared; door retained, reinforcement false |

Final stats are **3kills/3 primary/0 precision/2 deaths**, pending effects empty.
The same four NPC owner IDs persisted across ordinary respawn. This recovery
requires fresh native active evidence; it does not recreate enemy identities as
a Lair checkpoint does. The later owner sample was acquired after the second
death, so it does not independently establish life. The final
[recovered view](recovered-live-enemy.png) does. The
[first death view](actual-death.png) independently shows Guardian Down/Vandal
melee and the normal respawn prompt.

[Native decoding](native-decoded.json) came from an independent Python reader of
ELF schema descriptors, including complete combat records and mixed C06 batches,
without the serving Go codecs/classifier. The complete frozen trace had zero
parser failures. [Wire](wire.jsonl) retains 30 selected bodies unchanged while
zeroing routing-token prefixes/context; [manifest](wire-manifest.json) records
hashes and original frame numbers. One-off checks compared compact/full native
results and asserted death/cleanup/fresh-witness state and retained progression.
No permanent implementation-shadow tests were added. Standard combat decoding
can be repeated with an available local ELF:

```sh
python3 tools/audit_combat_checkpoint.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --output .d1/warmind-interruption-audit.json \
  captures/rpcs3/analysis/20261004-review-repairs/warmind-interruption/wire.jsonl
```

[DB evidence](db-evidence.json) contains selected read-only fresh-instance
snapshots/events/awards. The pre-Restart launch snapshot belonged to the old
fixture and was excluded. [Preflight](preflight.json) records the prepared
fixture. [Assistance/ownership](ownership-and-assistance.json) records bounded
player-only vitality and restores: original 65/65/85/85 restored before the first
real death and again after the final visual. Measured travel, actual controller
rifle attacks, ordinary Square respawns and guarded camera aiming were used.
No enemy health, sensors, counters or progression were edited. The second death
is retained honestly; a bounded 60-second player assist enabled the final visual
recovery. Root stopped the owned client/server/helpers and restored the trial
baseline; see the parent acceptance index.
