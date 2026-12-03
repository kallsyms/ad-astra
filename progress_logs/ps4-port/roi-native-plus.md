# 2026-12-01: private multiplayer permission boundary

The ordinary Wretched Eye and Wrath Director selections reached a PlayStation
Plus upgrade prompt after both source-qualified local DLC grants had been
consumed. Campaign's independent
[wire receipt](roi-wretched-native-offer-receipt.json) confirms the RoI and
Taken King account flags were present and true. Strike retained the actual
[prompt](roi-strike-native-plus-requirement.png) and performed a second run
with only the supported `Log.filter='Lib.NpManager:debug'` setting.

That run observed `sceNpCheckPlus` request `0x20000002`, features 1, reaching
the emulator's authenticated private-shadNet authorization branch. Its async
poll returned status 0 and result 0, followed by ordinary request deletion.
The public SDK lines and hashes are retained in
[strike's observation](roi-strike-native-plus-observation.json).

The [exact build-56578 source contract](roi-native-plus-contract.json) resolves
the remaining SDK questions. This title imports `sceNpCheckPlus`; it does
**not** import `sceNpIsPlusMember`. The latter's false stub therefore does not
establish the cause. Native wrapper `00247950` supplies size 56, features 1,
zero reserved bytes and the user ID to the CheckPlus import. The generic async
runner passes the result buffer at task +`2c`. It interprets poll return 1 as
pending, 0 as complete, and reads the separate result word before state 3.
Consumer `002476b0` reads the result's first byte and sets platform-user flag
bits 14 and 15 when authorization is true. Query `002457f0` reads bit 15.

With the parent and strike's coordination, a bounded read-only observation of
the same healthy test process verified those exact source function bytes at
guest image base `00400000`. The [normalized receipt](roi-native-plus-observation.json)
contains one allocated platform-user row: authorization true, task state 3,
error 0, processed true, feature bits 14 and 15 true, and online true. Its
identity equals the game's current platform identity, and its controller
equals the current primary controller. Only equality was emitted; no identity,
credential or entitlement-key bytes were recorded. The process memory file
was opened `O_RDONLY`; no guest code was invoked and no controller input was
sent.

This establishes the private SDK result and native local consumer. It does not
explain the later Director prompt. No Plus subscription setting was found in
the private profile/provider, and these results do not justify changing SDK
permission returns, purchases, account offers or the game's access checks.
The next source boundary is the actual menu/account permission decision.

Reproduce only on the explicitly owned, current Linux trial:

```sh
python3 tools/ps4/np_plus_observe.py OWNED_HOST_PID \
  --image PRIVATE_BUILD_56578_ELF --output PUBLIC_BOOLEAN_RECEIPT.json
```

The observer pins process name/start time and native roots, checks three exact
source spans, and emits fixed booleans/status plus identity equality. An initial
attempt at an unmapped RVA failed without a read result; the qualified image
base and corrected source-derived global address are explicit in the tool.
The tool passed Python compilation and ran successfully against the retained
strike-owned process. No services or profile permission state were changed in
this analysis lane.
