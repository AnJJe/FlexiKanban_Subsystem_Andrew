# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS builder

WORKDIR /app

RUN apk add --no-cache make protoc protobuf-dev git

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go mod download

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    GOBIN=/usr/local/bin go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.33.0

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    GOBIN=/usr/local/bin go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

COPY . .
RUN make proto
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go build -o chat-service ./cmd/chat-service

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /srv
COPY --from=builder /app/chat-service ./chat-service

ENV CHAT_HTTP_ADDR=":8086"
ENV CHAT_GRPC_ADDR=":9095"

EXPOSE 8086 9095 8090

ENTRYPOINT ["./chat-service"]
