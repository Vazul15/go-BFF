gARG GO_VERSION=1.27.5
ARG GO_BUILDER=docker.io/library/golang:${GO_VERSION}-alpine
ARG RUNTIME_IMAGE=gcr.io/distroless/static-debian12:nonroot

FROM ${GO_BUILDER} AS builder

WORKDIR /src

COPY go.mod go.sum ./
COPY pkg/logger/go.mod pkg/logger/go.sum ./pkg/logger/
COPY pkg/restserver/go.mod pkg/restserver/go.sum ./pkg/restserver/

RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/

RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/bff ./cmd

FROM ${RUNTIME_IMAGE}

WORKDIR /app
COPY --from=builder /out/bff /app/bff

EXPOSE 8090 9090
USER 65532:65532
ENTRYPOINT ["/app/bff"]