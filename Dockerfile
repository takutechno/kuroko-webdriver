FROM golang:1.25.12-bookworm AS deps
WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

FROM deps AS test
RUN apt-get update && apt-get install -y --no-install-recommends \
    chromium \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY . .
ENV CHROME_BIN=/usr/bin/chromium
RUN go test ./... -v

FROM deps AS build
ARG TARGET_OS=darwin
ARG TARGET_ARCH=arm64
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGET_OS} GOARCH=${TARGET_ARCH} go build -o /out/kwd .
