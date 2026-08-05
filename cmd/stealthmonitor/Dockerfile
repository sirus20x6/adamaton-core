# stealthmonitor multi-stage Dockerfile.
#
# Same shape as audit / federation / ledger / finalize-bot monitors:
# umbrella-root build context, alpine runtime, 0.0.0.0:9279 HTTP bind
# enforced by Caddy on the host.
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
    -o /out/stealthmonitor ./core/cmd/stealthmonitor

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
COPY --from=build /out/stealthmonitor /usr/local/bin/stealthmonitor
# Bind to 0.0.0.0 inside the container; Caddy on the host is what
# enforces the loopback-only ingress for the daemon's HTTP surface.
EXPOSE 9279
ENTRYPOINT ["/usr/local/bin/stealthmonitor"]
