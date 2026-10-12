# Ordinary story-world departure

An ordinary auxiliary `C0e` can leave its transport open after retiring its
selected-account core. The story role must be detached with that exact core and
service generation. Keeping a role whose departed core is nil prevents a later
authenticated `C03` and ordinary `C15` from binding the role.

The independent Will chronology is
[`ordinary-preload-boundary.json`](../captures/rpcs3/analysis/20261009-earth-native-recovery/ordinary-preload-boundary.json):
the prior public peer sent `C0e`, and a later freshly authenticated peer reported
private Current72 and public Requested88. The reported server rejection is
consistent with the stale role left by the former departure. The capture does
not contain the former in-memory core; the production-path regression establishes
that mismatch independently.

Departure first settles the selected-account publication coordinator and then
the separate frozen mission-effect plans. Effects use their existing whole-write
receipts. A failed write retains the exact owner and plan; a canceled waiter whose
write later succeeds can settle without resending or restarting the controller
again. Atomic retirement rechecks outstanding plans, mission publication and
deferred snapshots before clearing the exact role and lease.

Three lifetime boundaries remain distinct:

- A bound story auxiliary frees its role after successful ordinary departure.
  A fresh authenticated service starts with its own admission state.
- An unbound public-world manager keeps its authenticated open service lease;
  its supported same-socket `C0e` then `C03` creates a fresh core.
- Unexpected transport loss retains the established closed-core recovery path.
  Checkpoint peer reset retains its separately guarded reload role and lease.

The publication lock precedes the activity and session locks during atomic
retirement. Frozen effect delivery holds the activity lock without the
publication lock, following the existing delivery path. A late old completion
or unregister cannot detach a different replacement owner.

Exact source, independent review, positive tests and old-code control are retained
under
[`20261009-story-world-departure`](../captures/rpcs3/analysis/20261009-story-world-departure/validation.json).
These checks establish server behavior; native adoption and recovery remain a
separate trial result.
