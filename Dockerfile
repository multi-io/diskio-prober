ARG GO_VERSION=1.24.6
FROM golang:${GO_VERSION} AS builder
WORKDIR /go/src/github.com/multi-io/diskio-prober
COPY Makefile go.mod go.sum *.go ./
RUN make build

FROM alpine:3.12

COPY --from=builder \
    /go/src/github.com/multi-io/diskio-prober/diskio-prober \
    /usr/local/bin/

ENTRYPOINT ["/usr/local/bin/diskio-prober"]
