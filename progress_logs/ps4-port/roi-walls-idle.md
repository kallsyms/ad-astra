# 2026-12-01: Walls native inactivity correlation

The parent requested a short read-only audit of the ordinary SIVA-scan/route
departure. The existing per-run logs on epyc2 were inspected without controller
input, process/service changes, watchdog writes or fabricated activity.

The client console atline2713988 names `error.inactivity_timed_out` from
`activity:in_world`, before its native cleanup/session disband sequence. The
activity stream still exchanged selected-account frames up to05:10:19.833UTC;
the server logged that activity socket closing at05:10:19.902. Main keepalive
requests/responses continued afterward. Server source's three-second
`sensorIdle` timer schedules sensor stream publications; it is not a
player-input inactivity timer. The checked run provides no evidence of a server
idle kick or preceding network failure.

Campaign supplied the decoded original scan endpoint:
1796187012112ms/frame1338/sequence34, scanningfalse/progress1.011111. It precedes
the close by1207.790seconds. Existing source-owned pose captures independently
show the same body changing position about21.5seconds before closure. Campaign
confirmed actual jumps as well as movement/look, but no postscan
combat/fire/ability/use and no assists. There is no consolidated button-edge
journal, so capture file times and the owner action report remain explicitly
separate from direct native clock measurements.

The existing PS3 notes/source/actual Dread input receipt support a bounded
comparison and ordinary-play guidance, not transplanting PS3 addresses,
thresholds or precise input-clock policy to Orbis. I corrected the initial
movement-only framing after the owner confirmed actual jumps. Any underlying
Orbis input-clock or SDK discrepancy remains unqualified. The classification
is the observed native inactivity trigger, not a claim that every upstream
cause has been excluded.

The result and purposeful real-input/visible-response control were shared with
campaign, raid and catalog. No periodic anti-idle loop or fake protocol/event
was added. Durable current model: `notes/ps4-idle-observation.md`; compact scoped
receipt: `progress_logs/ps4-port/roi-walls-idle-correlation.json`. The receipt
contains only selected native log lines and payload-free frame metadata;
opaque server summaries are omitted. Documentation/JSON/diff review suffices;
no production code changed and no new emulator trial was run.
