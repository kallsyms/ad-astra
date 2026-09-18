# 2026-09-18: Sepiks entry dependency review

Bounded review of the generated Lair scene and current guard/boss effects.
No new runtime change, live control, PINE access, or memory write is made.
The review found no additional demonstrated codec/key defect. It does not
establish a complete native Sepiks encounter.

## Door26: exact dormant candidate

The local scene includes `3c3ec728:4:26`, named
`phase05.o_cosmo_strike01_hangar_door01`, with constructor state only. Neither
guards nor boss activation currently supplies object authority to it. If a
live Lair entrance is physically blocked, the narrow analogous candidate is:

```go
scene, err := devilsLairSepiksSceneDefinition()
if err != nil { return nil, err }
def, err := scene.sensorNamed("3c3ec728", "phase05.o_cosmo_strike01_hangar_door01", 4)
if err != nil { return nil, err }
key, err := def.sensorKey()
if err != nil { return nil, err }
if key != (StorySensorKey{Key: 0x3c3ec728, Variant: 4, Index: 26}) {
    return nil, fmt.Errorf("unexpected Lair door binding")
}
record, bits, err := encodeSensorInitial(def, SensorInitialState{
    Object: &ObjectInitialState{
        Generation: 1,
        Enabled: true,
        Arguments: []ObjectInitialArgument{
            {Fields: &ObjectArgumentFields{Field2: 1, Field6: 1}},
        },
    },
})
if err != nil { return nil, err }
record[0] &^= 0x80 // authority delta; preserve the existing constructor
return buildMissionRecordBody(key, record, bits)
```

This returns one414-bit authoritative object record, including absent sensed
state, in a normal S05 body. The nil Source encodes the invalid/empty source
reference. Normal owned effect publication must supply live epoch/clock/token
and persist its command; do not send a reset or captured object senses.

Evidence is [the existing exact door receipt](mission-player-state-20260917-evidence/devils-lair-late-objectives-doors.json):
Lair config80cb93c4 and Blast config80cb8f13 share entity80aad73d and attachment
80ccb1dc. Native Blast door22 restoration9868/11424 has generation1/enabled,
empty source and8080279a fields `[0,0,1,0,0,0,1,0,0]`. Its initial8770 and
checkpoint initial rows include additional sensed fields, which are excluded.
The receipt contains leaf SHA256s and the bounded extraction command.

**This is activation/restore evidence, not proof that field6=1 means open.**
No Walker-victory or door26 authority appears in the partial capture. Therefore
the candidate remains unenabled pending actual blocked-passage evidence and a
scoped experiment. Do not apply it repeatedly or infer its retail trigger.

## Guards, fixed boss and holders

The current guards effect now explicitly populates global filter38 with the
fixed actor4 reference, attaches holder33 to that filter, enables actor4 with
generation1, then demands the four guard vectors. The exact selector/holder
shapes match Guardian native1069/1125; no foreign actor identity is copied.
The boss effect detaches holder33 and demands boss squad3[1]/field5=1 without
reissuing actor generation. These effects carry no NPC sensed motion/kill state.
The populated filter closes the previously documented concrete dependency gap.

Remaining policy limits are unchanged: guard counts `[1,1,1]`, `[1,1,1]`,
`[1,1]`, `[1,1]` are inferred over package-proven member arities. Both AI vectors
are zero annotations; boss combat routing/teleports are not recovered. Holder33
uses asset80aabb15, while shield holders30–32 use80cb9a29 and performance34
uses80cb9a2a. Different assets and names do not prove an additional attach,
detach, toggle, or release ordering, so none is added. Visible boss presence
would not by itself prove invulnerability or its later removal.

The non-Refinery guard policy still requires fresh raw4→raw2 witnesses; the
Refinery raw3/count correction is not automatically generalized to Sepiks.
No native Sepiks reports demonstrate that it needs the same change. Observe
exact squad16–19 and boss3 reports if a live encounter stalls; do not replace
the gate with total kills or default-clear acceptance.

## Provenance and stopping point

Source capture: `captures/ps3/traffic/20260727-105633/traffic.pcap` and Guardian
`captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl`.
Existing schema work uses ELF `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No new extraction or test/runtime implementation was needed. The executable
candidate uses the existing typed object codec; automatic door activation and
further shield/AI changes await evidence rather than broader speculative replay.
