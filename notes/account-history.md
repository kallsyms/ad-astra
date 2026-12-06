# Account history and purchase ownership

The game database stores account history independently from character history.
Account history contains 2,560 two-bit values. Updates run under the owning
account's transaction lock. A fresh account has an all-zero baseline. The
historical captures used to reconstruct shared quest rules retain their source
slots and public flag identities.

PS4 purchase ownership comes from shadNet's verified title-scoped entitlement
list and the native purchased-offers report. The server projects current grants
into the 512-slot Orbis account cache. The shared Taken King quest prerequisite
uses public flag `78e1f4b5`, which the installed purchase maps to native slot
249. A missing or unqualified source grants no access. The vendor action
operand labeled `completionFlag` in legacy evidence cannot assign ownership.
For example, the Eris turn-in for The Dark Below has operand 2141, which would
alias a Vanguard preorder offer if interpreted as a platform unlock.

The PS4 port notes describe field 14, expiry, and session-scoped multiplayer.
The quest reward notes document the vendor operand's uncertain namespace.
[PS4 port](ps4-port.md) · [Quest reward execution](quest-reward-execution.md)
