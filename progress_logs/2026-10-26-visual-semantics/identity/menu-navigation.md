# Qualified menu steps for the isolated 1280×720 RPCS3 trials

Use the assigned client container and its `/run/tools/rpcs3ctl.py`. Commands
below are bounded pad inputs, not an unattended script. Confirm the stated
current screen/hover before each Cross. Never overlap a helper with another
controller. Menu parallax moves panels as the cursor moves; small corrections
below the stick deadzone can do nothing.

For every button example:

```sh
python3 /run/tools/rpcs3ctl.py pad press cross --duration 0.12
```

Substitute `circle`, `start`, `l1` or `r1` as specified. Screenshot the dedicated
display with `screenshot /run/evidence/<name>.png --full-screen`. For the canary
binary basename `rpcs3-rpcn34`, use direct `pine status`; the older status process
name filter misses it. Infrastructure's basename-preserving wrapper avoids that
tooling issue.

## First login to roster

1. Native title: Cross. At **Join and Conquer**, Circle chooses **Not Now**.
   Allow content verification to finish. SignOn and manifest HTTP requests can
   precede encrypted BAP by tens of seconds on the first profile.
2. **Set Screen Bounds**: Cross accepts the current default and opens brightness.
3. **Brightness**: Circle returns to Bounds; it does not finish the wizard.
   Move to the selected **4** tile and press Cross. From the initial center
   cursor, `pad stick left --x 0 --y 0.6 --duration 0.30` reached its hover region.
   Confirm the bottom prompt says **Set Brightness** before Cross.
4. **Subtitles**: select **Language-Based (Default)** with Cross. From the initial
   cursor, `pad stick left --x -0.12 --y 0.6 --duration 0.31` reached its first-row
   hover region. Circle only backs out. The roster then renders.

## Roster, Orbit and preview

- With the centered roster cursor and Titan in the first slot,
  `pad stick left --x 0.9 --y -0.35 --duration 0.60` reached the card. Confirm
  **Select Character / Cross Log In**, then Cross. Original C01f8 must carry the
  intended character key. A selected card highlight alone is not login proof.
- If the first Orbit visit shows the Eververse announcement, Cross acknowledges
  it. Confirm the ship, card and **Set Destination** screen afterward.
- Start opens character preview. Let the screen finish rendering before tab
  changes; the first cached load still took several seconds. R1 moves from
  character to inventory, then R1 again moves to settings. Space shoulder
  presses by at least one second and confirm the selected tab. A press during
  the initial transition may be ignored; do not compensate with a blind loop.

## Helmet and Change Character

Settings uses hover subpanels. On the default centered view, Helmet is the
bottom-left button. Native choices are **Off in Non-Combat Zones** and
**Always On**. Hover the actual option until its border/Select prompt is visible,
then Cross. Allow the native C02bd update and DB preference to settle; one
immediate 0.4-second read preceded the committed change. Do not blindly repeat.

For Change Character, hover **Log Out**, then the lower left suboption
**Change Character**. The native confirmation explicitly says it returns to the
character-select screen; Cross confirms. It emits C01f900, clears current
resource caches, then requests the roster. The owned DB characters/items remain.
From the observed stable Log Out hover near `(444,259)`, a short downward pulse
(`y=0.6`, 0.10 s) and left pulse (`x=-0.9`, 0.70 s) reached Change Character.
These are corrections from that measured state, not universal coordinates.

The generic cursor feedback helper's default 0.08-second low-gain pulses moved
only a few pixels per expensive capture on this setup and failed its bounded
14-step target. It cleared the pad on failure. Do not repeat that unchanged
configuration. The cursor CLI also lacks a `--full-screen` option even though
its internal function accepts that namespace property; direct bounded pad
commands above require no private adapter or shared tool changes.
