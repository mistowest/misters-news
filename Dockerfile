# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /src

RUN apk add --no-cache ca-certificates

# Cache de dependências separado do código-fonte.
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -buildvcs=false \
    -ldflags="-s -w" \
    -o /out/misters-news ./cmd/misters-news

# Runtime mínimo: sem toolchain Go e sem dependências de compilação.
FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 misters \
    && adduser -S -D -H -u 10001 -G misters misters \
    && mkdir -p /app/data \
    && chown -R 10001:10001 /app

WORKDIR /app
COPY --from=build --chown=10001:10001 /out/misters-news /usr/local/bin/misters-news
COPY --chown=10001:10001 configs ./configs

ENV DATABASE_PATH=/app/data/misters-news.db \
    SOURCES_PATH=/app/configs/sources.json

USER 10001:10001

ENTRYPOINT ["/usr/local/bin/misters-news"]
