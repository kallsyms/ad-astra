# December 2, 2026 UTC · Site 6 continuous sprint

The rev160 trial uses a unified shadPS4 input config with keyboard-as-keyboard and background controller input both disabled. Its exact `default.ini` maps W to full forward, X to L3, J/L to right-stick yaw, S to reverse and N to Cross. `global.ini` has no overrides for these functions. A read-only XKB query on the trial display confirmed the corresponding W/X/J/L/N physical keys. The shadPS4 pad enum identifies L3 as `0x00000002`. The native controller sample matched build ID `e20be73b382acc8b44b5c659a1df145f3956114d`, checked the selected controller pool and single opened handle, and observed a neutral pad with no overlay capture.

The original `native-escape.py` and `hall-sprint-tap.py` ran a separate command for each 0.22–5.05-second burst. Each burst released W and set out again with a 140 ms forward lead and a 120 ms X tap. The short uphill rev160 samples moved at 2.57, 3.87 and 3.63 map units/s with approximately 0.20 seconds of command overhead per pulse. The later native hall receipt also recorded several same-floor bursts around 3.1–3.5 units/s. The currently annotated collision route to the first interior point of the exit volume measures 255.34 horizontal map units. It would take 73.0 seconds at 3.5 units/s. The 60-second escape requires an average of 4.26 units/s including steering, the doorway and the lips. The [retail timing record](roi-tomb-chamber-source.md#countdown-route-and-retry) still supports a 60-second window. The inspected renderer profile's vblank setting is 60 Hz, which supplies no observed gameplay frame rate or evidence of a different retail clock.

The separate X11 worker retains W while the driver adds and releases X or steers with J/L. The worker checks existing focus and the emulator PID and never focuses a window itself. Both sides enforce a bounded monotonic deadline. Loss of host commands for 280 ms, input pipe closure, focus loss or a signal releases held keys. The host checks the stable controller lease inode, trial container mount, process start, explicit Guardian body, the selected activity socket and Current152/hash, the opened native pad and the actual game phase and deadline. It opens memory and the server database read-only. The established adjacent 152→64 preload can remain pending while Current stays 152. The first native exit transition is `replicator-destroyed` with an earned `escape-explosion` stage.

The native field-of-view sample comes from the owned camera observer's scalar at `+0x4ac`. Pristine 56578 getter `008f4765` returns that field through the 1–150° radian validator and the projection uses half the angle at `008ef65d`. The tool checks both live instructions before reading. A passive rev160 sample was 80.0°. Both the actual L3 bit and the steady velocity comparison are needed to distinguish the input from sustained acceleration. FOV change is an additional observable. The prior Lift pass on the sloped inner-vault approach produced ordinary displacement without a qualified flat-floor pace benefit.

## Optional pre-scan calibration

On the previously walked straight hall near `(116,962,-297.54)`, face −45° down the hall toward `(130,948,-297.54)`. The command takes two 1.65-second samples, W alone and W with a single L3 tap, and uses ordinary reverse after each. It requires approximately 20 units of known straight floor ahead. Refresh PID, body, trace, and Current from the owned trial. The local Linux host lets the trial owner use `sudo -n` to open process memory read-only.

```sh
sudo -n python3 -B ../tomb-sprint-audit/tools/ps4/tomb_sprint.py \
  calibrate HOST_PID CLIENT_CONTAINER "$PWD/trial" "$ACTIVITY_TRACE" \
  --start-ticks HOST_START_TICKS --body BODY --current-hash CURRENT_HASH \
  --state-db "$PWD/state/game.sqlite" --instance INSTANCE \
  --start=116,962,-297.54 --goal=130,948,-297.54 \
  --output "$PWD/state/continuous-sprint-calibration-NEW.jsonl"
```

## Arm for the final escape

From the owned trial root, arm after the Remnants are earned and the real final scan prompt appears. Stand within 2.2 units of the first route point `(19,1060,-297.192)`. Use the normal scan interaction separately. Arming waits without a controller lease while the operator scans. It starts steering only after observing the genuine earned escape state and original absolute deadline, and after the scan controller releases its lease. Omit `--wait-for-scan` if the escape is already active. Use the scoped collision-route artifact on the trial host and stop at its first inside row `(199.5,881.5,-297.692)`. Keep the raw activity trace and native capture for outcome review.

```sh
sudo -n python3 -B ../tomb-sprint-audit/tools/ps4/tomb_sprint.py \
  follow HOST_PID CLIENT_CONTAINER "$PWD/trial" "$ACTIVITY_TRACE" \
  --start-ticks HOST_START_TICKS --body BODY --current-hash CURRENT_HASH \
  --state-db "$PWD/state/game.sqlite" --instance INSTANCE \
  --route "$PWD/escape-source-route.json" --wait-for-scan 80 \
  --output "$PWD/state/continuous-escape-NEW.jsonl"
```

The private operator copy is on a3950x under `~/d1-ps4-tomb-20261202/tomb-sprint-audit`. Offline tests exercise uninterrupted W during X and steering, focus loss, heartbeat and deadline release, native pad decoding and route guards. The active trial received no inputs from this preparation. Continuous native pace and full escape remain operator observations.
