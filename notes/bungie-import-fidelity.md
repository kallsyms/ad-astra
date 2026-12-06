# Importing a Bungie Guardian into the PS4 environment

On the companion account page, link your destination shadNet account and authorize Bungie.net. Select the Destiny 1 Guardian, game environment and destination identity, then choose **Import character**. The import uses one of the destination's three character slots. The account page shows warnings for data the game could only partially restore. The operator enables this feature with a Bungie application key and registered OAuth callback. [Account service configuration](../deploy/README.md)

## Source and ownership

The account service accepts Destiny 1 characters from the user's verified PS4 and Xbox One memberships. It fetches the character, private inventory, progression and shared vault through Bungie's Destiny 1 API. Bungie split legacy-console progression from PS4 and Xbox One in 2016. A character's later PS3 activity is therefore outside the current-generation export. [Bungie's legacy console guide](https://help.bungie.net/hc/en-us/articles/360049497531-Destiny-1-on-Legacy-Consoles)

The game service checks the destination against the user's verified shadNet links. For a browser import, the account service signs the snapshot for that user and game environment. The game assigns local Guardian and item IDs. A source membership and its shared vault belong to one destination account within the environment. Retrying a completed import preserves later gameplay changes. A failed transaction leaves the slot available.

## What carries over

- Level, Light, inventory, equipped and vaulted items, and supported currency balances are read from the authorized export. Item identity uses the exact public hash joined to the installed build 56578 catalog. Year 1 and Year 3 versions of a weapon remain distinct. Character Light and equipment Attack or Defense can reach 400.
- Character XP, reputation, quest objectives and activity or advisor facts are applied where the server can map the exported data to a known progression, objective or flag. Importing progress does not issue completion rewards or commercial entitlements.
- Perk rolls depend on matching the public grid and node layout to the installed PS4 grid. The importer retains the item and reports a partial roll when it cannot reproduce the perks. The companion API retains Bungie's character customization and dye data. Native face and palette selectors still need a PS4 mapping, so the in-game appearance can differ.
- The provider's owned item instances are distinct from the local starter kit. Reimporting another Guardian from the same source membership does not duplicate the shared vault. Existing local currency balances are preserved when they conflict with the export.
