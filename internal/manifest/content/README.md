# Catalog verification key

The PS4 catalog verifier uses the bundled public RSA key when the operator omits
`-orbis-manifest-public-key`. A private catalog can use an explicit operator
public key. The game server reads the signed PS4 catalog supplied at startup.
