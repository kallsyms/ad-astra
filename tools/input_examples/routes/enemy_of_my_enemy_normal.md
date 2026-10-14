# Enemy of My Enemy — normal 251

Drive only the owned network111 Destiny session after actual Hull8 admission.
The supervisor owns source, traces, memory assists, guarded travel and mission
state. Use screenshots and bounded controller input only. Keep one conversation
for this game session and return actual actions with `status: continue`; a
`done` decision does not execute its proposed actions.

Use negative left-stick Y for forward. R1 fires, L1 aims, R2 melees, L2+R2 uses
the Striker Super, Square interacts/reloads, Select opens Ghost/Nav, and held
Triangle continues Results. Use simultaneous forward plus Cross for a jump.
Observe after short movement or combat bursts. A visible marker is a bearing,
not a supported landing or completed objective.

The supervisor will shorten routine travel using known supported floors or
source-qualified resident player-spawn diagnostics. Stop visual route circling
after two failed attempts or five minutes and report the exact obstacle. Do not
revisit a failed wall, demand a complete walking route, or infer a mission gate.

1. In Hull8, fight the actual Cabal cohorts until the objective changes to enter
   the ship. Approach the opened passage and use ordinary movement to enter
   Hold96; preloading is not admission.
2. In Hold96, fight the actual Cabal cohorts. When the terminal is armed,
   approach its visible Ghost prompt and hold Square. Require a changed
   objective and corresponding actual scan before leaving.
3. Follow the wall objective through the real Hold→Mausoleum152 boundary.
   Ordinary movement must earn the wall and Rupture approach callbacks.
4. Follow the first statue prompt. Hold Square for the actual Ghost scan, then
   scan two distinct further statues. The supervisor verifies each scanner and
   current revision; a completed visual animation alone is insufficient.
5. Approach the Rupture and cross its ordinary entry trigger. Fight the three
   finite Thrall cohorts, then the fixed Echo of Oryx. Use real attacks; any
   bounded vitality, Super or positive BODY assistance is supervised and logged.
6. Wait for actual completion and Results. Hold Triangle for four seconds,
   observe the real departure, then stop on a settled responsive Orbit or the
   normally admitted successor. Do not infer completion from an empty room.

Source-only approach candidates are retained in
`captures/ps3/analysis/20261012-enemy-my-enemy-source/payload/resident-route-spawn-proof18.json`:
Hull row896 near the stern, Hold row512 near the terminal and row1280 near the
wall approach, Mausoleum row224 near the first statue and row560 centrally.
These establish authored resident ownership; they do not establish active
collision or native support. The driver must not request or perform memory writes.

Validated assisted route details (normal251 native trial):

- Hull combat floors: `[-60.248667,-121.417201,11.887303]` and
  `[-65.118805,-91.504669,10.042705]`. The opened stern source point is
  `[-74.507000,-10.328534,15.095750]`; ordinary North2s admittedHold96.
  Reuse `enemy_of_my_enemy_hull_to_hold.json` only after actual Hull clear.
- Hold terminal approach is row512 `[-7.978561,120.997803,16.586302]`.
  The actual terminal object is `[0.639488,118.536040,17.746790]`. Walk
  around its north/front side; the west-side approach produced no prompt.
  Current live-object camera aim exposed Scan, then actualSquare4s earnedF63.
- Hold wall row1280 `[43.081078,141.329544,28.398046]` followed by
  ordinary southwest movement admittedMaus152 and earnedwallF29.
- First statue approach row176 `[153.424820,107.894775,22.396893]` is
  native-confirmed; liveobjectaim plus ordinaryforward1s exposedScan.
  Row224 authoredheight was refused; its separate nativefloor is22.260916.
- Otherstatues5/6 approach floor `[85.373554,103.516646,24.714669]`
  is native-confirmed. For5, ordinary1.7s+.7s toward its actualobject
  exposedScan. For6, descend toward `[90.680061,88.908020,21.844864]`,
  then reaim at the liveobject root+1.5m after reachinginteractiondistance;
  aiming at its ground root hid the prompt. Scans are actualSquare4s.
- After all requiredscans, reuse `enemy_of_my_enemy_rupture_entry.json`;
  inside-volume placement plus actual.3s movement earnedenterF29.
- Containment firingfloors: lower `[179.378622,71.473019,11.829165]`,
  firststatuerow176, and upper `[19.000563,90.201843,30.303416]`.
  One Thrall died to realR2melee, two to realL1/R1. After close-melee camera
  refusal, Circle/shortordinarymovement restored fresh stationaryphysics;
  the guard was retained. The three reconstructed quotas remain separate.
- Echo appears near firststatuerow176. Use exactliveNPC owner/template
  and realattacks. This trial used positiveBODY0.10 after realrifledamage,
  then realriflefinish. Playerhealth/shield, ammo, Super andcameraassistance
  are disclosed in the final receipt; none writes mission/sensor/credit.
- NormalResults14/6/1 used synchronousheldTriangle4s, then responsiveOrbit.
  A driver's unchanged visibleHUD did not negate genuine savedscan callbacks.

The complete unaided route remains unproved. Source object/marker positions
are targets, not floor declarations. Original refusedwrites are not retried.
