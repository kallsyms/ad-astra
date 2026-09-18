# Warmind defense sequence review

The defense adapter previously forwarded only squad states 4 and 2. Its script
already tracked the sequence of every delivered observation, but filtering out
an intervening state 3 could let an older clear pass that guard. This is the same
ordering issue identified in the pipe-room review, applied to the later defense.

Forward all present 3-bit squad state values for the already scoped defense
squads. Only states 4 and 2 affect active/clear status; other values advance the
observation sequence without assigning them speculative gameplay meanings.
Missing fields and out-of-range values remain rejected. No wave membership or
native completion condition changes.

Focused tests exercise every valid state at the adapter boundary, absent and
invalid fields, and an active squad followed by newer nonaction state 3, stale
clear, then fresh clear. The stale clear must leave the mission in wave 1.
This is offline ordering coverage, not a claim of live defense completion.
