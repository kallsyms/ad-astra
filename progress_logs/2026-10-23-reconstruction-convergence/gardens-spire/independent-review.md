# Independent Spire pilot review — October 23

Disposition: **accept the evidence correction; defer the proposed production
choreography.** The omitted transports are a real retail gap. Their complete
unload/departure recovery contract is not established. This review changed no
implementation or tests and used no build, Ghidra or RPCS3 lane.

I read all 24 S05 and 359 C06 pilot records, the six source tasks, current Spire
policy, and the passenger/generation/publication/recovery helpers at
`321cf163fb99358d50f82d9c91bd3ecb969d6843`. Seventeen reviewed source/helper/test
files were compared byte-for-byte with that commit. Findings below independently
support the author's now-deferred [proposal](pilot-proposal.md).

The supported correction is narrow. Ordinary node 197, scene 224/map 28,
registry `f305afe6` has these exact joins:

| Pilot / zero-demand parent F1 | Arrival→exit F56 / source tags | Attached passenger F1 / demand |
| --- | --- | --- |
|32 /31|117→118 /`80d00704`→`80d00705`|16 `sq_lastline_top_a` /`[1]`|
|36 /35|119→120 /`80d00706`→`80d00707`|29 `sq_boss_wave_a` /`[3,1]`|
|34 /33|121→122 /`80d00708`→`80d00709`|30 `sq_boss_wave_b` /`[3,1]`|

All three explicit attachments use passenger generation 1 and passenger F1
generation 0. The [full scan](pilot-authority-rescan.json) has eight authority
records per pilot. I independently recounted **12→24**, correcting the early
14→24 milestone arithmetic: the old
[transport review](../../2026-10-23-mission-second-pass/gardens-spire/transport-review.json)
contains cold/start/arrival-route/retire for each pilot. Its 12 decoded rows agree
with the complete scan after removing only six added `source_task` annotations.
The newly retained attachment/departure/arrival-zero/exit-zero rows supply the
positive joins previously missed by that filter. Pilot 32 does not carry F1:12
`sq_bridge_b_a`; none of this resolves later fixed bridge-B release.

Concrete approval blockers and limits:

1. **Field 6 is not a recovered completion predicate.** The complete C06 streams
   have contiguous per-pilot sequences 1..131, 1..128, 1..100. Field 6 is present in
   every row; it is 1 in each cold, unseeded seq 1 and throughout arrival and exit.
   Each actual cohort ACK (fields 5=1/7=1) coincides with 2 at
   58516/seq61,60129/seq59,60518/seq32; returns to 1 occur at
   58545/seq66,60140/seq62,60527/seq35. Those observations support chronology,
   not a durable unload/getter or task-completion meaning. Requiring observed 2
   then 1 stalls a transport if 2 is unavailable after observation loss; accepting
   reconnect-first1 admits a value also present before allocation. Fields 5/7 are
   explicit only at the ACK and later generation 2 reset. This capture contains
   no missing-sequence, reconnect or repeated-wipe example proving recovery.
   Neither omission nor a default may manufacture that transition.
2. **Ordered S05 applications are not separate successful writes.**
   `mission_publication_stages.go` gives repeated keys distinct application
   boundaries inside one batch. `story_delivery_test.go` explicitly provides no
   per-frame partial-write receipt. Frozen bytes and equal command revisions
   protect particular retries; they do not prove which client task applications
   occurred or preserve an acknowledged runtime cursor on a replacement client.
   No Spire candidate-specific writer/replacement result exists.
3. **The proposed staged first start also has a concrete receipt hazard.**
   [The snapshot collector](../../../v2/internal/bap/sensor_publication_snapshot.go)
   keeps the last same-key row (line35).
   [Actor publication](../../../v2/internal/bap/guardian_command_state.go)
   omits generation on an ordinary route update (line217). Thus start G1/commands
   followed by its sparse route in one successful batch leaves only the route
   row for passenger qualification.
   [passengerWrittenActor](../../../v2/internal/bap/passenger_squad_identity.go)
   can inherit its omitted generation only from a prior successful receipt
   (lines278–282), not the earlier start in that batch. With no prior G1 receipt,
   it cannot establish the new published pilot life. This is a source-derived,
   **untested candidate case**, not a demonstrated serving failure. Resolve it
   through actual writer output before relying on the proposed staging.
4. **Existing allocation proof is useful but narrower.**
   `qualifyPassengerSquadBatch` requires the owned current primary/readiness,
   scene/epoch/join/occurrence/mission seed, successful exact authority, fresh
   generation-qualified C06 and matching passenger generation/ACK. Retained
   allocation plus a newly written receiver initializer can rebind a living F1;
   it does not recover field 6 phase or a command cursor. `publishedPassengerPilot`
   proves enabled/generation/passenger vector, not route/command application.
   Further, Spire's `Unknown75=3` has **not** been independently decoded here.
   That existing helper prerequisite must not be imported from Exclusion as a
   Spire fact. Nested C06 field3 is retained in the complete input; its numeric
   contents do not substitute for these missing semantics.
5. **Persistence must select one producer and preserve earned work.** A fresh
   saved version marker is a plausible compatibility mechanism, not an approved
   implementation. `OpenDefinition` restores the saved state and checks immutable
   command capabilities (`runtime.go` lines166–180); generic retry does not rerun
   activity creation or install new mission defaults. Old snapshots must remain
   ground-only, with no late marker default attaching another copy. New command
   capabilities also require a compatible reopen/migration decision. Retained
   current allocations, earlier ground allocations, cleared cohorts, committed
   retries and cancelled wipes need distinct results; observation-local sequence
   or field 6 evidence must not become a durable fact merely by saving it.

Minimal safe scope now is the source/capture correction and current note, with
production unchanged. A later candidate may cover only 32→16, 36→29, 34→30 after
the above boundaries are qualified. Keep the existing bridge-close plus
bridge-spawn eligibility (both trigger/path arrival orders), best-effort boss
BODY 11/6 starts, fixed bridge A/B policy, VO/music and rewards intact. Source
task identities do not prove those retail start callbacks. Current F1:16/29/30
are **non-gating**; only `sq_preboss1/2` gate preboss completion. The risk here is
transport lifecycle stall or duplicate allocation, not an existing mandatory
mission deadlock. Do not introduce a new progression dependency.

Conditions for later approval: a qualified unload/departure consumer or another
independent safe execution/recovery discriminator; independently qualified Spire
F1 prerequisite fields; and frozen actual registered-ingress/writer controls for
first start, failed/partial write, replacement, sparse-first1/missing ACK,
duplicate/out-of-order/old-life ACKs, both trigger/path orders, current and legacy
snapshots, repeated committed/cancelled wipes, and retirement with living troops.
An omitted-pilot/old-ground control must expose the supported content delta.
Route progress cannot manufacture an allocation ACK or kill/clear a passenger.
These are unmet conditions, not tests claimed to have run.

Evidence verification: the original decrypted source SHA256 is
`34c0ed6b95161003f9125a467bb09faee10e79b7df38c8c731b3077ebc02b35c`.
I reparsed every original S05 in the window: all 24 pilot payloads/extents,
headers and complete decodes match the retained scan. All nine source
descriptors and six raw task hashes match `source-review.json.gz`.
Independently extracted 1,942 C06/C12 schema rows canonically match NAS
`pilot-inputs.json` (file SHA256
`b14f8be6cc7598a64bf7452dc042594ee3aca7b35b16aaa83e0ab8cdd9086567`).
All 359 local pilot records canonically match the full NAS decoder output
SHA256`6b5f47e2f496936833c618645f01b4900b74120f1b8e69624ee930bd904e75ac`.
The existing inspector is decoder-only; I did not rerun Go or exercise a producer.

Reviewed local evidence pins: `pilot-authority-rescan.json`
SHA256`4117b542e0e5809d527ac1acf9e0a9efde411d1aad072a5e22f10f9d7e0fec51`;
`pilot-input-records.json`
SHA256`386c9cb337516914da9598143abe1d455663a1bcdf833521b31386b6e2415d39`.
The original record hash convention uses the right-aligned bit integer;
`payload_hex` is left-aligned. Both representations and bit extents were checked.
