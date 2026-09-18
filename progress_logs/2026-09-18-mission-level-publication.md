# Mission earned-level publication — September 18, 2026

Restoration Q completed normally and persisted level15, while its result and
Orbit cards retained level14. The only outgoing gameplay-character level fields
in Q were launch frame49 at1789717313.806569, connection0: integer14 and both
fractional fields14.8823338. Mission XP/quest/completion published investment
progressions and selected display metadata, but never refreshed the separate
p0 gameplay-character cache. Continue itself worked with the established
four-second Triangle hold; it was not a server gate defect.

Native June16 main3165,3193 and subsequent combat awards publish p0
`30d274d2`, schema808017fd root3.1/2 and root4.0. Main5331 after the quest award
publishes fractional3.312; main5340 after mission XP publishes3.672. These
refreshes are independent of selected investment progression notifications.
The compact evidence is
`mission-completion-20260917-evidence/mission-level-publication.json`.

The fix adds a shared owned-main helper to the existing mission combat XP,
mission quest advancement, and completion publication batches. It builds a
fresh sparse p0 body from persisted character level and progression counters.
It includes integer level for recovery from a missed earlier publication,
fractional levels, and display fraction. It adds no activity/session, Light,
equipment or appearance state. Existing central world-metadata projection may
also refresh the owned Grimoire/emblem members of the same display structure;
this change does not alter that behavior.

Retries regenerate current DB values and allocate the existing monotonic p0
resource sequence. They do not award XP again or restore the receipt's old
level. This is same-path publication, not a reconnect or unsolicited roster
refresh mechanism. Character selection cards continue to use their existing
DB-generated roster response.

Validation: the pure sparse float/display body matches native frame3165
byte-for-byte after omitting our deliberate integer-level refresh. Tests also
cover committed level crossing, duplicate award retry, newer XP followed by an
old receipt retry, foreign-character rejection, and absent unrelated fields.
Full BAP tests passed16.6s before the additional old-receipt assertion; focused
level tests passed afterward. No client controls or live state were changed.
