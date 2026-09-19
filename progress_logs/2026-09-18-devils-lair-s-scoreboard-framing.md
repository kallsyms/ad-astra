# S checkpoint: scoreboard trailer hides the final timer

Trial S (`938e55e`) initialized every loaded resource except lifetime_timer.
Actual reset frames1004/1026 contain179 records; the final two are generated
scoreboard15:0 (declared863 bits) and timer17:2 (228 bits). Timer bytes are valid.

Static decoding of the actual S scoreboard with clean PS3 1.24 schema808008d0
consumes **862 bits**. Its root at011fe8b8 has six fields; the generated player
vector,23 statistics, empty rewards, solo team and absent roots2..5 end there.
The builder erroneously appends another zero as “no sensed state,” although
this resource has no sensed schema. The actual timer independently consumes
228/228 bits under schema80800725.

Native consumer001df644 calls the auth decoder at001df850. When the sensed
schema is−1,001df880/884 skips sensed decoding and returns to the next record
presence bit at001df6a8. It does not seek to the advertised record length after
a successful known-schema decode. Consequently the extra scoreboard zero ends
the entire stream before its final timer. Earlier Guardian usage sent these
records separately, where the extra zero looked like the stream terminator.

Remove only that unsupported shared-builder bit. The sequential regression
follows the typed schema's actual position, checks862 consumed/advertised bits,
then reads the following timer header and228-bit body. Identity,23 statistics,
team state and the timer itself are unchanged. Existing Guardian and checkpoint
roster/player/session focused tests pass (2.816s). No live controls or writes.

The Python static decoder has a separate limitation with the richer native9799
scoreboard's nested team statistics (it does not consume the complete1662-bit
record). This is **not** used as an exact native full-record comparator. The
unambiguous generated shape, absent sensed schema and native branch establish
this fix. Compact provenance and clean ELF hash are in
`devils-lair-20260918-evidence/checkpoint-s-scoreboard-framing.json`; live client
manifest is `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
