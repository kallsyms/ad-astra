# Mission combat statistics

Owned combat credit uses the typed incident subject and attacker/victim fields,
independently of encounter quota or fixed-actor destruction. The current kill
class requires tags 1484 and 1893, excludes 1662, and requires an attacker character
key equal to the nonzero player subject. Death credit requires1662 and the owned
victim. NPC destruction can finish a guarded encounter without increasing player
kill statistics; see `fixed-actor-terminal-admission.md`.

Combat serials are not unique across an entire mission. Will of Crota's retained
activity admitted a replacement C03 whose correlation changed from 369db679 to
50b79e57 while its service token and complete join identity stayed the same.
The replacement's combat serial restarted below the previous high-water.
Fourteen new owned terminal reports therefore produced only five new receipts
under the old `combat/socket/kind/serial` key: nine serials already belonged to
earlier kills. Independent raw packets, native schema decoding and the stopped
SQLite receipt chronology are preserved in
`captures/rpcs3/analysis/20261009-combat-admission-identity/native-serial-restart.json`.

Generated combat receipts now include the authenticated selection generation
and a digest of the first admitted C03 fixed prefix: correlation, service token
and the complete 80800c2d identity. The digest conceals account/hardware fields.
A repeated C03 acknowledgement can update the response correlation without
changing that core's saved receipt namespace. A reconnect repeating the same
admitted prefix uses the existing receipts; a fresh native admission separates
its restarted serials. Serial is an identity, not an ordering high-water, so
late reports are still eligible. The current admitted role, publication, token
and withdrawal guards reject retired reporters. The C03 constructor captures
the digest before publication; a generated core without it fails closed.
Legacy adapters without a generated core retain their existing receipt policy.

The production regression retains nine prior and fourteen renewed native C12
bodies unchanged. It checks all fourteen new credits, duplicate and reordered
delivery, reconnect with the same admission, old/closed role, wrong token and
withdrawn peer, plus immutable admission identity through an actual repeated
C03 acknowledgement and stable authenticated selection generation. It uses the
real Will script, persistent event receipts
and scoreboard publication; it does not assert mission completion or a native
pass for the new server build. Exact source, build, full BAP/game checks, pinned
staticcheck and the old-key negative control are recorded in
`captures/rpcs3/analysis/20261009-combat-admission-identity/validation.json`.

C12 has no decoded admission nonce. A fabricated old body submitted on a valid
new admission cannot be distinguished from a current report by this schema
alone. The C03 correlation is 32 bits; two distinct native admissions with the
same correlation, service token and complete identity would still collide.
No larger native lifetime discriminator is established. These limits do not
justify widening kill classification or assigning credit from quota alone.

## Shared campaign recipients

Authenticated campaign participants share one encounter runtime while retaining
separate account/character facades. The owned incident adapter stamps that
facade's participant identity; client incident fields cannot choose an investment
recipient. `participantStats` keeps personal kills, primary/precision kills, and
deaths. The existing `stats` field remains the common aggregate. An older solo
snapshot's counters migrate to its immutable runtime owner, even if the first
new report comes from a guest. Canonical death receipts still deduplicate ambient
and primary observations, and the admitted C03 digest separates equal combat
serials from different characters.

Combat XP commands retain the source participant through the shared outbox and
apply only to that character. Completion fanout uses each facade's own selected
investment stream, private receipt, quest state, and reward item identities.
Each Results scoreboard contains keyed personal statistics for the active roster,
with the local character first; only that character's row carries reward items.
Reward publication retains the complete player vector, and retained rewards are
matched by character key before changing roster order.

`game_participants` records the authenticated native admission. New guest awards
also require an eligible persisted completion or personal XP command issued
after admission; membership alone cannot authorize an unrelated grant. Departure
blocks new awards, while committed private receipts and their completion quest
decisions remain recoverable. Historical combat replay checks the original
event's participant, so a host cannot reinterpret guest evidence as its own.
The October 16 two-client Dark Within trial also checked these boundaries with
actual gameplay: the host earned one kill and one death, the guest two kills and
one death, and the shared aggregate was three kills and two deaths. Both earned
their own completion awards. The guest displayed Results in the ordinary run;
after a host emulator stall, a reviewed continuation of the exact completed
runtime displayed both personal scoreboards and returned the party to orbit.
The continuation presents existing receipts rather than replaying combat or
granting completion again. Evidence and independent persistence checks are in
`progress_logs/2026-10-15-fireteam-private-progression.md` and
`captures/rpcs3/analysis/20261016-fireteam-earned-postgame-native/`.
