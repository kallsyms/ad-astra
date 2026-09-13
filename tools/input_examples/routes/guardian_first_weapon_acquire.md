# A Guardian Rises — acquire and test the first weapon

Continue the same controller conversation at the first weapon. The approach
survey has stopped so the supervisor can correlate this interaction with the
server trace. This route replaces the earlier instruction to stop at the
pickup prompt.

The observed intro pickup is automatic when walking close to the crate. If
the weapon is already in hand, skip directly to the firing check. Otherwise
approach the gun slowly; only use an interaction button if a visible prompt
actually requests it. Use at most four seconds per hold, then inspect. Do not infer success
from the prompt disappearing: wait for the weapon in hand and an ammunition
counter. Record a checkpoint for acquisition, including the visible weapon
name and ammunition if legible.

Once the weapon is visibly equipped, aim at a nearby wall or other clear static
surface and press R1 briefly (the PS3 fire control). Inspect the ammunition count
and muzzle/impact evidence; one brief firing burst is enough. If it does not
fire, report what happened and stop instead of trying arbitrary controls. Do
not progress into the next combat encounter or finish the mission.

Report done only after the gun is acquired and there is clear evidence it
fired, describing the ammunition before/after when legible. Otherwise report
blocked with the actual visible state. Keep the previous route breadcrumbs in
memory. Use small camera turns (at most 0.4 seconds) and bounded controller
inputs. Record a checkpoint for the firing position as well.
