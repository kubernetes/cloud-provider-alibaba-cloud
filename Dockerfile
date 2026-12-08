FROM --platform=$BUILDPLATFORM golang:1.26.10 as builder
ADD . /build
WORKDIR /build/
ARG TARGETOS
ARG TARGETARCH
RUN make cloud-controller-manager

FROM registry.cn-hangzhou.aliyuncs.com/acs/alpine:3.23-update
RUN apk upgrade --no-cache && \
    apk add --no-cache bash ca-certificates
COPY --from=builder /build/bin/cloud-controller-manager /cloud-controller-manager

ENTRYPOINT  ["/cloud-controller-manager"]
