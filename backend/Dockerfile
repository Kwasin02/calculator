# syntax=docker/dockerfile:1

# ---- Stage 1: build ---------------------------------------------------------
# The full Go toolchain (~300 MB) is only needed to compile; it is discarded.
FROM golang:1.27-alpine AS build
WORKDIR /src

# Copy go.mod first: this layer (and the module download) stays cached until
# the dependencies change, so code edits rebuild faster.
COPY go.mod ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 produces a static binary that needs no C library at runtime.
# -trimpath and -ldflags="-s -w" drop local paths and debug symbols (smaller binary).
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---- Stage 2: run -----------------------------------------------------------
# Distroless "static": no shell, no package manager, only the binary, CA certs
# and a non-root user. Small (~2 MB base) and a minimal attack surface.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
USER nonroot:nonroot
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/server"]
