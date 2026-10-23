# Complete story presentation inventory

The inventory covers all 39 activities in the current coordination ledger. Every
catalogue was resolved and its SHA256 recorded. It enumerates families 5, 6, 11
and 40 without a name filter, preserving registry, index, schemas and every
map/state/resource scope. Other-family counts are retained for comparison.

- `summary.json` provides per-activity counts and every F11 identity.
- `full-presentation-inventory.json.gz` preserves all scoped presentation rows.
- `reusable-remote-paths.json` names verified existing source exports on a3950x.

Ten activities contain twelve F11 controllers: Coming War, Cayde's Stash, The
Dreadnaught, Enemy of My Enemy, Lost to Light, Promethean Code, Last Rites,
Regicide, Shadow Call and Dread Patrol. Dread Patrol contains three, including
quest and patrol-prefab paths requiring separate ownership. Catalogue presence
does not establish ordinary-mission activation. Ishtar Collective has 315 F5
controllers and no F6/F11/F40; much of that catalogue is shared Venus content.

The older complete-v2 sequence graph is useful for F5 sequence/audio joins; it
does not replace this complete family inventory. Resolve F11 configuration and
bank paths separately, following the already reviewed five-strike examples and
native contract under `progress_logs/2026-10-22-music-trigger-pass/`.

Reusable tools on a3950x:

```
FFmpeg: /tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2
vgmstream: /tmp/d1-audio-matching-20261021/vgmstream-bin/vgmstream-cli
audfprint: /tmp/d1-audio-matching-20261021/audfprint
Python dependencies: /tmp/d1-audio-matching-20261021/python-libs
```

Set `PYTHONPATH` to the dependency directory and audfprint source directory for
the existing repo matcher. Executables are not necessarily on noninteractive
PATH. On this host, acquisition needs IPv4: `curl -4` and yt-dlp
`--force-ipv4` work where default Python HTTP can hang. Confirm the yt-dlp
executable/module location before using it; the matcher Python environment does
not imply a downloader installation.

Reuse existing media in place. All new bulk media, WAVs, frames and extracts
belong under the NAS root in the remote-path receipt. Copy the extractor and its
compression libraries into owned scratch before extraction to avoid its mutable
cache. Do not use old validated-manifest-package symlinks. This shared preparation
does not decode media or claim playback, variant parity or runtime ownership.

Validation checked all 39 recorded catalogue hashes against the current files,
resolved every coordination row and checked every F11 cardinality against its
complete controller list.
