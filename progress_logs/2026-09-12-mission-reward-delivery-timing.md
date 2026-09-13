# Mission reward delivery after Continue

Follow-up to `progress_logs/2026-09-12-dark-within.md` and the user's timing
correction. No emulator or server was launched for this pass.

The prior interpretation confused creation with delivery. Re-decoding the June16
main selected-character rows confirms that both Restoration and Dark Within
create reward item records with pending membership163/164. Only after Continue,
in the response to0068, do the same keys move to normal gear slots and the pending
slots clear. Summary00cd is not a redemption request.

Durable evidence:
`captures/ps3/analysis/20260912-mission-reconciliation/reward-delivery-timing.json`.
The source is `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
Restoration5341→5713 relocates163→55 and164→103. Dark Within51408→54781
relocates163→65 and164→95. The decoder fully consumes Dark Within54781 except
four padding bits. Restoration5713's early membership prefix is decoded but its
198-bit trailing remainder remains unresolved. No extracted game rows were added.

Implementation:

- Completion persists XP, an immutable item decision, and pending item identities.
  Pending references use163/164; results tiles retain the same identities.
- A new pending-award table survives restart and guards items against premature
  equip/move/delete. Existing already-delivered receipts remain unchanged.
- Main0068 after postgame or disconnected-activity recovery atomically moves the
  existing items to backpack/normal gear membership and clears pending references
  on the wire. Generic00cd and live pre-results0068 do not deliver rewards.
- Repeated completion/return cannot duplicate XP/items or restage delivered loot.
  A second-item collision rolls back the entire transfer. Full gear buckets leave
  the award pending; postmaster overflow is outside this change.
- Current gear ranges cover the demo's chest/primary rewards. No retail RNG,
  acquisition-notification ring reconstruction or live HUD verification is claimed.

Validation: focused DB and BAP tests passed, then `go test ./...` passed. Tests
exercise persistent pending recovery, mutation guards, partial-transfer rollback,
actual generated-request dispatch with a live postgame activity, summary versus
return timing, repeated return, late completion retry, XP invariance, and capacity.
