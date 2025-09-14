FROM golang:1.24-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o app ./cmd/app/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /build/app /bin/app

COPY configs/config_deploy.json /bin/configs/config_deploy.json

ENV BOT_CONFIG_PATH=/bin/configs/config_deploy.json

ENTRYPOINT ["/bin/app"]