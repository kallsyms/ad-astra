# Ad Astra

Destiny 1 preservation server: `github.com/kallsyms/ad-astra`.

See [service images and CI](deploy/README.md) for builds, checks and deployment,
and [current server status](notes/private-server.md) for implementation status.

# Overview
The goal of this project is to lay the foundation for Destiny 1 private servers.
Destiny 1 is not playable without network (and Bungie's servers), however after Sony's acquisition they have been... not doing well to say the least.
To preserve the ability to play D1, I'd like to build mock server infrastructure that supports basic gameplay.

# Scope
## v0.0.0
Before anything else can be done, we must setup the base. This includes:
* Getting RPCS3 fully setup, having it use some local server to proxy traffic through so we can actually respond
    * Creating tooling to interact with RPCS3 in a repeatable way for dev+testing, including tools/MCP for:
        * Commanding basic game start/stop
        * Scripting input sequences to e.g. move the virtual thumbsticks
        * Inspecting the debugger
* Building the base game server (netcode, packet processing, state management, etc.)
* Performing the initial handshake/login with the RPCS3 client
* Figuring out patterns for what actual game traffic looks like

v0.0.0 should result in the game launching and getting to the point of character selection.

## v0.0.1
In v0.0.1, we'll implement the very first "real" part of the server. I have not researched much into where/how Destiny's game logic is kept, but the end goal should be a successful load into the "Tower", with the vendor NPCs present if not interactable.
