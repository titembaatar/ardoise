FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

RUN go install github.com/a-h/templ/cmd/templ@v0.3.1020

COPY . .

RUN templ generate

RUN go build -o ardoise ./cmd/ardoise

FROM alpine:3.21

RUN addgroup -S ardoise && \
	adduser -S ardoise -G ardoise && \
	apk add --no-cache tzdata

WORKDIR /app

COPY --from=builder /build/ardoise .
COPY web/ web/

RUN mkdir -p /data && chown -R ardoise:ardoise /data

USER ardoise

EXPOSE 5678

ENV ARDOISE_DB_PATH=/data/ardoise.db

CMD ["./ardoise"]
