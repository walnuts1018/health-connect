# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS dependencies
WORKDIR /src
RUN --mount=type=bind,source=go.mod,target=/src/go.mod \
    --mount=type=bind,source=go.sum,target=/src/go.sum \
    --mount=type=secret,id=ca_bundle,target=/etc/ssl/certs/ca-certificates.crt \
    go mod download

FROM dependencies AS build
ARG TARGETOS
ARG TARGETARCH
RUN --network=none \
    --mount=type=bind,target=/src \
    --mount=type=cache,id=health-connect-go-${TARGETOS}-${TARGETARCH},target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -mod=readonly -trimpath -o /out/health-connect ./cmd/health-connect

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /
COPY --link --from=build --chmod=0555 /out/health-connect /health-connect
COPY --link --chmod=u=rwX,go=rX migrations/ /migrations/
ENTRYPOINT ["/health-connect"]
CMD ["run"]
