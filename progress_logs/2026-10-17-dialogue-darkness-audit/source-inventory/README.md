# Source inventory: dialogue and Darkness audit

This is a static binding inventory for the 62 previously verified scenario
catalogs: 53 gameplay kinds, four separate Taken strike catalogs, and five
world catalogs. It supports the activity workers' dialogue and Darkness Zone
reviews. It does not establish an original cue denominator, cue scheduling,
audible playback, or Darkness Zone predicates.

The existing source cache supplied all 1,369 declared scenario states and the
placed bindings parsed for the selected families. No new package extraction,
server, emulator, or native trial was run for this inventory. Crota and the six
standalone cinematic policies are outside this source cohort. A cinematic
family6 resource inside these 62 scenarios is still included.

| Retained metadata | Unique resources per catalog |
| --- | ---: |
| F5 sequence, authority `808029a1` | 21,058 |
| F6 cinematic, authority `8080254d` | 21 |
| F12 player | 1,872 |
| F16 lifetime/phase, authority `808008a3` | 62 |
| F17 timer | 938 |
| F28 occupancy | 5,313 |
| F29 player trigger | 2,604 |
| F30 trigger group | 134 |
| F32 player objective | 1,421 |
| F34 hard wipe, authority `808004a4` | 62 |
| F40 performance, inventory only | 163 |

There are 33,648 unique catalog/resource/name/schema identities and 119,880
scene occurrences. Counts include shared resources, authored alternatives,
private copies, incoming/outgoing objective sequences, music, and effects.
The lexical filters find 653 dialogue-named candidates (643 F5 sequences and
10 F29 triggers), 980 music-named
candidates, and 699 respawn/darkness/checkpoint-named candidates across the
selected wire families. These counts overlap and are not counts of dialogue
lines or missing features. Many `respawn_timer` names concern ambient actors.

## Files and identity

- [activities.json](activities.json) has one row per catalog, source scenario
  hash, family counts, concise named candidates, and explicit limits. The
  `ordered_cue_groups` field is empty because activity workers own transcript,
  current implementation, and timing review.
- [binding-inventory.json.gz](binding-inventory.json.gz) is a JSON array. Each
  row identifies `catalog`, `scenario`, `key`, `family`, `index`, `name`, and
  exact schema pair. `scopes` preserves map bubble, state index, source public
  flag, resource groups, global placement, and normalized catalog retention.
  `binding_definitions` preserves source object/config tags and SHA256,
  descriptor/component offset, class, placed tag, and placement phase identity.
  Each scope's `binding_definition_indices` selects the definitions that were
  actually present in that source state; a definition from another scope does
  not apply automatically.
- [declared-inventory.json.gz](declared-inventory.json.gz) retains 15,671
  catalog/object/slot identities for declared families55/58/60, with scopes.
  A named phase, volume, or bubble reference is not a registered wire controller.
- [missing-sequence-dependencies.json](missing-sequence-dependencies.json)
  maps 1,145 non-null F5 target references to affected catalogs. None of those
  target tags is in the prior verified cohort. This is a bounded-cache gap,
  not evidence that the installed asset is absent.
- [null-sequence-references.json](null-sequence-references.json) records the
  `ffffffff` null reference separately, present in 61 catalogs. `00000000` and
  `811c9dc5` do not occur in the extracted F5 resource fields. A null incoming
  sequence with duration0 is not a missing audio resource.
- [source-summary.json](source-summary.json), [provenance.json](provenance.json),
  and [validation.json](validation.json) retain counts, input/output hashes,
  source receipts, exact schema pairs, and accounting checks.

An F5 `sequence_definition` is decoded only for confirmed component `808026b9`.
Its offsets are relative to the component base, not the start of the config
file: resource word at `+0x44`, duration float at `+0x48`, and mode byte at
`+0x54`. `resource_word` preserves the exact word; `reference_state` separates
`null_sentinel`, `available_in_verified_cohort`, and
`tag_reference_outside_verified_cohort`. The historical `resource_tag` field
also preserves the word, so consumers must check `reference_state` before
treating it as a dependency.
The field meanings come from the retained
[sequence consumer audit](../../2026-09-17-sequence-clock-consumer.md).
Duration and mode do not establish a trigger, producer, queue priority,
interruption policy, original subtitle text, or audio content. Sequence Source
and argument binding graphs are not closed by this inventory.

For example, Coming War `1702136e:5:0`,
`phm_dks_990_020_dialogue_sequence`, binds config `812a767c` at component
base `0x194`, resource `812a7693`, duration about5.457 seconds, mode0.
Those are qualified source fields; the resource dependency and playback
schedule remain unresolved here.

## Using the inventory

Filter by exact catalog first; ordinary/Taken catalogs remain distinct. Then
join registry/family/index and the appropriate scene scope. Do not let a
positive observation in one node, variant, state, or private area establish
activation elsewhere. `retained_in_selected_catalog` measures metadata
retention only. A public-group catalog entry does not prove admission, and
resource-group1 in a private scene can belong to the primary mission.

```python
import gzip
import json

with gzip.open("binding-inventory.json.gz", "rt") as handle:
    rows = json.load(handle)
coming_war_dialogue = [
    row for row in rows
    if row["catalog"] == "coming-war"
    and row["family"] == 5
    and row["key"] == "1702136e"
]
```

Shrine `917e8c7e`, Fist `da7309d3`, Siege `ef78ad7a`, and Wakening `995fbd7f`
contain dialogue-named global sequence candidates retained in at least one
normalized scene. Their names use `seq_dialog_` or `seq_bonzo_dialog_`; a
`seq_d_`-only search misses them. Enemy, Last Rites, and Dread Patrol have no
dialogue-named result under this lexical rule in the source roster, which
does not establish silence or absence of another producer.

F34 publication, F16 phase/lifetime, player respawn eligibility, server wipe
countdown, checkpoint restoration, and Darkness Zone presentation remain
separate mechanisms. The package variable `minimum_seconds_to_respawn_darkness`
(`11fec628`) supplies a delay; it does not identify zone entry. Named
checkpoint/darkness phases or volumes are follow-up candidates until an
expression, pattern, or native consumer establishes the predicate. No such
original predicate graph was recovered in this inventory.

## Provenance and checks

The source cohort is the previously verified 55,630-tag cache documented by
[source-verification.json](../../2026-10-17-population-rollout/shared/source-verification.json).
Its signed manifest SHA256 is
`71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`.
All 62 staged normalized catalog hashes still matched the workspace at
completion. Raw tags, the full source receipt, and repeated raw metadata remain
outside tracked output; exact source/config hashes and scene scopes are retained
in the compact metadata.

[extract_inventory.py](extract_inventory.py) reads the existing source with
the recorded package helpers;
[compact_inventory.py](compact_inventory.py) coalesces repeated bindings without
dropping scene scopes. [validate_inventory.py](validate_inventory.py) checks
catalog coverage, nonempty bindings, per-family/per-activity scene accounting,
retention joins, F5 offsets, and exact null/unresolved dependency catalog sets.
Compressed-byte and decompressed-JSON hashes are both recorded because gzip
headers may change when the inventory is regenerated. These are metadata
checks, not playback or gameplay validation.

Focused follow-up is to join the activity workers' intended cue anchors and
actual serving emissions to these exact bindings, then inspect only the
necessary missing sequence targets or predicate dependencies. Shared protocol
semantics and current implementation conclusions belong to the protocol review;
no new sequence or Darkness behavior is implemented here.
