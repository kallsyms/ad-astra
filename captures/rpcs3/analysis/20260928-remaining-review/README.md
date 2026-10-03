# Final cleanup acceptance, September 28, 2026

This evidence uses the custom LLVM RPCS3 build and the unchanged provisioned
Titan profile, not naturally earned unlocks. No combat assists or new client
patches were used. Details and patch provenance:
`progress_logs/2026-09-28-final-review-acceptance.md`.

| Boundary | Result / evidence |
| --- | --- |
| SignOn | Normal login, observed socket IPv4 in native singleton, current four-hour lease; `signon-native.json`. |
| Solo Tower | Plaza → Hangar → Plaza, rendered Amanda/Rahool, connected dwells and correlated source/epoch/mask exchanges; `tower-proof.json`, `tower-entity-events.json`, two PNGs. Original helper's strict epoch assertion failed; corrected independent oracle passes. |
| Moon | Empty native abdication causes map-only authority withdrawal, independent client Current clear/recommit, playable movement and settled 151 sensors / zero pending; `moon-proof.json`, `moon-settled.png`. Initial ship geometry artifact predates this candidate and disappears after retirement. |
| Outbound bdDTLS | Strict authenticated native control replies with current transaction IDs. ConnectRefuse 2 / JoinRefuse 21; cause of 21 unknown. `transport-outbound-proof.json`. Pcap missed handshake; CookieAck not separately retained. |
| Inbound bdDTLS | PeerIntro/QoS and re-registration, but zero Init in bounded native capture. Responder native acceptance remains unverified; `transport-inbound-proof.json`. No cause assigned. |

No reliable peer/world replication, full mission or graphics-clean claim is made.
No fresh trial was run to force the optional inbound path.

`manifest.json` hashes compact artifacts and identifies the exact checked source
and candidate. `essential-artifacts.json` hashes remote logs, traces, disposable
DBs, source archive and candidate without copying private state here. Bulk remains
on a3950x under `/home/nickgregory/d1-generated-acceptance-20260926`.
`cleanup-receipt.json` records restored baseline hashes, stopped owned runtime
and helpers, and removed PostgreSQL resources. Unrelated services were untouched.

Checks: full SQLite and PostgreSQL 17 Go suites; staticcheck v0.8.1; all Go
formatting; inventory model and Playwright 1.63.0 offline-icons browser checks.
After the tools-only verifier correction, full Python discovery passed 289 tests
with six expected private-ELF skips. Production inputs are unchanged from those
full Go checks. Exact current tools are in remote `check-final-acceptance`;
the reusable runtime overlay has been restored to its prior baseline.
