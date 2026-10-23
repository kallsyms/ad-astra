# Results-anchor review addendum

This review preserves the accepted-for-review production source, the frozen
final-source/validation receipts and the original audio ledger. All17owned
source/test/fixture hashes still match. Two review-only tests passed against
that source and were removed from the source scratch after exporting their
[observations](results-anchor-review.json) and [test log](results-anchor-review.jsonl.gz).

The original lifecycle join strengthens the missing24/outro4 inventory:

- Monitor23 starts at44508, timestamp1785481165532826, header9964/start9963.
-24 and music4 coarm at44682, timestamp1785481180223597,
  header10112/start10111: **14.690771seconds later**, not a frame-distance timer.
- That same original S05 contains F16 Countdown(phase6), phaseIndex5/map26.
  The next S05 in the same timestamp advances Countdown to phaseIndex6/map-1.
- Actual Results(phase7) follows at44970/timestamp1785481210427913,
  **30.204316seconds after the outro/Countdown publication**.

Thus Results **preparation/Countdown**, rather than final Results display, is a
source-supported lifecycle candidate for the later producer. The current
registered path is materially earlier: monitor completion emits23 and
`activity.complete`; `completeMissionForSnapshot` invokes `results.prepare`
synchronously during that completion delivery, before scheduling the separate
30s Results countdown. The authored strike Results projector checks earned
`completed` and publishes Countdown immediately. It does not wait for another
native completion or presentation callback. Merely appending24 to that path
would not create the original later lifecycle boundary.

There is a concrete competing action window. Installed sequence23 has an
immediate3.7000000477s trigger/action window;24 has its own3.0s native trigger
delay and11.725s window. The archived
[proposal probe](results-anchor-probe_test.go.txt) runs the earned full route,
actual registered Results projection and the proposed immediate companion
commands through the selected writer. It records23Start10102 and proposed
24Start10105. On that synthetic native clock,23's37tick window and24's30tick
delay overlap by4ticks. This is **overlapping authored action windows**, not
proof of audible overlap or a recovered FIFO/drop policy. It shows why adding a
Results wrapper to the current immediate completion path is not a demonstrated
safe serialization of these independent same-Ghost producers.

No14.69s server timer was fitted. Delaying gameplay completion or borrowing the
30s final Results display solely to serialize speech would introduce a different
policy. The current spec also has one Results phaseIndex5, whereas the original
retains a two-step5→6 Countdown transition; that lifecycle sequence is not fully
reproduced by the present single-stage projector. Music4 reaches the known
zero-action common outro bank, so coarming it alone would not establish an
observed audible ending.

The review therefore retains24/outro4 as an explicit gap with a stronger
lifecycle candidate and a concrete conflict in the current completion schedule.
A future closure should independently qualify a later Countdown/native phase
producer or a reviewed source-owned serialization policy; native eligibility,
priority deferral or packet residuals must not be assumed to supply that policy.
The [source decoder](results-lifecycle-inspector_test.go.txt) uses the unchanged
full original records, not candidate predictions. Video, original packet and
synthetic runtime clocks remain separate.
