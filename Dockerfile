# syntax=docker/dockerfile:1

FROM golang:1.26.11-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gpt-backend .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /data \
    && chown app:app /data

COPY --from=build /out/gpt-backend /usr/local/bin/gpt-backend

USER app
WORKDIR /data
VOLUME ["/data"]
EXPOSE 8080 8086

ENTRYPOINT ["/usr/local/bin/gpt-backend"]
