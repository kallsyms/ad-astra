# Lair constructor framing audit — 2026-09-20

All44 constructor records emitted in Y frame8843 consume exactly their declared
bits. No production change is indicated. Z changes the stream-start header only;
this audit uses Y's unchanged constructor payloads.

The [normalized consumption receipt](devils-lair-20260918-evidence/lair-y-constructor-consumption.json)
records each key, auth/sense schema, reset/presence flags and actual start/end
offset. Its source is the [Y wire/catalog receipt](devils-lair-20260918-evidence/lair-y-stream-start.json),
with the same custom RPCS3 and
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No live access was performed for this audit.

`tools/decode_bap_schema_bits.py` decoded against clean1.24 ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`,
address delta0x10000, depth12, with array decoding enabled. This is a static
schema-driven decoder, not execution of the game consumer. In a single continuous
stream, each following record was read from the actual decoder offset, **without
seeking to the declared record end**. All44 comparisons pass, followed by the
false record terminator at bit6585 and exactly seven zero padding bits.

| Constructors | Count | Bits each |
|---|---:|---:|
| Global actor filter33:38, auth absent/no sensed schema | 1 | 2 |
| Global soul sequences5:22..29 | 8 | 99 |
| AI objectives3:1/2 | 2 | 228 |
| Squads1:3,5,6,7,9..21 | 17 | 79 |
| Objects4:26/33 and local4:0 | 3 | 3 |
| Actors2:4/8 | 2 | 3 |
| Holders24:30..34 | 5 | 3 |
| Monitors28:35/36 | 2 | 3 |
| Scenario triggers29:49/50 | 2 | 2 |
| Enabled arena trigger29:37 | 1 | 35 |
| Local30:39 | 1 | 2 |

All auth reset bits are true. Records with a sensed schema have exactly one
false sensed-presence bit; records without one have no such trailer. Present
authorities decode fully: neutral sequence clock-1/marker255/empty argument
vector/invalid reference; AI fixed24 zero values and field1 zero; squad authored
AI reference, absent optional fields, mandatory enums0/0; arena trigger enabled
with activation tick0. The receipt retains representative full decoder output
for each of these four schemas.

This rules out the previously encountered scoreboard-style excess trailer for
these44 records. It does not establish gameplay sufficiency of constructor
defaults, actual guard spawning, boss AI routing or final victory/results.
