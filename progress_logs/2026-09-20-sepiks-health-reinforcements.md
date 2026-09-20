# Sepiks health-driven reinforcement reconstruction

This candidate adds two bounded rounds of four reinforcements to the single
fixed-actor Sepiks policy. It has package and protocol evidence, plus runtime
tests; it has **not been played live**. The original strike's reinforcement
thresholds, counts and overlap are not recovered.

## Body-vitality source

The normalized evidence is
[`sepiks-reinforcements-authored.json`](devils-lair-20260918-evidence/sepiks-reinforcements-authored.json).
AA's primary fixed actor `fe8501fa:2:4` reported field8 values14 through6 while
the two accidentally created bosses were attacked. The nine sanitized rows
retain frame/time/sequence; three exact C06 bodies are also regression fixtures.
The dynamic duplicate has no second fixed-actor sensor, so this stream describes
the authored actor, not a union of both visible health bars. Five unrelated
batches in the inspected subset remain undecoded; they are listed, not skipped
silently in the receipt.

Sepiks entity `80cb9a2d` metadata at55b4 binds class8080276f to config80cb93e2,
interface offset44c and handle809de8c7. The interface adjustment is−60 hex,
locating definition3ec; definition+268 at654 contains the empty hash811c9dc5.
This is the same interface as the live-proven generic getter003b45b0 in
[`2026-09-20-actor-field8-live-binding.md`](2026-09-20-actor-field8-live-binding.md),
with no authored override. It therefore selects the normalized body-vitality
fallback rather than Walker's nonempty override. This is a static binding join,
not a new guest call or NPC memory read.

The quantizer maps raw0→0, raw15→1 and interior rawN→(N−0.5)/14. Policy starts
round1 on a fresh nonzero raw≤10 and round2 on nonzero raw≤6, approximately
0.679 and0.393 representatives. These are explicitly reconstructed thresholds.

## Authored units and routing

Map21 configs93c8/93c9 descriptor3e4+44 resolve leaves80cb93b4/80cb93b5 for
`sq_bossbattle_reinf01` and `sq_bossbattle_reinf02` (family1 indices5/6).
Each leaf's field1c array uses class808014d6, stride28, with rows50/6c. Each
row has three class80801348 candidate arrays at+4/+12/+20, stride16; their
relative entries resolve class80800406 entity definitions. The normalized
receipt preserves both member slots and all three authored variant choices.
The server requests `[1,1]` per squad and lets the client select variants.

Routing uses the existing typed optional fields12/13: `(12,8)` for reinf01 and
`(13,9)` for reinf02, joined to `fa_bossbattle_fallen01a` and
`fa_bossbattle_fallen02a` in
[`2026-09-20-sepiks-ai-routing.json`](2026-09-20-sepiks-ai-routing.json).
Both refer to named `obj_bossbattle_fallen`. Field5 is1 then2 for the two
reconstructed operations. Each effect contains only these two squad authority
deltas, no sensed-state replay, fixed actor, teleport, dropship or timer writes.

## Lifetime and delivery rules

Only completely decoded primary C06 records with the exact actor key, current
Lair epoch, positive increasing sequence and present four-bit field8 enter the
policy. Guard/dead reports advance the watermark without authorizing spawns.
Death discards cached health. A checkpoint resets round state and the actor
sequence for its new lifetime. The reset explicitly writes null: the current
runtime merges JSON into an existing map, so omitting a deleted top-level key
does not remove its previously persisted value.

Round2 additionally requires both preceding squads' witnessed active→clear.
Reuse discards old witnesses while retaining sequence watermarks. State4 is an
independent witness; state3 requires same-report positive filtered count plus
subsequently observed zero before clear2. Constructor/default clears and sparse
3→2 cannot qualify. Boss victory still uses its existing strict squad gate and
does not require surviving adds to die. No elapsed-time callback is introduced.
SQLite outbox failures retain the identical pending command and event dedup;
they do not mint a new round.

## Validation and provenance

Remote RAM build uses current root2fe90feedb5e68441dc6a1a2df697b58dc3a5271 plus
this candidate. Full BAP15.569s, game1.967s and sensor-inspect0.074s passed.
Tests include exact AA health rows, typed authority bit consumption, invalid
ownership/epochs, sparse presence negatives, reuse, death, checkpoint reset,
boss victory with living adds and SQLite failed-delivery replay.

Package extraction used existing `tiger-pkg tag_meta -v d1_ttk -p ps3` on
a7950x's merged package closure. The receipt records source tag SHA256/lengths;
no raw game files are committed. AA used
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The earlier getter proof records its clean ELF and dynamic owner provenance.

For later read-only observation, the built Linux CLI can inspect a copied or
active decrypted trace without printing authentication envelopes:

```sh
d1-sensor-inspect -input decrypted_bap.jsonl -conn 1 \
  -key fe8501fa -variant 2 -index 4 -native-field 8 |
python3 -c 'import json,sys; x=json.load(sys.stdin); print(json.dumps([{"frame":r["frame_order"],"time":r["frame_ts"],"sequence":r["record"]["sequence"],"raw8":r["record"]["native_fields"]["8"]} for r in x["latest"]]))'
```

This reports the last matching stream record, not a cross-checkpoint health
reconstruction. Inspect the CLI failure list separately when coverage matters.
