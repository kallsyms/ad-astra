# Warmind I: complete client sensor-batch audit

The full isolated I trace was decoded through the server's DecodeStorySense
and DecodeStoryIncident implementations, including every record in each batch.
This was a read-only audit; the emulator remained under the owning agent's
control. Raw trace and temporary decoder output remain ignored run evidence.

553 C06 batches contained843 successfully decoded records:598 family1,
19 family2,169 family3,35 family4, and22 family12. Four batches failed on
unsupported family28, at frames364,468,557,2290; all preceded the second-room
placement and controller trials. Six incident messages decoded successfully.

Object96268dc5:4:43 and44 both appeared in the initial frame1252. First scan44
produced actual Ghost incidents2934/2805 at frames2047/2048, then sensor
sequence2 at2049 and sequence3 at2053. There was no subsequent43 sensor update
and no subsequent Ghost incident, including during the real visible second
prompt and repeated Square holds. No decoding failure occurred after the
second-room placement. This excludes a hidden later record in a mixed batch
as the cause of the missing second objective advancement in I.

The blue hologram/nearby entity targeted by the read-only aim probe was not
identified as an enemy and was not fired on. The next comparison concerns
omitted native post-first-scan object/cage lifecycle stages, not a synthetic
mission completion or assumed enemy kill.
