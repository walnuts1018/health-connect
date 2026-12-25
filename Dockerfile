FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN GOMEMLIMIT=5GiB CGO_ENABLED=0 go build -trimpath -o /health-connect ./cmd/health-connect
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /health-connect /health-connect
COPY migrations /migrations
ENTRYPOINT ["/health-connect"]
CMD ["run"]
