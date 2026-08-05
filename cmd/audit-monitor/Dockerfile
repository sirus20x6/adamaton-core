# audit-monitor multi-stage Dockerfile.
#
# Build context is the umbrella root (bin/adam ship sets it to "."),
# matching the dispatch-worker / dataset-worker template even though
# core/go.mod has no replace directives that would technically need
# the sibling sub-repos. Keeping the context layout consistent makes
# this Dockerfile resilient to future cross-module refactors.
#
# --platform=$BUILDPLATFORM pins build to the workstation's native arch
# (amd64); GOARCH=$TARGETARCH cross-compiles to whatever the runtime
# image will be (arm64 on pi5).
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
    -o /out/audit-monitor ./core/cmd/audit-monitor

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
COPY --from=build /out/audit-monitor /usr/local/bin/audit-monitor
# Bind to 0.0.0.0 inside the container; Caddy on the host is what
# enforces the loopback-only ingress for the daemon's HTTP surface.
EXPOSE 9275
ENTRYPOINT ["/usr/local/bin/audit-monitor"]
