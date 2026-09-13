# 2026-09-11: continuous Guardian intro recording

Requested demo: replay the 24 measured hops through A Guardian Rises to the
first usable rifle, pause at least three seconds at every destination, retain
all controller movement, and add test shots. Scope remains the first weapon,
not full mission completion.

Added `tools/rpcs3_record_guardian_intro.py`. It wraps the existing route runner,
prepends a three-second wait after each relocation, preserves every existing
controller action and longer dwell, and records the full in-world sequence
without cuts or speed changes. After the route's first shot it sends two more
short trigger presses and checks ammunition decreases. A focused test checks all 24 hops,
action preservation, dwell minima, and that the original route is unchanged.

Run setup: fresh `guardian-intro` DB/server, deterministic
`tools/rpcs3_guardian_intro.py` startup, remote headless custom RPCS3 on
`a7950x` in container `d1-bubble-20260910b`, Xvfb `:99` at 1280×720. This uses
the current database-generated roster implementation. The client ELF is
`EBOOT.1.24.signon8443.signedmanifest.elf`; provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Remote RPCS3 binary SHA256:
`4e8bd1020965cb16fbced0326bc745af007c7ed02e6309d8744b7ed965cca6cd`.

Audio had been disabled. Saved the original emulator config, changed the Audio
Renderer from Null to Cubeb for this run, and created a dedicated host Pulse
sink with `pactl load-module module-null-sink sink_name=d1_intro_recording`.
A temporary `module-native-protocol-tcp` listener bound only to 127.0.0.1:47139
allows this host-networked container to reach the sink. Launch RPCS3 with
`PULSE_SERVER=tcp:127.0.0.1:47139` and `PULSE_SINK=d1_intro_recording`, and record
`d1_intro_recording.monitor`. A three-second preflight audio sample measured
mean -31.1 dB and peak -13.9 dB; combined X11/audio FFmpeg capture also passed.
The dedicated sink excludes other applications and microphones.

FFmpeg records 30 fps H.264 CRF 18 with the veryfast preset and stereo AAC,
initially into MKV, then remuxes to MP4 with faststart. Large video, encoder
logs, per-hop screenshots, and traces stay in ignored per-run state. The
tracked wrapper and route are the reproducible artifacts.

Result: the 24-hop route passed in 425.73 seconds. The MP4 is 440.70 seconds
(7:20.70), 1280×720, approximately 30 fps, stereo 48 kHz AAC, 63,160,701 bytes.
SHA256: `d8363afd671fc7439b6d24f1e31c28bb381757118e1f65d9ed770a4b25cf0555`.
Full-file FFmpeg decoding completed with no errors. The firing section has
non-silent audio (mean -28.4 dB, peak -7.6 dB); extracted video frames show
muzzle flashes, cartridge ejection, impacts, and the counter decrementing.
Every route input was retained with pauses before movement and at destinations.

The pickup incident preceded the weapon publication and the DB contained the
equipped Khvostov. The visible loaded counter went 25 → 24 → 23 → 21 across
three trigger presses. The original wrapper incorrectly required exactly one
round per press, so its raw summary reports a failed last-shot check. Inspection
confirmed a two-round burst from the automatic rifle, not a gameplay failure.
The wrapper now accepts a readable decrease of one to three rounds per short
press; tests reject unchanged/increasing counts and malformed OCR. Both focused
tests pass. The raw run summary is retained alongside a separate reviewed result.

Local deliverable: `.d1/runlogs/guardian-video-a/movie/a-guardian-rises.mp4`.
This large ignored output is not a durable documentation dependency; regenerate
with the tracked wrapper and route. Emulator and this run's server were stopped,
the original emulator config restored byte-for-byte, and both temporary Pulse
modules removed. No gameplay/server implementation changes were needed for
this recording.
