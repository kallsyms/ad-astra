# PS4 accounts and companion API

The game server and companion account service use separate databases. Configure both services with the same private shadNet WebAPI. A PS4 signs in through shadNet and the game server validates the provider identity before issuing a BAP credential.

The companion service owns browser accounts and OAuth for game API consumers. Sign in to the account page and use the shadNet link form to associate the verified provider identity with the browser account. An authenticated inventory request then resolves characters and items from the linked game account.

See the [account service configuration](../deploy/README.md) and [PS4 SignOn setup](../tools/ps4/README.md#boot-and-sign-in).
