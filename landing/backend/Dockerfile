# syntax=docker/dockerfile:1

# Samakan versi minor dengan baris `go` di go.mod.
FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

# Distroless static tidak punya libc, jadi binary harus tanpa CGO.
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/server && \
    go version -m /out/api | grep -q 'CGO_ENABLED=0'

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /usr/local/bin/api
# Katalog ikut di image sebagai bawaan. Di server bisa ditimpa dengan volume read-only tanpa build ulang.
COPY --chown=nonroot:nonroot data/catalog.json /app/data/catalog.json
WORKDIR /app
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
