# Warmind J return-road transition audit

Read-only audit of saved owner trace and journals. The emulator was already
stopped. No RPCS3 control, new client patches or server changes were performed.
Normalized evidence:
`progress_logs/mission-input-20260917-evidence/warmind-j-orbit-transition.json`.
Runtime UUID/provenance is the same owner trial executable recorded in
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`;
no ELF was analyzed during this task.

J completed its second real Square at1789710964.072 and emitted the native
interaction incidents at0969.88. The return-road harness then moved through
two previously measured same-bubble poses. First hop started1054.340; the
client reported loading state1 at1059.680. Second hop started1063.335;
requested-empty/state0 followed1064.481, then slot48/hash86308fe4, flags5,
state1 at1065.365 on the public host and1065.495 on primary. The harness still
observed camera4 when the second hop ended1070.160. Client Orbit request3164
arrived1076.052, approximately10.69s after the slot48 request and112s after
Square. The later driver started1186.224 and rejected camera5 without actions.
Thus the visual failure predates that driver; route_passed was an immediate
pose/bubble observation, not a guarantee the following transition settled.

Slot48's hash is still Shore86308fe4, not Mothyardsa9276ae3. It therefore does
not prove a normal reverse88→48 crossing. The June16 capture has no decoded
C15 request with this exact48/86308fe4 pair. Native forward progression later
requests private72/hashb60fcbec; J did not reach that request. Cause remains
unresolved: this could be a position/lifetime-related route request, recovery,
or a transition prerequisite failure.

The server's Shore classifier recognizes88/86308fe4; this48 request misses
that route. Generic Restoration fallback recognizes its13-byte shape as
startup authority2, but role4 lacks that bootstrap prerequisite and drops it
with restoration_bootstrap_out_of_order. Primary already sent that startup
row and also sends no new authority response. The outgoing activity stream
in the final interval contains sensor-clock keepalives, not a newly injected
wrong membership/world row. This is a concrete unhandled request, not proof
that a stale server projection generated it or that replaying any row fixes it.

C25 is documented send_client_heartbeat. Its recurrence at30s is not an error
code receipt. No numeric transition reason was preserved. Recent digital and
analog input do not support the specific900s inactivity explanation from M;
absence of a StillThere dialog alone is not decisive. Asked the owner, as
parent suggested, to use existing non-pausing355d54/535ee4 transition tracing
on K, with saved output decoded by tools/client_error_catalog.py trace. That
can distinguish a timeout/error transition from a normal request without
suppressing behavior or inventing a transport fix.

A broader read-only search covered all22 tracked
`captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl` files. Of1406 C15 rows,
1355 authority prefixes decoded and51 were unsupported. None of the decoded
Current/Requested references paired index48 with hash86308fe4. Index48 appeared
with a9276ae3 (81 observations) and f7459ab9 (6); index88/86308fe4 appeared18 times.
This is a bounded absence claim over successfully parsed BAP authority prefixes,
not all traffic or the unsupported rows. File list and counts are preserved in
`mission-input-20260917-evidence/shore-slot48-hardware-search.json`.

The old passive trace hooks reject PPU LLVM. Instead, the next owner trial uses
`tools/rpcs3_transition_state.py` to poll controller and preserved error-latch
memory through PINE without pausing, with PID and exact executable guards. See
`2026-09-17-transition-memory-sampler.md`; no interpreter change is needed.

Outgoing membership follow-up decoded41 nonempty world deltas from S0b's
validated single-member prefix; one matching root was unsupported, and other
root shapes were excluded. The final commitments1697,1708,1717 all give
Current88/86308fe4 and Requested48/a9276ae3 after source withdrawal. The last is
1789710563.780, about512 seconds before Orbit. No decoded outgoing row contains
48/86308fe4. This further excludes an obvious late mismatched membership
projection; it does not exclude a missing transition response or earlier
lifecycle error. Nonsecret normalized deltas and parser scope are in
`mission-input-20260917-evidence/warmind-j-outgoing-world.json`.
