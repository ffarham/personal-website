# Build stage
FROM --platform=linux/arm64 golang:1.24.2-bookworm AS build-stage
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# Run stage
FROM alpine:latest
WORKDIR /app
COPY --from=build-stage /app/server .
COPY --from=build-stage /app/resources ./resources
EXPOSE 8103
CMD ["./server"]
