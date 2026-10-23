# Shadow Thief passive availability follow-up, 2026-10-23

This is a separate successor to the accepted
[Shadow second pass](../shadow-thief/README.md); that report and its53-artifact
acceptance remain frozen. Echo's accepted report is unchanged as well.

The released [shared passive availability contract](../shared-actor-availability/README.md)
retains exact successfully published F2 observations while a modern pending
checkpoint deliberately holds active gameplay. Shadow opts in only its five
already accepted required fixed actors. No population, phase, objective, music,
narration, terminal or reward rule is added by this follow-up.

## Intake and source changes

The accepted archive SHA256
`9ee163bd955b7515810843c37190a250f194f6a2ba434c8d2d933248efe8bb03`
was restored into the exact owned Shadow source path; all3797 source hashes
matched the accepted manifest. Only the six explicitly released isolated-owner
files were overlaid; the Dust-dependent shared BAP test was not imported.
[Released pins](released-overlay-pins.json), [mission intake pins](intake-mission-pins.json)
and [consumer diff](consumer-diff.patch) isolate the changes.

`rememberUnavailableActor` previously iterated `state.actors`. A first-ever
retired-zero getter during a checkpoint hold never creates that active record,
so valid passive proof could be skipped. The selector now consults the explicit
five required identities, preserving `activeBoss` and earned-retreat gates.
It calls the shared accessor before observation reset clears passive evidence,
then saves `proof.generation`, scene and epoch in the existing durable request.
An old issued G1 request suppresses only that life. A separately published G2
can first report retired-zero during a second hold and still receive one renewal.

The mission post-input hook no longer produces new local retirement-qualified
receipts. Shared capture owns new retirement qualification. Its existing
published-generation ACK path, delivery/readiness checks, frozen retry and saved
qualified-journal handler/fallback remain. The projector and command envelope
are unchanged: recovery still grants one allocation, never a terminal or kill.

The independent refinery reviewer approved the68-line production consumer diff
before the final control/check batch. The additional saved-journal test changes
only test coverage.

## Actual ingress and discriminators

The new native-schema F2 probes run the actual accepted record collector,
registered Shadow VM/projector and successful selected writer. Hold/cancellation
events are disclosed decoder-boundary premises, not a retail death replay.
Every required actor is allocated by the prior accepted registered route helper;
no actor or recovery generation under test is seeded.

For all five identities, both explicit cancellation→Resume and direct Resume
before explicit cancellation test:

- First-ever G1 getter arrives retired/body0 during the hold, with no key in
  `state.actors`. Passive proof is present, active gameplay/statistics and output
  remain unchanged, and Resume renews exactly the published G1.
- No intervening active G2 acknowledgement is supplied. Its first getter arrives
  retired/body0 during a second hold while the G1 request remains issued.
  The selector saves G2, renews once, and repeated observer reset does not renew
  the same life again.

Living twins retain the existing generation. Another test proves new ordinary
retirements do not create legacy receipt fields. The saved-journal fixture
explicitly replays the previously accepted qualified receipt, persists/reopens
an older shape without `actorAvailability`, and verifies fallback still recovers.
A newer held living native observation overrides that old receipt and prevents
renewal. This journal shape is an explicit compatibility premise, not an
unqualified new retirement shortcut.

The original mission policy is red in all10 first-held cases and the new-local-
receipt prohibition. The stronger old-selector control keeps shared capture and
opt-in enabled, proving passive proof exists before the old active-key loop
strands it. Further controls restore a blanket issued-request guard (stranding
G2), remove binding opt-in (losing passive proof), and restore the local
retirement producer (failing its prohibition). Tests and raw results are retained
alongside the final command receipt and source pins.

## Scope and limits

The final bounded suite includes all existing Shadow tests, its actual twice-C03
Started/readiness cases, frozen output and native Walker-terminal fixtures,
shared passive game tests, and the four requested readmission/reward regressions.
The final batch passed154 cases/subcases across62 top-level tests, and the
separate plain production server build passed. No emulator, commit or
push is used. Parent source integration and full coherent validation remain the
coordinator's responsibility.

Source reconstruction, encounter staging, VO/music and native/audible limits
from the accepted primary report continue to apply. This follow-up establishes
held-input availability/recovery behavior only; it does not establish a new
retail retransmission policy or audible/client parity.


## Final receipt

[Final commands](final-command-receipt.json), [test summary](test-summary.json),
[raw final log](artifacts/final-tests.jsonl.gz), [control summary](control-summary.json)
and [tested source pins](tested-source-pins.json) preserve the exact execution.
The final log SHA256 is
`6ec9c0e1b3f2c65c7f6a9616d7f506f9818b4fcf1bc256170f9a4cf4ceb4ed2b`.
All four controls compile and fail behaviorally; no assertion or oracle was
relaxed. Formatting and the scoped diff check pass. GOMAXPROCS2 and the exact
owned GOTMPDIR were used; the build lane was released after completion.

[Archive receipt](archive-receipt.json) pins the additive tested source archive
and its actual extracted/hash-verified restoration. The accepted primary Shadow
archive remains unchanged. Only the six released files and four mission-owned
files differ from that accepted source. Bulk source/archive/server binary remain
under NAS `assets/shadow-thief/followup-passive-proof`; compact evidence is
mirrored there under `handoff`. Cleanup is recorded separately after coordinator
acceptance and actual archive restoration. No other namespace was removed.
