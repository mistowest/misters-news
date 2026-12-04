FROM golang:1.23-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/misters-news ./cmd/misters-news

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/misters-news /usr/local/bin/misters-news
COPY configs ./configs
RUN mkdir -p /app/data
ENV DATABASE_PATH=/app/data/misters-news.db
CMD ["misters-news"]
