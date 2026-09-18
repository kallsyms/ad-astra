# 2026-09-18 kill incident / NPC owner matching audit

No victim-to-NPC-owner mapping was established, so no target exclusion helper
was added. This was a bounded read-only analysis of saved N2 packets and target
snapshots, without live memory inspection or controls.

The strict incident envelope exposes event tags and an opaque payload. The
combat classifier proves the owned attacker at payload bits35..98, not a victim
identity. All43 sampled kill reports decode attacker200000000ef35ec8 there.
The late target snapshot contains33 owner IDs validated by the existing target
helper's entity/resource checks, but those rows can include corpses.

No target owner ID appears in any of the43 payloads as a32-bit value at any bit
alignment, in either byte order. Additional simple signed32-bias and plus-one
candidates also produce zero matches. These are deliberately bounded pattern
checks, not a claim that those encodings describe a victim field.

Three owner-confirmed kill associations have no direct owner-ID match:

| N2 kill ordinal | Frame | Confirmed victim owner |
| --- | ---: | ---: |
| 11 | 6021 | 2046526039 |
| 18 | 10176 | 486244952 |
| 42 | 14882 | 1023115841 |

Kill42 at1789728861.1682994 has a204-byte payload and precision tags1948/3053.
The target's entity address602c9450, row index241, definition80cd0142 and private
scene85639451 also do not appear as big-endian32-bit values at any bit alignment.
The known corpse owner1425768923 is included in the33-owner negative comparison.

Native capture and the existing combat decoding do not provide a contemporaneous
NPC entity-owner mapping for these live targets. A distinct network victim
identity, compressed field, or translation may exist; absence of these simple
patterns does not disprove that. Do not infer killed-target exclusion from the
serial, attacker key, victim-class tag, aim target, or proximity alone.

[Compact receipt](mission-player-state-20260917-evidence/warmind-kill-victim-identity-negative.json)
retains the33 owner IDs, all43 frame/serial/payload-hash receipts, and the three
exact decoded incident payloads without transport/authentication envelopes.
No further identity translation or broad static search was attempted.
