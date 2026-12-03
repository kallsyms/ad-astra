# 2026-12-02 — Orbis authored same-slice travel

The disposable Wretched Eye trial demonstrated two native loads within
Forgotten Pass, Current 24. The active activity and persisted revision 226
survived the first load. The Guardian showed ordinary movement and actual
weapon fire after travel. Enemies activated on the bridge. A later ordinary
idle departure returned the Guardian to Orbit. The trial established physical
insertion and collision. Passage through a later objective boundary after a
hop still needs a live trial.

| Native evidence | First load | Second load |
| --- | --- | --- |
| Current before withdrawal | 24 / `811c9dc5` | 24 / `a5c3b8a2` |
| C15 Current −1 with Requested 24 | Frame 392 / `a5c3b8a2` | Frame 966 / `745596fb` |
| C1A and S18 purge | Frames 395–396 | Frames 969–970 |
| C15 Current 24 | Frame 404 / `a5c3b8a2` | Frame 974 / `745596fb` |
| F12 Ready+Started, living, sequence 1 | Frame 412 | Frame 982 |
| F1 sequence 1 after return | Frame 414 | Frame 984 |

Both loads kept C06 epoch 0. The latest F12 alive report before the first
hop had sequence 2. Each returned player manager started at sequence 1 and
reported sequence 3 shortly afterward. Current stayed valid while the client
advertised a Requested neighbor before each hop. The transport fence uses a
successful load write, the exact same-admission withdrawal and Requested
group, the successful purge acknowledgement, and the exact new Current.
It retires the previous scene observations and native allocation proofs while
retaining the existing authority and game facts. Campaign object, monitor, and
Ghost-link events retain a monotonic reducer sequence across the local
observation boundary. The native counter and epoch remain in the original
report. F4, F28 and F63 used the offline controls since the two Wretched
windows contained no reports from those families.

The tagged selector joins the installed map spawn groups to exact Director selection, catalog,
settled Current and earned stage. Foundry's closest compact group is about
85 m from pad 39. The Nest exit group overlaps the real exit trigger. The
Siege wall group overlaps start and progression volumes. Map4's generic
group spans disconnected approaches. Those entries are excluded. Battery
`95214d41` is roughly 48 m from gun 3 and requires native Battery ingress
and the earned fortifications approach. Retained Tomb chamber recovery
`3e774ad3` independently landed during earned phase 7 before actual scanner
use and an ordinary timed escape. [Tagged selector](../../v2/internal/bap/authored_travel_sites_lab.go)
[Site 6 spawn source](roi-tomb-site6-respawn-source.json)

The private server build uses the `d1labtravel` tag and
`-lab-authored-travel-socket` on an absolute path in a mode-0700 directory.
`GET /` lists the admitted solo session and its eligible groups.
`POST /travel` takes the returned session, activity and group. Verify
GoalPhase 0, the expected Current hash and a new observation occurrence before
using ordinary controller actions. Static group placement requires a live
collision check at the destination.

The focused tagged BAP tests include the captured C15 bodies for both live
loads and synthetic F4/F28/F63 controls for unwritten delivery, missing purge,
wrong request, wrong arrival and accepted same-epoch restart. The regular
server entry points compile with the private tag and with the default build.
