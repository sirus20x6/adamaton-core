# finalize-bot multi-stage Dockerfile.
#
# Build context is the umbrella root (bin/adam ship sets it to "."),
# matching the audit-monitor / federation-monitor / ledger-monitor
# template even though core/go.mod has no replace directives that
# would technically need the sibling sub-repos. Keeping the context
# layout consistent makes this Dockerfile resilient to future
# cross-module refactors.
#
# --platform=$BUILDPLATFORM pins build to the workstation's native
# arch (amd64); GOARCH=$TARGETARCH cross-compiles to whatever the
# runtime image will be (arm64 on pi5).
#
# Unlike the read-only monitors, finalize-bot signs transactions —
# operators must mount a 0x-prefixed raw private key into the
# container via --key-file (compose `secrets:` or a bind-mount) and
# point the daemon at the path. The key never lives in the image.
FROM --platform=$BUILDPLATFORM golang:1.25-trixie AS build
ARG TARGETARCH
WORKDIR /src
COPY go.work go.work.sum* ./
COPY core ./core
COPY knowledge ./knowledge
COPY deepresearch ./deepresearch
COPY delegator ./delegator
COPY evolve ./evolve
COPY platform ./platform
COPY ztok ./ztok

RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags='-s -w' \
    -o /out/finalize-bot ./core/cmd/finalize-bot

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
COPY --from=build /out/finalize-bot /usr/local/bin/finalize-bot
# Bind to 0.0.0.0 inside the container; Caddy on the host is what
# enforces the loopback-only ingress for the daemon's HTTP surface.
EXPOSE 9278
ENTRYPOINT ["/usr/local/bin/finalize-bot"]
