# syntax=docker/dockerfile:1
ARG GO_VERSION=1.26.3
# Compile on the builder's native CPU even when targeting another architecture.
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
# Keep modules in a regular layer: the GHA layer cache preserves them even on
# fresh builders. The separate compiler cache mount is saved by cache-dance.
RUN go mod download
RUN mkdir -p /runtime/data /runtime/tmp && chmod 1777 /runtime/tmp
COPY internal/ internal/
COPY v2/ v2/

FROM build AS build-d1
ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/d1-server ./v2/cmd/d1-v2-server

FROM build AS build-auth
ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/auth ./v2/cmd/ad-astra-auth

FROM scratch AS runtime
LABEL org.opencontainers.image.source="https://github.com/kallsyms/ad-astra"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=65532:65532 /runtime/ /
USER 65532:65532
WORKDIR /app

FROM runtime AS d1-server
COPY --chown=65532:65532 .build-history/ /app/history.git/
ENV D1_CHANGELOG_GIT_DIR=/app/history.git
COPY --from=build-d1 /out/d1-server /usr/local/bin/d1-server
ENV D1_DATABASE_URL=/data/ps4.sqlite
EXPOSE 8080 8443 10000 30001 3074/udp 3478/udp
ENTRYPOINT ["/usr/local/bin/d1-server", "serve"]
CMD ["-http", "0.0.0.0:8080", "-https", "0.0.0.0:8443", "-bap-main", "0.0.0.0:10000", "-bap-activity", "0.0.0.0:30001", "-stun", "0.0.0.0:3478,0.0.0.0:3074", "-shadnet-webapi", "http://127.0.0.1:31315", "-orbis-manifest", "/config/orbis.pb"]

FROM runtime AS auth
COPY --from=build-auth /out/auth /usr/local/bin/ad-astra-auth
ENV AD_ASTRA_DATABASE_URL=/data/ps4-auth.sqlite
EXPOSE 8090
ENTRYPOINT ["/usr/local/bin/ad-astra-auth"]
CMD ["-listen", "0.0.0.0:8090", "-consumers", "/config/consumers.json", "-shadnet-webapi", "http://127.0.0.1:31315"]
