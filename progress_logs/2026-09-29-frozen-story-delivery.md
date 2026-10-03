# Frozen story publication recovery — September 29, 2026

This checkpoint fixes the generated story projector's early delivery latch. It
is behavioral writer/recovery evidence, not an additional retail payload or
complete encrypted-wire parity result. The prior results payload/header result
remains separately scoped in `2026-09-29-results-deadline-publication.md`.

## Boundary and implementation

The old generated path committed authority and set `storyApplied` before its
write. A failed first or later role batch therefore made the same command ID
return success without sending the pending effects. Historical pre-removal
`69fe05b` instead retried immutable prepared rows; the generated conversion's
latch was a regression.

The activity now retains one ordered delivery plan. Command application and
spawn/activation generations commit once, while successful local transport
receipts advance complete contiguous role batches. Repeated-key stages remain
separate S05 application boundaries inside the existing transport batch. A
partial `io.Copy` error cannot identify which internal frames arrived; the
complete failed batch remains due. Retry keeps its application bytes/context,
while transport encryption consumes a fresh nonce. A canceled caller retains
the original in-flight batch/result channel; a later retry waits for that
result rather than enqueueing an additional copy. A late successful writer
receipt avoids resending the batch.

Receipts identify the exact core pointer and admission generation, not merely
the service token. Old completions cannot acknowledge a same-token replacement.
The writer does not acquire the activity or bubble mutex while acknowledging.
The activity serializes the plan; the session lock protects wire allocation
and the exact owner check. No session lock is held while awaiting the writer.

Validated primary resume and auxiliary `bindStoryWorld` transfer pending
ownership. The new core starts from the pre-effect or last successfully written
baseline for affected keys. Unrelated retained state survives. Common admission
authority is supplied by the shared typed initializer even if no mission
command has populated `MissionAuthority` yet: map absence does not erase the
admitted player. Truly absent local command authority restores its earlier
schema/annotation constructor state. Final initialization hooks/mirrors cannot
override the affected baseline records.

A real successful full reset write is required before pending stages replay.
The baseline reset itself is immutable across failures/cancellation. Legitimate
auxiliary preload can omit local registrations: it publishes normally with no
recovery receipt, and leaves effects pending until owned Current registers the
required local keys. Replacement stages rebase their framing without reapplying
commands. Same mission seed/catalog/account/character/generation is required;
player records are decoded to validate the bound character, and existing shared
strike projection handles room player rows. Authored controller/object-token
state remains inside that validated retained mission lifetime.

## Behavioral checks

`v2/internal/bap/story_delivery_test.go` drives the actual encryption/writer and
successful/error acknowledgement boundary. It covers:

- A failed middle role batch after an earlier successful batch, two repeated-key
  final stages kept in one transport write, no resend of the earlier role,
  unchanged application retry bytes/context, fresh crypto nonce, and one squad
  restart generation.
- Caller cancellation followed by a later successful write, and rejection of an
  old-core batch/completion after a same-token new-core replacement.
- Real lease-issued primary replacement after a failed write: preceding typed
  lifetime, common player, truly absent local sequence and unrelated timer are
  checked in the replacement snapshot. A failed reset cannot authorize effects;
  a successful reset precedes both Playing and Countdown intermediate stages.
- Actual auxiliary role binding/replacement: incomplete Requested preload has
  no final local object and no recovery receipt. Owned Current then allows the
  full baseline reset and pending activation, retaining generation4 rather than
  applying it again as generation5.

The first middle-role test attempt used a Restoration sensor under the Lair
catalog and failed preflight before output. The fixture was corrected to the
independently authored Lair `sq_trash01_hive01`; no production relaxation was
made. Review also caught an invalid test assumption that missing-map common
player meant schema-default authority. The shared admission baseline and test
now preserve its actual admitted identity.

No target capture initializes these behavioral tests. They check ownership,
ordering and state transitions; no preserved full captured payload assertions
were added to the default suite.

## Exact source and scope

Source manifest1216 files:
`f2a127a2c05d0f19a09c98b01cd92ca9f2961cb2b5fa4088d7a48057624822bd`.
The exact remote snapshot is
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity/source-story-frozen-auxiliary-manifest.json`.
Source changes are `story_delivery.go`, `story_projection.go`,
`generated_mission_binding.go`, `story_generation.go`,
`destination_sensors.go`, `selected_account_core.go`, `activity_admission.go`,
`activity.go`, `packets.go`, `server.go`, and `story_delivery_test.go` under
`v2/internal/bap/`.

This is an owned-role local-write receipt guarantee, not a remote protocol ACK
or an all-peer guarantee. Existing strike guest fanout remains best effort and
can swallow per-peer failures. Ordinary concurrent refresh currently locks the
admission/session, not the activity projection; it can still observe committed
final authority before pending intermediate delivery. This is a queued concrete
publication defect, not an accepted pre-removal limitation. Guardian's early
`restorationSent` latch and post-write ship-load action are the next integration
into the same delivery boundary, together with that refresh ordering problem.

All broader static payload/window/framing and native full-baseline acceptance
work remains active. No new emulator run was performed for this checkpoint.

Final exact-source validation passed: full BAP17.872s; affected race16.669s
(including shared Tower/strike/entity paths); staticcheck v0.8.1 with offlineaudit;
and the earlier three-results causal audit0.925s. The results audit retains its
previous payload/header3/3 and outer context/window0/3 scope. All current tracked
and untracked Go sources are gofmt-clean, and `git diff --check` passes.

Compact proof with focused source and exact log hashes:
`captures/ps3/analysis/peer-parity-20260929/frozen-story-delivery-proof.json`.
