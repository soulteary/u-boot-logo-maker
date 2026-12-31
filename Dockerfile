FROM golang:1.27.5-alpine3.24 AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN go build .

FROM alpine:3.24
WORKDIR /app
COPY --from=builder /app/logo.png /
COPY --from=builder /app/u-boot-logo-maker /usr/bin/
ENTRYPOINT ["u-boot-logo-maker"]