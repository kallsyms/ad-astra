# 2026-12-02 — same-bubble native travel in The Wretched Eye

The disposable shadPS4 Hunter launched ordinary Wretched Eye at the bridge on
slice 24. Its private test server requested another installed spawn group on
that same slice through the existing mission-load publisher. The game moved
the Guardian from the yellow-truck shoulder to the snowy lane under the bridge.
The player could walk, fire the equipped weapon and approach live enemies after
travel. The four images show the original location, the first destination,
ordinary weapon fire and the later bridge approach.
[Native screenshots](roi-authored-travel-native-bridge.jpg)

| UTC | Current slice | Spawn hash | Load goal phase | Mission revision |
| --- | ---: | --- | ---: | ---: |
| 22:28:40.756 | 24 | `811c9dc5` | 2 | 226 |
| 22:28:40.984 | −1 | `811c9dc5` | 2 | 226 |
| 22:28:41.890 | 24 | `a5c3b8a2` | 2 | 226 |
| 22:28:42.117 | 24 | `a5c3b8a2` | 3 | 226 |
| 22:28:43.703 | 24 | `a5c3b8a2` | 0 | 226 |

The same activity session and instance served the entire load. The extracted
before and after state summaries compared equal, including checkpoint rows,
recent events and the `approach` objective. These samples measure 2.947 seconds
from the first observed travel goal to its clearance. Subsequent gameplay
continued to publish bridge squad observations. The disposable Guardian
eventually returned to orbit under its normal inactivity watchdog.

This test establishes fast travel to named authored spawn groups. It does
not establish arbitrary XYZ placement or a mission objective earned after
the hop. Travel to a group before a gate, then interact or cross normally
and verify a fresh receipt for that gate. The publicly documented comparison
uses a mock activity client and illustrates the separate current/target load
handshake. [Public host travel test](https://github.com/p3n1cillin/d1reimagined-source/blob/main/server/test_bap_teleport_delta.py)
