# Ordinary Zavala action and post-leave cleanup correction

The equipment visual-semantics lane used its owned a7950x row 2 client and
normal frozen c3fa server to observe the existing Talk to Zavala quest. No quest,
history, grant or reward fixture was added. The source was the stopped level-20
Titan DB with quest key `60000019d457b332`, raw kind 38772, selected slot 279.
The offline read-only inspector found the exact `9/28/0/113` binding eligible
and left every table unchanged. Focused existing parser/transaction tests passed.

The first ordinary Tower admission stayed on identical flight images and sent
no vendor action. It was closed as setup-only evidence. One unchanged retry
admitted normally. A single Luna fast/low conversation handled the Vanguard
approach; its wrong Cayde dialog was dismissed without an action. The supervisor
then opened the actual Zavala dialog and recorded **Talk to Zavala / Accept
Titan Gear**, followed by the **Mark of Lost Charge** tooltip and **X Acquire**.
Exactly one Acquire input was sent.

Original trace frames 1852/1853/1854 show the native `0x0388` request, complete
inventory publication and success completion in that order. The request is
`038889801c80008000007100`, context 317: Vendor 9, Event 28, Action 0, Sale 113.
The DB claim retired the old quest and granted Mark key `60000019d457b346`.
The prepared level also normally completed the intermediate Reach Level 4 step;
the final quest was `60000019d457b348` and native value 36 was 400. This is
automatic settlement, not an earned-progression claim. Existing item rows held.

The immediate post-action image was **Pony**. Later frames 1861/1865/1867 show
the server's whole-written entity claim, the client's leave, and a valid purge
whose nonempty entity mask exactly matches that claim. The server rejected the
purge because `terminalDepartedEntityPurge` required a completing Story in
Results. Current main contained the same branch as the frozen serving source.
The later rejection does not establish why the client first chose to leave.

Root authorized a narrow shared correction in the departure, leave and entity
authority code. It retains immutable own-source claim values only from committed
release state, attaches them only after successful leave, and consumes matching
terminal cleanup without publication or restored authority. Existing Results
behavior remains separate. Tests cover the complete captured bodies, queued and
failed writes, failed leave, detached snapshot mutation, duplicates, source/kind/
mask changes, stale ownership and replacement admission. The 41 focused test
functions and five race-tested functions passed. The private production-fix
binary is `bc983239e6d90cc9cfc3d801cd852562bce58576eacbcf1674e2c0abb62f2076`.
No production test flag, serving hook, commit or push was added.

An ordinary reconnect from the closed post-commit DB displayed the carried
**Mark of Lost Charge** tooltip. Its full original 155-byte item body exactly
matched the action publication; complete selected membership contained the same
key in slot 85. Seven relevant DB tables held. No vendor, equip or dismantle
request was sent. This confirms persistence and readable inventory, not dynamic
execution of the fixed `C1a` tail or completed reward UI in the failed lifetime.
Both owned containers were stopped, all five temporary global inputs restored,
and the GPU window handed back to presentation.

The custom client remained RPCN34 fe2, Vulkan and LLVM for both processors, with
quoted Null audio. The boot ELF used
[the existing signed-manifest patch record](patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
No host, audio or emulator cause is inferred from the first admission stall.

Durable compact evidence:

- [Owner result and exact scope](2026-10-26-visual-semantics/equipment/eq-zavala-vendor-event-001-result.json).
- [Original run seal](2026-10-26-visual-semantics/equipment/re-zavala-vendor-event-001/seal-verification001.json): 374 files on NAS, manifest `d3c6d18ce559948e39c026011992b83ac3785e3f12ab26348ed0392e2bd2b6ca`.
- [Source defect finding](2026-10-26-visual-semantics/equipment/re-zavala-vendor-event-001/cleanup-source-finding001.json) and [exact correction/check receipt](2026-10-26-visual-semantics/equipment/re-zavala-vendor-event-001/departure-cleanup-build-receipt001.json).
- [Closed readback](2026-10-26-visual-semantics/equipment/re-zavala-vendor-event-001/closed-readback-receipt001.json) and [complete native item/membership join](2026-10-26-visual-semantics/equipment/re-zavala-vendor-event-001/native-readback-receipt001.json).
