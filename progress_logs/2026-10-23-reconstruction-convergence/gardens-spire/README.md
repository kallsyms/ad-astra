# The Garden’s Spire — third convergence pass

**Evidence correction accepted; production unchanged.** The complete original
stream positively attaches all three omitted pilots to their passenger squads.
The earlier negative claim came from a filtered export. Root and the
[independent reviewer](independent-review.md) accepted the correction and deferred
transport choreography because execution/recovery prerequisites remain unproved.
Only the root-leased pilot paragraph in
[the current note](../../../notes/gardens-spire-mission.md) changed.

The [four questions](questions.json) and [raw first reading](raw-first-reading.json)
preceded the prior-report rationale comparison. [Decisions](decisions.json) record
**one evidence correction, two corroborated decisions, one unresolved decision,
zero production changes and zero reversals**. Re-reading the same capture is not
an independent retail observation.

## The concrete new discriminator

The report-only production-decoder probe read every original connection24
C06/C12 in frames58300–60950: **1,942 messages** (1,844 C06,98 C12),359 pilot
records,3,002 retained nonpilot records,0 malformed. A separate lossless S05 reread
retained541 messages/1,339 records and all24 pilot records,0 errors. No enabled,
generation, Primus-only or authority-change filter preceded that inspection.

| Pilot / zero-demand parent F1 | Source enter→exit F56 | Attached passenger / original demand |
| --- | --- | --- |
|32 /31|117→118 `cps_colossus_*`|16 `sq_lastline_top_a`, `[1]`|
|36 /35|119→120 `cps_boss_a_*`|29 `sq_boss_wave_a`, `[3,1]`|
|34 /33|121→122 `cps_boss_b_*`|30 `sq_boss_wave_b`, `[3,1]`|

All are ordinary197, scene224, registry`f305afe6`; Heroic198 is excluded.
Explicit attachments at58511/60127/60516 have passenger generation1 and F1
generation0. Pilot32 does **not** carry bridge_b_a. The
[complete source/capture join](pilot-evidence-join.json) preserves all command,
route, attachment and retirement records, six exact task-resource hashes and the
per-pilot command→current-life path→passenger ACK→departure→final path order.
The three F1 payloads and bit extents match the independently decoded original
count/generation fixtures exactly.

The [omission control](export-omission-control.json) proves that all12 old pilot
records are an exact raw subset of the24; the omitted12 include all three
positive attachments. An early milestone said14 old records; direct recount and
independent review corrected that arithmetic to12. Historical reports are intact.
This is an evidence-filter control, not a production before/after serving test.

The [considered proposal](pilot-proposal.md) would add the omitted producers and
replace only those three ground allocations, retaining existing trigger/health
eligibility. It is **not selected**. Numeric field6 return2→1 has no qualified
unload/departure or observation-loss recovery meaning. Separate S05 application
records share a transport batch without independent partial-write receipts.
Independent review also found an untested first-start receipt hazard: a final
sparse route can hide the earlier generation-bearing start in that batch.
Spire's Unknown75 has not been independently decoded, and new/legacy reopen
capabilities require an explicit migration decision. Existing passenger receipts
prove a narrower allocation fact; they cannot supply missing task/phase evidence.
No bare pilot enable, default phase, fabricated ACK or elapsed timer was added.

## Other decisions across passes

The first-pass post-gate miniboss/backup correction and original C12 volume
staging remain; the second pass retained them. Pilot32 retirement58616 precedes
fixed bridgeB allocation58652, but that order does not identify bridgeB's producer.
Shared member identities still cannot assign the fixed A/B terminals. Re-viewed
B650–750 at5s shows bridge combat/Colossus, with camera gaps; it supplies no unique
callback. Neither the optional transports nor these cohorts become story gates.

Original full-stream bytes confirm Mesa F5:9/10 co-publication55683/start1834 and
warbase25/26 co-publication58399/start5619. Source scan11/warning12/alarm3 configs
retain mode1 with sole F55:52 eligibility, without F5 predecessor edges. The
missing warning/alarm continuation remains explicit; subtitles do not justify a
FIFO or eight-second timer.

Warbase music retains mask1 at59796/start7652, mask3 at59857/same age, then
marker255/argument7 at60863. Source mode0/duration0 and the previously qualified
secondary Switch/30-second Stop ownership remain. No forced ending selection,
server deadline, F11 owner or new audible/playhead claim was introduced. Existing
B770–800 frames at2s show conduit/Deploy/wake context; exact build, platform and
difficulty remain unverified. These37 existing sampled frames were re-viewed,
without new footage extraction, waveform matching or audio listening. Source
clocks and video seconds remain separate.

## Validation and reproducible handoff

[Audit](audit.json) pins23 owned production/test/helper/tool files equal to
`321cf163`, rehashes11 source resources and matches seven selected F5 records to
full original raw payloads/bit extents. Record identity includes frame offset:
one captured frame can contain multiple BAP messages. The note hash and
[exact note patch](note.patch) are separate from those unchanged code pins;
[production.patch](production.patch) is empty.

The root-leased Go overlay ran successfully in38.105s with GOMAXPROCS2, warm shared
cache and private temporary directory. All3,847 immutable seed files remained
unchanged and the virtual probe was physically absent before/after. This is a
**decoder inspection**, not a mission/serving/gameplay test. Exact source,
commands/environment and receipts are preserved in
[pilot-inspection_test.go.txt](pilot-inspection_test.go.txt),
[run-pilot-inspection.py.txt](run-pilot-inspection.py.txt),
[pilot-inspection-receipt.json](pilot-inspection-receipt.json) and
[commands.json](commands.json). The build lease was released. No source copy,
production build, staticcheck or unchanged serving suite was repeated; the pinned
combined baseline validation is inherited within its stated scope.

[The input extractor](extract-pilot-inputs.py.txt) reproduces the exact frozen
1,942-message JSON SHA256`b14f8be6cc7598a64bf7452dc042594ee3aca7b35b16aaa83e0ab8cdd9086567`.
[The S05 exporter](pilot-authority-rescan.py.txt) and
[joiner](join-pilot-evidence.py.txt) retain the complete relevant raw evidence.
Full all-record decoder output and inputs remain in the seven pinned
[NAS probe artifacts](nas-evidence-pins.json); the compact359-pilot input export
and24-pilot output export are local. [Handoff](handoff.json) binds the report.
No RPCS3, Ghidra, commit or push ran.

The missing discriminator is now specific: qualified native unload/departure
and recovery semantics, Spire passenger prerequisite fields, and actual registered
input/writer controls for staged first start, partial failure, replacement and
legacy/current allocation. This pass narrows the real omission without claiming
that captured order alone implements it.
