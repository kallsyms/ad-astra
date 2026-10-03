# September 29: public scene claims follow admission lifetime

Public-world scene ownership previously retained only a Session pointer. C0e
retired selectedCore but left its claim until the TCP socket closed. A new
admitted service could therefore be blocked by an explicitly retired open
socket. This was a separate lifecycle defect, not the earlier80/224 overlapping
scene-routing bug.

Owners now stores a typed session/core pair. Explicit retirement deletes only
claims belonging to that exact core, retaining world scene/controller state.
Claims require the current live core. Peer-reference checks, routed events,
population observations and fresh-monitor invalidation check the same admission
identity. Stale observations and cleanup cannot affect a replacement admitted
on the same socket. No other session lock is acquired under world.mu; claim and
release callers hold their own Session.mu.

The regression drives actual C0e while the socket stays open, readmits that
socket using its validated lease, and checks retained scene identity. It also
checks concurrent scene-owner rejection, old-core observation/cleanup isolation,
and legitimate takeover after explicit retirement. Existing distinct-source/
target ownership, actual C06 monitor lifetime and shared Tower checks remain.

Production checkpoint1212-file manifest:
`17a69c03f2513f250ebef077f885c515aa1eb1c287a1fb571d200c9ec884ee08`.
Focused checks1.779s, full BAP17.120s, affected/shared/offline race31.825s and
pinned staticcheck0.8.1 on Go1.26.8 pass. Logs on a3950x under the generated
acceptance base are `scene-admission-retirement-{focused,full,race,static}.log`.
The final follow-up adds the old-core observation edge and caller-lock comment;
its manifest/check result is appended below. No emulator repeat was needed.

Final1212-file manifest:
`4fc9101d645e8d4e764bad3e0251388e148519ac7514cc71d767e75bc7a5ef97`.
The added old-core monitor-observation regression passes race4.766s; pinned
offlineaudit staticcheck passes. Follow-up logs:
`scene-admission-retirement-checked.log` and
`scene-admission-retirement-checked-static.log`. Formatting/diff checks pass.

## Whole-window publication checkpoint retained for continuation

The opt-in C16 survey finds26 changed identities across June9/July28/July30,
each reproduced in a later same-stream membership row (observed delays
0.175–0.513 seconds). July28 stream4 C16 frame14269 appears at14299, after
full scene14277. Native002721d4 flushes a pending identity set by00273ed0;
these timings do not independently recover the original server scheduler.

Frozen earlier-state cutoff14258 and complete packet14269 reveal C11, C15
State4, C16, then C15 Current224/State3. Retail14272 revision6 carries only
Current ordinal-1/index80; no identity/member/load array. Retail14299 revision7
carries identity plus Current/Requested, without a member array. The current
single-stream reconstruction instead rebuilds member participation from that
group's current/requested references, losing shared retained roster semantics
as the other auxiliary remains alive. Earlier cross-stream memberships,
publication receipts and explicit withdrawal demand must be restored before
choosing a scene/member batching policy. The source and target admissions are
known; this is not classified as inaccessible remote gameplay.

A provisional C16-only deferred publication change passed an isolated behavior
test but was removed: immediate scene reconciliation could consume it too early.
The survey and input/optional-field diagnostics remain behind offlineaudit in
offline_auxiliary_handoff_test.go. Whole-window equality remains unresolved;
no per-frame delay or blanket suppression was introduced. Resume this checkpoint
after the bounded mission/results inventory rather than treating it as closed.
