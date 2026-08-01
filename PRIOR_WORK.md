* https://github.com/v4nguard
    * Some rust packages for Destiny 1 package extraction/exploration
    * `tiger-pkg`: current D1/D2 package reader and decompressor
    * `quicktag`: package structure/reference/FNV-string explorer; supports
      `d1_ttk` as work in progress
    * `tiger-parse`: typed Tiger structure parser with 32-bit, big-endian,
      relative-pointer, and package-manager support
    * `destinypkgtool`: deprecated package-only predecessor to `tiger-pkg`
* https://github.com/cohaereo
    * The main dev of V4NGUARD. Some of their repos may be related to RE or emulation of D1
* https://github.com/clienthax/Ps3GhidraScripts
    * Scripts to help loading of PS3 binaries into Ghidra
* https://raw.githubusercontent.com/auroramod/iw7-mod/af441698f45c6766d523f4d4be567bf4c1c2f205/src/client/game/demonware/servers/auth3_server.cpp
    * example demonware server (destiny throws error cattle if it gets a bad response from the mocked "partner service" server)
* https://raw.githubusercontent.com/0xLogic/OpenIW8/6c01a9548e4d5f7e1185369a62846f2c6f8304ba/workspace/iw8/code_source/libs/demonwareclient/bdlobbyconnection/bdlobbyconnection.cpp
* https://github.com/MontagueM/Charm
    * Destiny 2 package extractor (I believe for on-disk assets but perhaps there's some protocol stuff that could be learned)

The unlock/global-flag-specific audit and concrete reuse instructions are in
`notes/prior-work-unlock-tooling.md`.
