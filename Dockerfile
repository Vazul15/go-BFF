ARG GO_VERSION=1.27.5

FROM docker.io/library/golang:${GO_VERSION}-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
COPY pkg/logger/go.mod pkg/logger/go.sum ./pkg/logger/
COPY pkg/restserver/go.mod pkg/restserver/go.sum ./pkg/restserver/

RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/

RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/bff ./cmd

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=builder /out/bff /app/bff

EXPOSE 8090
ENTRYPOINT ["/app/bff"]