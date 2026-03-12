FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go build -o gpio-emulator main.go

FROM alpine:3.20
COPY --from=builder /app/gpio-emulator /usr/local/bin/
CMD ["gpio-emulator"]
