# Build from monorepo root: docker build -f app/helloworld/Dockerfile -t helloworld:latest .
FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY go.work ./
COPY atreus ./atreus
COPY idl ./idl
COPY app/helloworld ./app/helloworld

WORKDIR /src/app/helloworld
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X main.Version=docker" -o /out/helloworld ./cmd/helloworld

FROM alpine:3.20

RUN adduser -D -u 10001 appuser && apk add --no-cache ca-certificates tzdata wget
WORKDIR /app

COPY --from=builder /out/helloworld /app/helloworld
COPY --from=builder /src/app/helloworld/configs /app/configs

USER appuser
EXPOSE 8000 9000

HEALTHCHECK --interval=10s --timeout=2s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8000/healthz || exit 1

ENTRYPOINT ["/app/helloworld"]
CMD ["-conf", "/app/configs/config.yaml"]
