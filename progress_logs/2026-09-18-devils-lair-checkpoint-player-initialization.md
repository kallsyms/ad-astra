# 2026-09-18 — Checkpoint player initialization

Trial O reached the game retry/Refinery barrier but remained in checkpoint loading.
The final membership load matched the hardware layout and was acknowledged:
O1789 revision27 carries Load4; client1790 acknowledges27. O1792 revision28
keeps Load4 while acknowledging ordinary authority State0; client1793 acknowledges28.
Native client9879 instead reports Extra0 before server9881 changes Load4 to0.
Ordinary State0 and Extra0 are different fields; this evidence does not justify
substituting one for the other.

The scene adapter rejected captured family12/15/17 but never supplied their owned
replacements. Hardware July27 primary9799 and9839 each include all sixteen
`4786c0e0:12:5..20`, common `:15:0`, and inactive timer `:17:2`. Resume9866 repeats
all sixteen player authorities. These records are part of the initialization
barrier, including unassigned slots (existing Guardian client1df358/sensor+15 finding).

The exact native authority prefixes are covered in
`v2/internal/bap/devils_lair_checkpoint_player_test.go`. Source:
`captures/ps3/traffic/20260727-105633/traffic.pcap`, primary connection1,
frames9799/9839/9866. The reset family12 capture includes520bits with sensed state;
the new244-bit authority explicitly omits the sensed-state tail. Reset uses
member byte0, no content ordinal, default core flags5 and level0. The owned slot
retains the selected character key and root4=0; unassigned slots use key0 and
root4=-1. Resume empty authorities exactly match the existing Guardian builder
with member byte1. The228-bit inactive timer also matches exactly.

Generated reset batches append these eighteen resources to the filtered scene,
preserving its header and unrelated records. Common statistics come from this
instance's current persisted game state; identity comes from the selected account
cross-checked against the launch owner. No captured player identity, counters,
level, or sensed state is imported. Source scene validation continues rejecting
all player/common/timer records before the generated supplement.

This is a correction of an initialization omission, not a claim that a fresh
live checkpoint has passed. Trial O client uses manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No client memory operations, controls, or server deployment were performed here.

Resume now waits for this operation's independent C11 ordinal and fresh primary
C06 `4786c0e0:12:5` metadata. Native9860 reports core
`80000002811c9dc5c9`, sequence1, after9839's reset and before9866's resume;
it matches C11 ordinal2. O has no post-reset player C06 at all. Each successful
reset clears the previous sensed core/watermark; C11 unload and cancel invalidate
cached admission. No dead/pre-reset core, fabricated readiness flags or captured
level is used. Extra3 can arrive first: its atomic Load3/resume/retry plan remains
held until both valid inputs exist, and either input order unblocks it.

The resume batch supplies all16 authorities. Its immutable active record is
retained on the pending delivery for the root-owned retry projection hook.
`devilsCheckpointProjectPlayer` changes only the72-bit core and schema-scanned
32-bit level of the owned active record. Native barrier token `1c450a3d`, dynamic
adjustment entries, identity and all other bits remain unchanged. This prevents
retry barrier capture fields from undoing the live admission; the existing live
identity rewrite still owns identity rebasing.

Validation: focused checkpoint tests cover exact native reset/resume authorities,
current owned common counters, all18 reset/all16 resume resources, unchanged
scene headers, source rejection, failed-delivery retry, both C11/C06 orders,
Extra3-before-player deferral, stale/dead pre-reset invalidation, duplicate/sparse
lifecycle behavior, and bitwise preservation of the native barrier token record.

## Same-day ordering correction before live deployment

Preserve the native prefix before waiting: Extra3 at9855 is acknowledged by
Load2/phase0 at9857, then first-player C06 arrives9860, followed by Load3 at9861.
The pure planner now commits that acknowledgement while remaining at step4,
retaining its validated Extra3 and operation counters. Independent player input
then plans only Load3/resume/retry from the current wire revision. There is no
held obsolete membership plan, duplicate scene, or repeated ready acknowledgement.
The session requires fresh player data whenever its pre-plan step is below4,
so coalesced Goal0+Extra3 cannot use an old ready core while emitting a new reset.
Ordinary sparse updates during this wait retain Load2/phase0.
