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
