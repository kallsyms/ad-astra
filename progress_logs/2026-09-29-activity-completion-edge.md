# September 29: preserve the selected activity completion edge

The generated resource lifecycle set selected-character field6's final flag on
the first ready participation report. This consumed a false-to-true edge before
mission completion. Native Guardian C published false at preparation86, true
after readiness102, and true again at completion3966. Successful pre-removal P
kept it false after preparation88/readiness94 and first set it at completion4137.
The hardware Guardian capture likewise has520false→3369true. June16 Restoration,
Dark Within and Warmind and July28 Ishtar corroborate the later boundary.
The September26 implementation log explicitly classified readiness as an inferred
producer policy, not recovered server behavior.

The native consumer in0047f8b8 checks the old/new boolean at+0x29b8 and the
current local activity short. It resolves the authored relative link at+0x54,
constructs a descriptor using its type byte and short, and passes it through
callsite004801c0 to0048269c. The latter copies52 bytes into the manager returned
by00482708. Earlier wording treating004801c0 as a separate manager function or
52 as a desired numeric state was inaccurate. The consumer supports an authored
successor edge; the captures establish completion timing. The wire field retains
its existing Activated name. Exact native excerpts and ELF/patch provenance are
in `captures/rpcs3/analysis/20260929-native-guardian-c/activity-edge-native.txt`.

The shared correction removes readiness-driven activity publication for all
destinations. Client readiness remains owned by actual participation reports.
The existing mission-completion producer still sends the edge. Its whole-write
receipt now retains the flag only for the same mission, primary core, admission
generation, service token and connection identity. Writer validation rejects a
queued stale admission before encryption. Partial/failed writes commit no flag;
canceling the caller's wait does not erase a later successful write. A replacement
core cannot inherit the old receipt. The writer takes main→primary locks, never
the activity lock held by the waiting completion path.

The normal regression drives the actual readiness handler and decodes the
emitted roster, preserving Ready1 without field6. An isolated overlay of the
preceding generated activity_resource_state.go fails specifically because
readiness emits field6. This overlay is from the preceding checked1230-file
source, not69fe05b (which was used separately for the Guardian death regression).
The five-mission reward tests now use the actual main writer and verify the
completion tuple plus retained flag. Additional behavior covers partial writes,
same-token/new-core rejection, retired selection, repeated preparation, blocked
writes, caller cancellation and late receipts with/without replacement.

The opt-in audit loads an earlier preparation token and actual readiness request,
then invokes the real completion producer with an explicitly declared legitimate
completion event. Selection/catalog policy supplies the other tuple fields;
this is not a reconstruction of preceding combat, loot or every resource field.
The expected target is first opened after generation and successful writes.

| Input preparation / readiness | Target | Exact comparison scope |
| --- | --- | --- |
| Guardian hardware520 /529 |3369| complete161-bit field6 |
| Restoration1943 /1969 |5341| complete161-bit field6 |
| Dark Within44778 /44804 |51408| complete161-bit field6 |
| Warmind54904 /54927 |60772| complete161-bit field6 |
| Pre-removal Guardian P88 /94 |4137| whole23-byte selected child |

Hardware targets combine this field with inventory/history/notifications in
525–599-byte children. The original working server already emitted the separate
23-byte status, so that composition difference is not newly attributed to replay
removal. P equality excludes the outer ResourceList, context, encryption and TCP.

Other handoff omissions were ruled out by prior-state merging: C's ship existed
before Continue; complete ship fields match P modulo its runtime key; P's extra
88-byte item deltas only repeated existing fields. Equipped slot9, reference123,
cleared pending163, transform and all2048 history entries match. Ready0 was actual
C client input long before death, not a lost server merge. The independent+0x30
header differs320/322; its meaning is not inferred from fixed array capacity.
Compact findings are in
`captures/rpcs3/analysis/20260929-native-guardian-c/resource-diagnosis.json`.

This fixes a demonstrated premature edge, but automatic City/Tower and native
successful combat are not yet revalidated. Startup companions/stages are next
before another full Guardian trial. Remaining converted-window work stays open;
preexisting generated retail differences are classified separately.

Exact source/check receipts are recorded in
`captures/rpcs3/analysis/20260929-native-guardian-c/activity-edge-checkpoint.json`.
The1233-file manifest is
`231b21d467da61910024c6b0f14fd320bca0dbb1205b5dd3bffbc690bce5cd40`.
Full wire-codec/game/BAP tests passed0.006s/12.797s/17.542s; affected race checks
passed27.158s; staticcheck0.8.1 was clean. The combined causal/preservation audit
passed1.655s, including the earlier results3/3 windows and passenger2/2 records.
The first full/race attempt exposed a Lair drain fixture without prior service
preparation; declaring that preceding admission corrected the fixture, and both
suites passed without weakening the serving guard. These are bounded checkpoint
checks, not final repository-wide pre-push validation.
