# Multi-stage build for EdgeAgent Gateway
FROM golang:1.22-alpine AS builder
RUN apk add --no-cache gcc musl-dev sqlite-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /edgeagent ./cmd/gateway/
RUN CGO_ENABLED=1 go build -o /edgeagent-cli ./cmd/cli/
RUN CGO_ENABLED=0 go build -o /edgeagent-simulator ./cmd/simulator/

FROM alpine:3.20
RUN apk add --no-cache ca-certificates sqlite
WORKDIR /edgeagent
COPY --from=builder /edgeagent /edgeagent-cli /edgeagent-simulator /usr/local/bin/
COPY edgeagent.yaml ./
RUN mkdir -p data
EXPOSE 8080
ENTRYPOINT ["edgeagent"]
