# 2026-12-01: source-qualified native damage observation

The parent assigned read-only player/ordinary-target observation to distinguish
retained damage from a blocked shot in the independently controlled Wretched
trial. No controller, game state, health, resources or SDK permissions were
changed in this lane. Catalog retained controller ownership throughout.

The first bounded sample pinned process931691/start41753581 and exact current
B/C source F4s, weak entity pairs and full owner/component handles. Both nodes
had definition817c2440/view2072/schema80aac4e7 and two native meter rows. The
sample was taken while the Guardian was dead, before any ordinary respawn.
Idle return to Orbit subsequently retired that scene; the receipt remains
historical and is not a fresh target binding.

The exploratory reader initially used an8-byte stride for scalar808028df.
Actual native getter/type evidence establishes a4-byte stride. Its first8-byte
read spans both valid scalar elements, both1.0; the second exploratory read
crossed the array and is deliberately discarded. The normalized durable receipt
states this correction. No conclusion uses the crossed read. Both40-byte
80802c31 rows were correctly bounded and had secondary fraction1.0 at
`+0x24` (36bytes). An early narrative reading confused hexadecimal0x24 with
decimal24 and said0.0; the actual decoder and normalized machine receipt used
the correct offset. The narrative has been corrected; no old/new secondary
difference is supported.

Installed native getter proof and exact two-meter source definitions now permit
a reusable O_RDONLY observer. It preserves secondary fractions separately and
does not substitute source base100 for HP. Eight instruction mutation controls
reject changed getters; three offline tests cover independent current/secondary
meters, actual player stat selection, and invalid/truncated samples. These
checks ran on epyc2, with no live writes. Three additional source-array mutations
reject invalid counts, meter indices and flags. The target observer also pins
the exact current managed F4 allocation/config and weak entity pair, preventing
an old retained component from being mistaken for the currently bound node.
Fresh-player observation then passed independently on process986516/start41993786:
owner73fb8008/component00facc87, four current/secondary fractions1.0, unmodified
maxima65/85/85/1, dead bitfalse. Fresh B/C observations also passed the complete
managed F4 source/allocation/weak-entity and full damage-component guards, with
current/secondary fractions1.0. These are bounded baseline observations, not
attack attribution or an assistance experiment. The receipt is
`progress_logs/ps4-port/orbis-damage-live-observation.json`.

Durable files:

- `notes/ps4-damage-observation.md`
- `tools/ps4/damage_status_contract.py`
- `tools/ps4/damage_observe.py`
- `tools/ps4/test_damage_observe.py`
- `progress_logs/ps4-port/orbis-damage-status-contract.json.gz`
- `progress_logs/ps4-port/orbis-damage-status-validation.json`
- `progress_logs/ps4-port/roi-wretched-node-damage-preserved.json`
- `progress_logs/ps4-port/orbis-damage-live-observation.json`

Bulk source and the original exploratory raw receipt remain private under
`~/d1-ps4-lab/roi-access-source/health/`. The target observation has no write mode.
No new player-health assistance ran in this lane.

During the fresh exploratory binding read, a copied helper retained its older
output filename and replaced the private original raw JSON. The new complete
snapshot was preserved separately; the historical raw JSON was restored
semantically from its complete earlier displayed tool output, with an explicit
private restoration sidecar. The durable normalized historical receipt was
unchanged throughout. No independently preserved original file-byte hash is
claimed for the restored raw file.

Catalog subsequently requested the named native `set_is_invulnerable` method
as read-only source evidence. Ordinal19 at table`19a6dc0` binds `4f6160`; the
bounded setter toggles byte`+0x30c` bit1 and preserves bit0, then notifies
`2d94f0` for an owned full component handle. The separate durable setter JSON
retains exact code/hash and explicitly leaves consumer/death/resource semantics
unqualified. There was no call, raw flag write or new assist in this lane.
