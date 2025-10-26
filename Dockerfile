ARG GO_VERSION=1.24.6
FROM golang:${GO_VERSION} AS builder
WORKDIR /go/src/github.com/multi-io/diskio-prober
COPY go.mod go.sum *.go ./
RUN CGO_ENABLED=0 go build -o diskio-prober

FROM alpine:3.12

COPY --from=builder \
    /go/src/github.com/multi-io/diskio-prober/diskio-prober \
    /usr/local/bin/
USER nobody

ENTRYPOINT /usr/local/bin/diskio-prober
