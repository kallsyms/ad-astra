# Warsat native capture clock agreement — October 15, 2026

The saved HUD audit established a real discrepancy: native capture-ring12/16
was bracketed by server4–5/7–9 percent. The prior countdown-only frame already
showed this lead, so the accepted Guardians Linked `ProgressSource` repair did
not introduce it. This lane preserves that binding, its dynamic count and the
queued-F28/frozen-publication correction.

## Recovered source and native contract

Read-only Ghidra12.0.4 against ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`
qualified the capture receiver. The source ELF's patch provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
all temporary Ghidra analysis normalization was discarded. The installed source
join remains
`captures/ps3/analysis/20261015-guardians-linked/warsat-progress-source.json`.

All thirteen patrol sites use component80aa856a, whose verified SHA256 is
`77c5f657bfeaa72a928f6f98873d63519a1f0a36c859785ad886d9a265084b46`.
Its definition+40 is180 seconds. Occupancy selectors at+44..49 are5/6/7/7/7/7;
empty+4a is0. Native table012e58c8 maps these to1.0/1.25/1.5/1.5/1.5/1.5 and0.
The existing solo180-second duration was therefore already consistent with the
installed component. No new duration was guessed from screenshots.

Receiver808026f4 separately consumes dynamic authority808029fe at00397fa4.
Its field04 must increase before field08 latches into receiver+31. While+31 is
true,0039729c restores configured remaining time, clears the rate and clears the
capturing team. Field00 is an independent echoed revision; field0c has its own
watermark and owner notification; field10 carries an optional typed filter.
The interaction argument80802140 does not supply this capture control. Leaving
808029fe absent lets deployment contacts start native capture before Ghost,
while the server credits no deployment time.

Native00396668 uses a typed global override when available, otherwise the
source180-second float;002ba598 converts seconds with the active scene clock's
ticks-per-second. Receiver remaining uses20 fixed units per scene tick.
00285670 applies the selected rate;002856e8 returns whole remaining ticks.
00399120 uses1-remaining/configured for the HUD and effective-mask popcount for
Guardians Linked. Existing8080244d feedback has only a four-bit quantized
fraction, so it is unsuitable as an exact elapsed-clock replacement.

Compact source fields, original descriptor bytes/offsets, rate-table bytes,
constructed independent codec vector and normalized decompilation are under
`captures/ps3/analysis/20261015-warsat-progress/`. A matching source fixture is
under`v2/testdata/research/ps3/analysis/20261015-warsat-progress/`.

## Implementation and offline checks

Typed`ObjectCaptureArgument` preserves the native schema's five fields and the
existing dynamic-argument exclusivity rule. Patrol deployment holds reset at
revision2*occurrence; real Ghost start releases it at2*occurrence+1. Stable
updates and wave publications retain that revision. The existing spawner,
F32ProgressSource, interaction/filter, timer deadline and reward lane remain
intact. Occurrence allocation is bounded so the signed reset revision cannot
overflow.

Server capture progress now uses the installed occupancy rates and retains
fractional milliseconds across sparse updates. The native180-second solo
requirement and original terminal-time freezing remain. Public worlds retain
selected-character scope; no cooperative transport is claimed.

Regressions cover the independent native descriptor vector, mixed-argument
rejection, all13 deployment/start/stable/wave/next-occurrence transitions, native
source duration/rates, sparse fractional updates and weighted terminal time.
The coordinator owns the shared test/build receipt; native acceptance is pending
below rather than inferred from successful serialization.

## Reserved native trial

Only the stopped epyc2 Warsat namespace is reserved: client
`d1-sleeper-warsats-20261015`, server`d1-sleeper-warsats-server-20261015`, network
172.31.241.0/24 (server.10, STUN.11/.12, client.20), independent RPCN
`RPCS3_vzMFq3fIFZ`, existing private profile and custom LLVM PPU/SPU emulator.
New trial evidence is`hud-progress-trial3`.

The disposable trial DB was copied byte-for-byte from the prior accepted final
snapshot SHA256
`27a3e6cdaafd6ac0325482f93317b46a6d7a260dfb554fb39616056b2f02e6b6`.
Quick/FK checks passed; all26 prior instance snapshots were retained. The
original final snapshot and existing runtime DB were not edited. Core37366,
all three canonical reward receipts and planet histories will be compared after
the targeted trial; this lane does not need to replay Sleeper or prior rewards.

Planned native boundary: qualified postlanding floor, ordinary ring entry while
reset is held, a real held-Square Ghost interaction, short ordinary exit/return,
paired screenshot/receiver/server snapshots and ordinary Orbit exit. A bounded
player-vitality refresh and existing guarded travel are authorized; no enemy,
HUD, event-counter or sensor writes establish progress.

## October 15 follow-up: native authority replaces the second elapsed clock

Review exposed two further offsets in the first candidate: native capture can
continue across a server traffic gap or frozen output, and a fresh entity cannot
restore a stored precise remaining time through0x808029fe. Resetting both clocks
on every routine gap would silently discard progress. No remaining-time setter
was found among the capture receiver's reflected methods.

The final candidate therefore uses typed0x8080244d feedback as native capture
 authority. The four-bit fraction supplies an explicitly approximate current
percentage and wave estimate. The legacy`progress_millis` retains its historical
high-water estimate; it is not the current display or a completion clock. Gaps
and output retries accrue no independent server capture time. A fresh returning
entity can report zero current native fraction while retaining that historical
high-water record. Exact partial-native restoration is not recovered or claimed.

Native0x00397bf8 tests timer-zero;0x00397d64 sends the capturing team through the
owner interface. The source Warsat flags at definition+0x3c are zero, so its
neutral-reset alternative is not selected. Callback0x003983d0 restores capture
time, clears the capturing team and writes the new owner team at+0x20; the
qualified core stores are0x00398794..0x003987b4. The0x8080244d producer at
0x00398248 emits that owner, held-reset value, both accepted reset revisions and
the optional quantized fraction.

Success requires a qualified nonlocal-owner baseline followed by ownership of
the admitted character's actual published family12 team. Every observation must
match the current source spawner, live object generation, occurrence and
capture-reset authority in the currently owned scene. A fraction code15 is not
completion. Terminal time is frozen at the first accepted native ownership
transition; literal frozen output retains ordered baseline/terminal observations
and their original receipt time. Detached/replaced admissions discard transient
proof. No fallback team, native slot number or arbitrary object-owner change is
accepted.

Regressions additionally cover independent hardware0x8080244d fields, stale
and duplicate observations, missing baseline/team, fraction15 without a terminal,
gap reconciliation, fresh generation/reconnect, checkpoint separation, frozen
local→nonlocal→local ordering, first-terminal time and the existing once-only
reward receipt lane. Root reported the candidate2 full`go test ./...` pass;
candidate3 adds only the reviewed queued-baseline fix and passed targeted Warsat
and ObjectCaptureSense tests in2.571s. The combined death/Warsat BAP checks passed
in6.860s and game checks in0.431s.

The deployed candidate3 executable SHA256 is
`8bb525a34687e97536102d9b03f033db901d8505cc729b69872deb4767165c73`.
Its serving`/proc/1/exe` hash matched. The custom emulator and marker-free client
hashes match the prior accepted trial. Native title/signup/content verification
completed and displayed the reserved RPCN Titan; the custom build warning was
dismissed on this lane's isolated Xvfb display. No in-world counter, sensor, HUD,
enemy health or ownership value was written.

## October 15 native acceptance and final fraction correction

The candidate 3 solo Moon trial completed the actual native capture and returned
through ordinary controls to Orbit. The corrected reset producer held native
capture at exactly zero in two pre-Ghost samples, despite one effective contact.
Configured native time was 5,400 scene ticks at 30 Hz, from the installed
180-second definition. The real held-Square Ghost interaction released reset
revision 2 to 3. Ordinary exits and returns produced effective counts and rates
0 / 0, 1 / 1.0, 0 / 0, 1 / 1.0; stable defense and waves retained revision 3.
The count captions and original countdown remained active.

The last nonterminal wire observation was generation 1, reset revision 3,
OwnerTeam -2, fraction code 14 at frame 1072 / time 1792114359.026002. The exact
native terminal at frame 1114 / time 1792114373.4575973 reported the same live
generation and reset revision, OwnerTeam 0, fraction code 0, source sequence 17.
This is the expected native owner callback, which restores remaining time while
changing ownership. The server recorded completion at 1792114373458, 275 ms
before the unchanged original deadline 1792114373733. Its independently decoded
S05 objective then had phase 4, Completed 100, no timer and a null progress source.
The screenshot after that transition shows the objective disappearing, not a
captured success banner. No live code 15 was sampled; its inability to complete
without ownership is covered by the regression.

The trial used the existing guarded Moon postlanding floor, ordinary movement,
aim and actual attacks, plus a guarded 300-second player vitality refresh. The
refresh expired about 11 seconds before terminal. Neither clocks nor deadline
were extended. There were no enemy-health, sensor, capture-counter, ownership or
HUD writes. Rendering artifacts remain visible in the screenshots and were not
edited out. JPEG evidence was converted from the original timed PNGs, without
recapturing later frames under their names.

The final state audit preserved the original accepted DB SHA256
`27a3e6cdaafd6ac0325482f93317b46a6d7a260dfb554fb39616056b2f02e6b6`,
all 26 prior event snapshots, all three prior canonical receipts, the core and
temporary items, and native planet history nodes. The single new Moon completion
receipt is empty because the component was already earned. Final SQLite backup
SHA256 is `af71c89df01d55bb5dfd9b9d02e855a9aa0cb5705ffd65072cb43b125dfabdac`;
quick-check and foreign-key checks passed, and the private backup was copied to
NAS. Both owned containers are stopped and the prior server startup script was
restored. A named-user rpcs3ctl teardown invocation failed because that account
was not present in the isolated container; stopping only the leased client/server
containers then terminated their processes. No unrelated service was touched.

Compact evidence is
`captures/rpcs3/analysis/20261015-warsat-progress/native-progress-positive.json`,
with the complete selected C06 bodies and source-record history in
`capture-feedback.json` beside it. The read-only receiver samples retain exact
process/source/owner/generation guards. Screenshots include deployment, both
ordinary out/in pairs, the postterminal objective disappearance and Orbit.

After this native run, the previously recovered generic real32 codec supplied a
more accurate estimate than the candidate's interim `code/15` calculation.
Original descriptor `0x8080244d` defines bounds 0..1 and four bits. Serializer
`0x00e3f9a4` selects flags 0/1 through `0x00beeb1c`; scalar encoder
`0x00bf21a0` reserves exact endpoints 0 and 15 and partitions the interior into
14 bins. Decoder `0x00bf22c0` returns `(code-0.5)/14` for interior codes. The
original PPC is retained in the static contract, with independent representative
values also documented earlier in `notes/bap-schema-bitstream.md`.

The final offline correction uses one named decoder for representative and bin
bounds. `Percent` and historical estimates use the representative; wave tiers
require the lower bound `(code-1)/14`. An interior bin spans about 7.14 percentage
points, subject to native float32 boundary rounding and observation age. Neither
endpoint 1 nor an interior estimate authorizes completion. Tests cover reference
codes, four/eight-tier boundaries, final-bin noncompletion and separation from
historical progress. This changes estimates and wave timing only; the accepted
native reset, rate, ownership terminal and original deadline are unchanged.
The earlier elapsed-occupancy implementation described above was superseded by
the native-authority follow-up, not retained as a second capture clock. Exact
partial-native restore remains unrecovered; a fresh native entity can restart
current capture at zero while the historical high-water estimate is preserved.

Assistance disclosure clarification: the vitality helper used its default 100x
maximum health/shield pools (65/85 became 6,500/8,500) plus the bounded 300-second
damage refresh. The refresh ended at 1792114362.9084342; the larger maximum pools
persisted for that player entity through terminal, then its ordinary Orbit exit
ended the in-world lifetime. The journal kept the same guarded owner throughout.
Its compact timing, limits and SHA256 are retained in the native receipt.

## S.A.B.E.R. follow-up shared qualification

The S.A.B.E.R. HUD follow-up reuses the same source capture receiver and typed
argument. Extracted the pure current-request qualification into
`qualifiedObjectCapture` in `object_capture_sense.go`; patrol retains its own
occurrence/filter, stream ownership, baseline and deadline policy. The shared
helper requires an enabled positive current generation, live entity, unique
capture request/response, and matching reset/owner-reset/held-reset echoes.
Meaningful negative tests cover stale generations and every echoed field,
missing/duplicate native values and requests, and disabled/missing entities.
The helper does not establish completion from a fraction or erase retained
historical progress. Shared build validation is coordinated by the parent.
