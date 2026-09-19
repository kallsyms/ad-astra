# 2026-09-18: N checkpoint authority is sparse across phases

N reached withdrawal/S18, then failed at23:56:18.173 UTC with
`checkpoint rejoin lacks purge or matching request`. Compact exact primary
C15 payloads are in
`v2/internal/bap/testdata/devils_lair_n_checkpoint_authority.json`.

|Frame|Timestamp|Present authority fields|
|---|---:|---|
|1094|1789775777.8741865|C20 release|
|1095|1789775777.8760557|C19 purge|
|1097|1789775778.1697521|Requested152/hash3b7ef6f6, Flags4, State2, Extra2+Goal2; both operation counters2147487639|
|1098–1100|1789775778.171894–1789775778.171999|Ownership withdrawal, membership acknowledgement, S18|
|1101|1789775778.1720445|Empty Current + Goal3 counter2147487639; Requested, Flags and State absent|

The previous planner tested only frame1101 for rejoin prerequisites. Its absent
fields mean retain the values in1097; no contradictory reference or missing
actual purge was observed. The same packet-local assumption existed in the
later Goal0/current-ready guard. The source schemas already encode these
fields with independent presence bits.

The planner now accumulates only fields actually reported during this begun
checkpoint operation. It never initializes this view from admission/wire
state, and ordinary in-flight authority before the first admitted Extra/Goal
counter cannot populate it. Counters, scene/epoch and member generation remain
validated; changed generation or operation counter and nonempty foreign
references reject the whole pure plan. Typed-codec cloning prevents shared
pointers/slices between incoming reports, prior state and the proposed state.
A newly armed checkpoint starts with an empty view.

Rejoin and current-ready checks use that view. An incomplete valid sparse
report waits for remaining fields; it cannot acquire ownership or resume the
game early. Phase fields are retained too, so Goal0 followed by its missing
Current/Requested/State works. Goal0+Extra3 can complete ready and resume in
one plan once every ready prerequisite is present. Extra4 cannot replace the
required Extra3 transition. Unobserved arbitrary future starts remain rejected.

Stage acknowledgements serialize the validated accumulated view. Merely
echoing N1101 would leave the outbound wire cache's Requested stale, because
the earlier withdrawal acknowledgement did not carry1097's Requested/Flags.
The test feeds the generated membership rows through the actual wire observer
and verifies empty Current, Requested152 and member generation4. Ordinary
unrelated sparse acknowledgements remain sparse.

Regression coverage includes exact N, duplicates, Goal3 before its required
reference/state fields, four permutations of later sparse ready fields
(including Goal0+Extra3 first and State5 last), pure-plan alias isolation,
foreign refs/generation/counter/epoch rejection, fresh-operation isolation and
full later Extra4→Extra0 completion. L and hardware fixtures are unchanged.
The synthetic continuation of M's test now explicitly translates hardware
member generation18 to M's observed4, just as it already translated scene and
operation counters; mixing those generations is correctly rejected.

N disconnected before completed recovery, so this is not live checkpoint proof.
Client manifest:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No emulator/server controls or memory writes were performed.
