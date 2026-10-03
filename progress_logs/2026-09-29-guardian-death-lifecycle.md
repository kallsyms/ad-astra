# September 29: Guardian death cleanup interruption

Trial C's explicit owned death preceded the remaining squad clear reports and
ship departure while the preceding screenshot still showed living Rahn.
Guardian's completion predicate was unchanged from69fe05b: this is a demonstrated
lifecycle defect, not proof that conversion introduced the predicate.

Guardian now uses the existing shared squad interruption/resumption helpers.
Owned death prevents cleanup observations from earning encounter clears;
validated respawn permits fresh activity to earn them again. Already earned
clears survive interruption, but a subsequently active group reopens. Legacy
saved string states normalize to the shared state shape. Sparse observations
without field7 no longer manufacture a state0 transition. No kill-count gate,
new checkpoint/respawn authority, event-tag reinterpretation or sequence policy
was added.

The independent3093-byte fixture contains13 actual C inputs: four preceding
active witnesses and nine kill/death/cleanup inputs. All13 body/kind pairs were
verified against the full source trace. The test declares the earlier boss
volume cue and rebinds only the incident subject to its admitted character;
actual handlers and both main/activity whole-write receipts run. It retains
one kill and one death without publishing ship-ready. This is behavioral
evidence, not an output byte oracle or full native respawn proof.

An immutable Go overlay replacing only guardian.js with69fe05b reproduced the
failure in0.25s: the actual writer delivered ship-ready, then the assertion saw
phase=ship with1kill/1death. The current test passed (initial0.422s; final
focused BAP package0.418s). Setup-only failures while establishing the real DB,
initial level and main writer are not counted as old-code regression evidence.
Behavior tests additionally cover persisted interruption, legacy saved clears,
cleanup after respawn without fresh activity, and reopened defeated groups.

Exact checked source is the1230-file manifest
`a1a58117bff60f4e9e4ba1e6bde86dbb02cf67072aff60f568bba305ed17e871`.
Full game/BAP tests passed11.801s/17.673s; affected race checks passed
17.746s/17.795s; staticcheck0.8.1 was clean. Preserved offline results3/3 complete
selected windows and passenger2/2 command records passed in1.271s (passenger
whole windows remain0/2). Formatting and diff checks passed. These are scoped
checkpoint checks, not final repository-wide pre-push validation.

The compact proof records all five changed-file hashes, six remote log hashes,
source provenance and explicit limitations:
`captures/rpcs3/analysis/20260929-native-guardian-c/lifecycle-checkpoint.json`.
Remote logs are on a3950x under
`/home/nickgregory/d1-generated-acceptance-20260926/guardian-death-*.log`.

Native Guardian respawn/re-entry and successful full combat remain unvalidated.
Continue/automatic City, complete startup staging/companions, remaining converted
windows and full framing remain open. New native sensor lifetimes and event-ID
sequence collisions require separate evidence; this patch preserves existing
sequence acceptance. No new native trial was run for this checkpoint.
