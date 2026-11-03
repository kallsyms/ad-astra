2026-10-31: Cinematic partial-activation reconnect correction

The independent reproduction exposed a server defect after a partial cinematic
activation write: a normal leased replacement reframed the activation sample
from 22 to 26 while retained feedback and ownership still described 22. The
unchanged-production controls reproduce this failure with no feedback and with
Started, Ended and Retired feedback. The retained
`baseline-reproduction055.json` records the exact failed states and source hashes.

The correction fixes the activation sample on the command's first preparation
and retains its complete prepared authority separately from desired feedback.
After the activation's whole-write receipt, a replacement must finish fresh
admission and match that complete authority before ownership transfers. The
four-case regression checks actual replacement publications, Ready-only refusal,
fresh F12 Started acknowledgement, retained feedback and once-only retirement.
`correction-review055.md` describes the minimal three-production-file change;
the fourth owned file contains the permanent regression.

Remote validation passed the complete BAP and bapwire suites on immutable
source006 with the correction: 9,285 tests and subtests, two packages, no failures
or skips. The final007 participation delta changes seven files' local names,
diagnostics and comments. On those final bytes, the cinematic tests and the
seven selected participation methods passed 76 tests and subtests. Pinned
staticcheck v0.8.1 for both packages and the server build also passed. The first
staticcheck attempt encountered an overlay loader mismatch; its output remains
retained, and the successful run used a plain tree with all 2,551 input hashes
verified. The original complete suite was not repeated solely for that cosmetic
delta.

`validation055.json` holds exact command, input, output, archive and binary
hashes. The source archive, every attempt's log, execution receipts and unlaunched
binary were copied to the NFS archive and re-read for size and SHA-256 validation.
The local 2,551 source inputs also still matched the final manifest. The four
owned Go files are formatted and their diff passes whitespace checks.

This is serving/writer package validation, not a new native gameplay trial or
full repository CI. The existing owner, core, sensor, serial, scene and exact
authority guards remain. Unknown48 is not used as command authorization, and a
delayed previous-command incident with a fresh serial remains a correlation
limit. No emulator was controlled, binary launched, root ledger changed,
commit created or push performed.
