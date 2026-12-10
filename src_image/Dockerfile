# syntax=docker/dockerfile:1.7

ARG GOVERSION=1.27.0
FROM golang:${GOVERSION} AS build

WORKDIR /workspace
ENV CGO_ENABLED=0
ENV GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum ./
COPY src_go/ ./src_go/
RUN go build -trimpath -ldflags='-s -w' -o /out/kk_scheduler ./src_go/main

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=build /out/kk_scheduler /app/kk_scheduler
COPY src_ui/.output/public /app/public

EXPOSE 8666 8667 8668

ENTRYPOINT ["./kk_scheduler"]
