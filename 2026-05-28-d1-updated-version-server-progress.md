# Destiny 1 Preservation Progress Notes - Updated Version + PS3 Capture

Date: 2026-05-28

This note records the state reached after switching from the older/beta-oriented local setup to the updated PS3-installed version, using real console captures as grounding data. It is intentionally written from the current working context only; no fresh code or database inspection was performed while creating this note.

## High-Level Result

The effort moved from mostly manual reverse engineering against an older local build toward a grounded workflow using:

- A real PS3 on custom firmware.
- A patched Destiny EBOOT that permits TLS interception for sign-on.
- A Mac bridge/DNS/MITM/sniffing setup for live traffic capture.
- Real in-game captures from the updated Destiny install.
- Updated local game assets mirrored from the PS3 so RPCS3 can run the same visible version as the console.
- Decrypted/auth-related capture material that can now be used to compare expected backend behavior against the current server implementation.

The most important shift is that we are no longer guessing purely from static RE and emulator behavior. We now have real network observations from a console that successfully reached in-game state.

## PS3 Binary / EBOOT Work

The installed PS3 binary was pulled from the console and compared against the local ELF. After the console forced an update, the updated `EBOOT.BIN` was pulled again and treated as the relevant baseline.

The clean updated PS3 EBOOT was preserved at:

- `.d1/ps3-capture/EBOOT.BIN.original.ps3`

The patched EBOOT flow went through several failed signing/package formats before landing on the approach that worked on the Evilnat 4.93 PEX console. The important finding was that simply replacing the binary with several generated NPDRM/FSELF variants caused launch failures, including:

- `80010007`
- `80029534`
- `80029530`

The working path required using the console-specific klicense-derived flow rather than assuming generic debug/self signing would be accepted out of the box.

The final practical outcome:

- The clean EBOOT can be restored from `.d1/ps3-capture/EBOOT.BIN.original.ps3`.
- The updated pristine EBOOT was unpacked into an ELF suitable for Ghidra loading.
- The local RPCS3/game install was brought into alignment with the PS3-updated version, with the visible check being that the first launch screen should show The Taken King branding/art rather than the old beta screen.

## TLS / Capture Tooling

A minimal patching approach was created for the game ELF/EBOOT to allow MITM of the sign-on TLS path, either by embedding a test CA or disabling validation at the relevant certificate verification point.

A capture script was also created to coordinate the live network run. Its responsibilities were:

- Run MITM tooling for sign-on HTTPS.
- Record decrypted request/response material from the MITM path.
- Run local DNS so selected Destiny/Bungie/Auth domains resolve to the capture host.
- Run packet capture on the bridge interface.
- Preserve enough raw material to correlate decrypted auth responses with encrypted/raw game traffic afterward.

The intended physical/network setup was:

- Mac bridges USB Ethernet to the normal network.
- PS3 connects through the USB Ethernet adapter.
- PS3 uses the Mac as DNS.
- The capture interface is `bridge1`.

One early run succeeded in MITMing sign-on but then hit `marionberry` after progressing through several launch stages. The likely cause was DNS interception of NAT/STUN-related hosts that should not have been hijacked. The capture path was then adjusted conceptually to stop hijacking STUN, since STUN/NAT traversal is not necessary for the sign-on/key capture objective and interfering with it can break game connectivity.

## Captures

Relevant runs called out during the work:

- `20260527-001836`
- `20260527-002932`

The first post-MITM captures showed successful token-pair extraction/sign-on material, but initial decrypt attempts did not show expected BAP frame records or Demonware `210` records.

The later investigation found that this was not because there was no useful traffic. The parser/decryptor expectations were too narrow or misaligned with the actual captured transport. After correction, decrypted packets were recovered from a real in-game capture.

This is a major milestone: there is now real decrypted game/backend traffic to compare against the server’s synthetic responses and against the old manual RE assumptions.

## Decryption / Protocol Understanding

The working model remains:

- Sign-on/auth traffic is TLS-protected and can be MITMed once certificate validation is patched.
- Demonware and BAP traffic rely on symmetric crypto.
- Capturing the decrypted sign-on exchange gives access to token/key material needed to build a post-fact decryptor for the raw captured traffic.

The decryptor task was to take:

- A pcap.
- Recorded decrypted HTTPS sign-on request/response material.

And produce decrypted higher-level traffic records from the game session.

The important accomplishment is that the pipeline progressed from "no BAP/Demonware records found" to recovered decrypted packets from a real console run. That gives the server work a concrete target instead of relying only on static inference.

## Server Direction

The active objective before this note was to resume work toward getting the replacement server far enough that the updated game can show the character selection screen.

The previous RE work had been stuck around a repeated stage boundary, with the agent iterating locally without enough external truth to know whether the server responses, encryption/session setup, or packet framing were wrong. The PS3 capture work changes that: the next server changes should be driven by comparing real decrypted launch/session traffic against the current server’s behavior.

Because offsets changed in the updated build, old Ghidra annotations and address references should be treated as structurally useful but not directly valid. The broad program structure is expected to remain recognizable, but updated offsets must be rediscovered in the new ELF.

## Verification / Safety Notes

The "verifying content" screen was considered as a potential risk because it could have been hashing or validating the modified executable. Based on the state reached here, there was no clear indication from the capture work that this screen was detecting the patched EBOOT or causing an immediate account-safety response. The game was able to proceed into real network flow with the patched setup.

That said, do not assume this proves there is no binary/content integrity validation. The safer interpretation is narrower:

- The patched binary was accepted well enough to launch and perform sign-on.
- The observed "verifying content" phase did not obviously block the run.
- Further claims about ban risk or complete integrity behavior would require more targeted evidence.

## Practical Next Steps

The next productive phase should be driven by the real decrypted capture rather than more blind static RE.

Recommended order:

1. Normalize the decrypted capture into an easy-to-diff transcript of request/response records.
2. Run the local server/RPCS3 updated build and capture the equivalent launch flow.
3. Diff the real PS3 flow against the local server flow at the first meaningful divergence.
4. Patch server behavior to match the real flow one boundary at a time.
5. Use updated-build Ghidra only to answer specific questions raised by the diff, not as the primary exploration loop.

Pure RE is still useful, but it should now be subordinate to capture-guided protocol reconstruction. The blocker was not a lack of time spent staring at code; it was lack of grounded examples for the exact updated client/backend exchange.

