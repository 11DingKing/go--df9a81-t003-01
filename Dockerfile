# syntax=docker/dockerfile:1

# Build stage: compile a static binary for the target platform.
FROM golang:1.26 AS builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/goldtool ./cmd/goldtool

# Runtime stage: minimal image with only the executable.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/goldtool /usr/local/bin/goldtool
ENTRYPOINT ["/usr/local/bin/goldtool"]
