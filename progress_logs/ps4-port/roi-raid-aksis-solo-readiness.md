# 2026-12-02 — Solo Aksis cannon lockout and serving boundary

The CUSA00219 01.33 package confirms the native 30-second Charge Lockout.
Arc, Solar and Void carry definitions all route release to entity `8179e804`.
Its component `8179e8ca` selects pattern `8179ea72`, which attaches child
`817a9bb0` with effect `817a9bb2`. The native carrier-clear setter resolves
the previous carrier and applies the configured release entity to it at
`00661b9a`. The installed effect uses the same constant lifetime expression
as the source-proven Siege exhaustion, with a float4 of `30` in this case.
The effect identifier is `4d0ea064`. The held SIVA child also provides that
identifier through a different component, `817ec398`, with a constant `−1`
lifetime. [Source and native checks](roi-raid-aksis-lockout-source.json) ·
[Lifetime field join](roi-raid-siege-source.json.gz)

The common charge carry definition `817ec384` has an AND group at definition
`+0x130`. Both entries are inverted attached-effect predicates. The first
requires the candidate Guardian to lack `b2cbc023`, present on the held
cannon child. The second requires the Guardian to lack `4d0ea064`, present
on the cannon release and held SIVA children. Native Carry inherits
`003c5550` for eligibility, and normal selected interaction queries pass
flags 0. That method forwards the candidate and source group to `00117770`.
The dispatcher inverts operation 1, and group mode 0 fails at the first false
result. Thus absence of the exact release component is one diagnostic about
the candidate, and neither a raw identifier nor a missing sample proves
an accepted pickup.

The read-only Current 72 observer now reports `guardian_cannon_lockout` only
for original effect `817a9bb2` on the sampled Guardian's exact current
allocation. Earlier scenes retain their existing fields. The observer
requires build 56578, the same process start, active trace, Current and player.
No observer data enters the serving path.
[Observer](../../tools/ps4/roi_siva_carry_observe.py)

## First live boundary to capture

1. Record a Captain terminal and the new elemental cannon allocation. While
   the Titan has that exact cannon, preserve a coherent sample and the
   controller's charged R2 input through the matching Servitor's terminal.
   Keep the element-specific projectile samples, original C12, and the
   current actor's F2 live and retired feedback.
2. After releasing the cannon, bracket the exact Guardian lockout attachment.
   Record a later accepted pickup through a direct carrier relation on the
   original charge allocation. Separately preserve the active vent's F4
   generation and positive bound feedback before the attempt to throw.
3. Preserve the original charge reference through R2 and a visible vent
   hit, then the target's same-life F4 death and independent charge
   consumption. A grounded miss is a useful control. An expired or
   momentarily unenumerated allocation can otherwise look consumed.

The indexed Titan Phase 1 footage describes a native pickup/drop technique.
Its exact execution and the conditions that prevent or remove the attachment
remain unqualified in this build. The server currently sets its own
30-second deadline on every accepted cannon release. A native route that
produces no lockout effect would still need an evidenced serving path.
[First-person Titan description](https://www.youtube.com/watch?v=nBo67Rvukz8)

## Serving reachability

The private raid adapter can retain current Captain and Servitor C12/F2
terminal evidence and round-qualified F4 vent feedback. The retained C12
attack carries applied type and compact tags. It does not carry a trusted
weapon allocation or charged-hit join. The only production
`roi.pickup.created/taken/released` bridge serves the Siege parts.
No Aksis producer reaches `roi.containment.node` or `roi.charge.impact`.
Both impact consumers currently expect the charge in the player's held
slot, so a serving bridge must retain the released allocation through its
flight. Physically valid play alone cannot advance past that missing
bridge. The selected vent feedback and configured solo empowerment do not
supply any of those missing receipts.
[Actor input](../../v2/internal/bap/roi_raid_aksis_input.go) ·
[Vent input](../../v2/internal/bap/roi_raid_aksis_vent_input.go) ·
[Raid policy](../../v2/internal/game/scripts/roi_raid.js)

## Reproduction and validation

On the private epyc2 analysis host, pass the normalized build 56578 image
and the existing Aksis carry, release pattern and release child extracts
to the source check. No package input is included in the output.

```sh
uv run --offline --with capstone -- python3 tools/ps4/roi_raid_aksis_lockout_contract.py \
  --native-image PRIVATE_56578_ELF --tags AKSIS_TAGS --tags RAID_TAGS \
  --tags RELEASE_PATTERN_TAGS --tags RELEASE_CHILD_TAGS \
  --output /private/roi-raid-aksis-lockout-source.json \
  --validation /private/lockout-validation.json
```

Five mutation controls rejected changes to duration, predicate mode, predicate
polarity, predicate identifier and inherited eligibility method. The 11
observer tests passed, including the shared identifier, replaced owner and
wrong component view controls. The source and observer tests ran offline.
