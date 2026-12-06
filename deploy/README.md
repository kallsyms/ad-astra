# Private PS4 services

Use separate fresh databases for the game and account services. Configure both with the same shadNet WebAPI origin. Loopback HTTP works when the services and provider share a network namespace. Otherwise use a trusted HTTPS origin.

For the ordinary server command, TLS setup and content catalog, see the [Orbis lab instructions](../tools/ps4/README.md#boot-and-sign-in). A retail-signed catalog uses the embedded public key. A development catalog requires the corresponding operator public key.

## Local images

From the repository root, prepare the commit history and build the two service targets. Keep images in your private environment.

```sh
python3 tools/export_git_history.py .build-history
docker buildx build --load --target d1-server -t ad-astra-ps4:game .
docker buildx build --load --target auth -t ad-astra-ps4:accounts .
python3 tools/check_container_image.py d1-server ad-astra-ps4:game
python3 tools/check_container_image.py auth ad-astra-ps4:accounts
```

The game image expects a read-only catalog at `/config/orbis.pb` and uses `/data/ps4.sqlite`. Supply the TLS certificate and key with `-cert` and `-key`. Mount configuration and a private writable `/data` volume for uid 65532. With a read-only root filesystem, give SQLite a writable `--tmpfs /tmp:rw,nosuid,nodev,noexec,size=32m,mode=1777` for temporary query files. The default wildcard BAP listener advertises loopback to the client. For a client in another namespace, bind `-bap-main` to an IPv4 address it can reach and supply its reachable `-content-base-url` and provider origin.

The account target reads `/config/consumers.json` and uses `/data/ps4-auth.sqlite`. Set its `-origin`, private shadNet WebAPI and `AD_ASTRA_ENCRYPTION_KEY` (base64 of 32 random bytes). Bind published ports to the intended private interface. Operator metrics listen on separate endpoints. [Prometheus configuration](monitoring/prometheus.yml)

To enable optional Destiny 1 guardian import, set `BUNGIE_API_KEY` in the account service’s runtime environment and pass the matching registered public OAuth client ID with `-bungie-client-id`. Register the HTTPS callback `<account-origin>/oauth/bungie/callback` with Bungie. The account service reads the source guardian from Bungie and sends the verified snapshot to the selected game service. The destination is the user’s linked shadNet account. The game container needs only its existing account-service consumer credentials.

## Validation

[CI](../.github/workflows/ci.yml) defines formatting, vet, pinned staticcheck, Go tests with SQLite and PostgreSQL, race and lock-order checks, Python and inventory browser tests, and local AMD64/ARM64 image smoke tests. The game image test signs a disposable Orbis catalog and compares the served bytes.
