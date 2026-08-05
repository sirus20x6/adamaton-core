# ledger-monitor multi-stage Dockerfile.
#
# Mirror of cmd/audit-monitor/Dockerfile. Same multi-module umbrella-root
# build context for consistency. Cross-compiles to $TARGETARCH (arm64
# on pi5). Exposes 9277 (ledger-monitor's default --http-addr port).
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
    -o /out/ledger-monitor ./core/cmd/ledger-monitor

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
COPY --from=build /out/ledger-monitor /usr/local/bin/ledger-monitor
EXPOSE 9277
ENTRYPOINT ["/usr/local/bin/ledger-monitor"]
