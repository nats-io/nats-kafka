FROM golang:1.27 AS build
COPY . /go/src/nats-kafka
WORKDIR /go/src/nats-kafka
ARG VERSION
RUN VERSION=$VERSION make nats-kafka.docker

FROM alpine:3.25.0 AS osdeps
RUN apk add --no-cache ca-certificates

FROM scratch
LABEL org.opencontainers.image.title="nats-kafka" \
      org.opencontainers.image.description="NATS to Kafka bridge" \
      org.opencontainers.image.source="https://github.com/nats-io/nats-kafka" \
      org.opencontainers.image.authors="NATS Maintainers <info@nats.io>" \
      org.opencontainers.image.licenses="Apache-2.0"
COPY --from=build /go/src/nats-kafka/nats-kafka.docker /bin/nats-kafka
COPY --from=osdeps /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

ENTRYPOINT ["/bin/nats-kafka"]
