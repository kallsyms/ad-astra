# Isolated equipment lock fixture

The root accepted this narrow fixture in principle. It is installed only in
`a7950x:/home/nickgregory/d1-visual-semantics-20261026/equipment/lock-source`.
The main checkout and baseline launcher/binary are unchanged. The shared
`tools/visual_semantics_probe.py` ticker calls its registered
`scope: main`, `domain: equipment_lock` adapter. There is no new HTTP endpoint
or production flag.

The adapter supports inspect, capture, publish and restore. Parameters require
the exact current selected character ID and a carried, unequipped, owned weapon
runtime key whose compact/public definition identities agree. Capture retains
the exact main Session, item state and complete talent state. A changed item,
talent build, owner, character, container, stack or expected lock state rejects
before publication. The typed private selector `/Locked` refers specifically
to Go `db.Item.Locked`; it is not a new native wire field or a generic JSON
pointer mutator. The native representation remains reference Meta2 bit 0.

Publish changes only that boolean through existing `db.APIMutate` with
`SetLockState`, then invokes ordinary `Session.pushAPIInventory`. Restore uses
the captured original boolean. Receipts separately record `db_committed` and
`whole_inventory_write_completed`, plus before/after item state. A write failure
does not roll back the DB change. The coordinator must inspect the receipt and
current state before any further action; a queue/write receipt is never visual
acceptance. Original server trace and A/B/A screenshots are still required.

The first focused test run passed but exposed an incomplete test Session fixture
through resource-sequence persistence warnings. Adding the actual persisted
ActivitySession context removed those warnings. The clean second run passed
seven tests: wrong-field/context rejection; DB commit retained across controlled
whole-write failure and ordinary restoration; and five shared guard/codec tests.
This qualifies the offline fixture, not native client behavior.

The private server variant 1 built successfully using Go 1.26.3, GOMAXPROCS=2 and
`go build -p 2`. Binary SHA256:
`45c00335285d5552bf2a09a1a69bcaff811701fc457421c0351e6467c3eff28e`.
The private output is `equipment/bin/d1-v2-server-lock-probe` on the assigned
host, visible as `/run/bin/d1-v2-server-lock-probe` in its owned server. One
production variant build has been used out of the root's maximum two.

The exact source/test/binary receipts are `lock-variant-001-manifest.json`,
`lock-variant-001-precompile-sync.json`, `lock-tests-002-result.json` and
`lock-build-001-result.json`. Full logs remain under the trial's private-fixture
evidence on the host/NAS. The first ordinary native equip/reverse case must run
on the baseline server before this fixture is used. No native fixture request
has been sent yet.
