# Build stage: runs on the build machine's architecture and cross-compiles,
# so arm64 images build quickly on amd64 CI runners without emulation.
FROM --platform=$BUILDPLATFORM golang:1.24.2-bookworm AS build-stage
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o server ./cmd/server

# Run stage
FROM alpine:3.21
RUN adduser -D -H -u 10001 app
WORKDIR /app
COPY --from=build-stage /app/server .
USER app
EXPOSE 8103
HEALTHCHECK --interval=30s --timeout=3s --start-period=30s \
  CMD wget -qO- http://127.0.0.1:8103/healthz || exit 1
CMD ["./server"]
