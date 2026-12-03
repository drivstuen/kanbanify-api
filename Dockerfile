# Stage 1: Build the Go binary
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder
ARG TARGETOS=linux
ARG TARGETARCH=arm64

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

ENV GOPRIVATE=github.com/Sigdriv/*,github.com/drivstuen/*

COPY go.mod go.sum ./

RUN --mount=type=secret,id=github_token \
    if [ -s /run/secrets/github_token ]; then \
      GIT_CONFIG_COUNT=1 \
      GIT_CONFIG_KEY_0="url.https://x-access-token:$(cat /run/secrets/github_token)@github.com/.insteadOf" \
      GIT_CONFIG_VALUE_0="https://github.com/" \
      go mod download; \
    else \
      go mod download; \
    fi

COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o my-go-app .

# Stage 2: Minimal runtime image
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/my-go-app .
EXPOSE 8080
CMD ["./my-go-app"]