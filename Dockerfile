# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.27.3-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=secret,id=build_ca \
    if [ -f /run/secrets/build_ca ]; then \
      export SSL_CERT_FILE=/run/secrets/build_ca GIT_SSL_CAINFO=/run/secrets/build_ca; \
    fi; \
    GOPROXY='https://proxy.golang.org|direct' go mod download && go mod verify
COPY . .
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
    GOPROXY=off go build -mod=readonly -trimpath -ldflags "-X main.version=$VERSION" -o /out/garmin-mcp ./cmd/garmin-mcp

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 garmin && useradd --uid 10001 --gid 10001 --home-dir /data --no-create-home garmin \
    && install -d -o 10001 -g 10001 -m 0700 /data
COPY --from=build /out/garmin-mcp /usr/local/bin/garmin-mcp
ENV HOME=/data
USER 10001:10001
VOLUME ["/data"]
EXPOSE 8491
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s \
    CMD ["curl", "-fsS", "http://127.0.0.1:8491/healthz"]
ENTRYPOINT ["garmin-mcp"]
CMD ["serve", "--http", "--host", "0.0.0.0"]
