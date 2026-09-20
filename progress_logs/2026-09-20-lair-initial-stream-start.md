# Y Lair initializer stream gate — 2026-09-20

Y reached Current168 after defeating Walker, but remained `reach_lair` in the
script. The [normalized receipt](devils-lair-20260918-evidence/lair-y-stream-start.json)
preserves exact outgoing initializer payloads, framing, and the read-only loaded
resource catalog. Server source was8e4a393, using the custom RPCS3 and
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The working Blast initializer6466 has epoch0, sequence26860 and stream-start
true. Lair8843 has epoch0, sequence36031 and stream-start **false**. Both follow
the same source-slot withdrawal/reacquisition pattern. All44 Lair records are
included, yet all44 loaded resources remain `initial_pending=true`,
`update_pending=false`. This includes the eight neutral sequence globals added
after W: that roster repair was necessary but did not fix this separate gate.
The primary trace snapshot decoded3559 C06 batches without errors and contained
no Lair registry reports. No arrival was forced.

Clean 1.24 ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`:
consumer001df644 reads stream-start at001df674. True sets manager+614 at001df684;
false with that byte zero exits at001df690→001dfe48, before even the first record
present bit at001df6a8. This explains an entire correctly populated initializer
being ignored. The first Lair record, filter38, is a valid two-bit
reset=true/auth-body=false constructor without a sensed schema; the finding
does not depend on interpreting its declared extent as a seek operation.

Change only `devilsSepiksScene` bit41 to true, matching native Blast8770 and
opening the new scene stream. Keep effect headers, ownership, clocks, record
payloads, arrival readiness and encounter gates unchanged. `sensorResponse`
rewrites epoch/sequence and preserves this bit. This is a native consumer-backed
correction; its live recovery result is still pending.

The new regression fails against current root source specifically on the Lair
start bit, while native8770 passes. After the fix, focused Sepiks/Blast tests
pass in isolated a7950x RAM. It checks the exact42-bit header, all44 unchanged
constructors/order, and actual `readySceneResponses` epoch/sequence rewriting.
Full BAP tests passed15.706s and game tests passed1.447s on the current root
source plus this patch, without the held Sepiks routing candidate.
Catalog access checked PID/start/UUID before and after and performed no controls,
pause, memory writes or server changes.
