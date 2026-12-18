# syntax=docker/dockerfile:1

# Stage 1: Build React 19 + Vite PWA production bundle (web/dist)
FROM --platform=$BUILDPLATFORM docker.io/library/node:26-alpine AS web-builder
WORKDIR /src

COPY package.json package-lock.json ./
COPY packages/core/package.json packages/core/
COPY packages/icons/package.json packages/icons/
COPY packages/react/package.json packages/react/
COPY packages/tsconfig/package.json packages/tsconfig/
COPY web/package.json web/
RUN --mount=type=cache,target=/root/.npm npm ci

COPY tsconfig.json VERSION ./
COPY packages ./packages
COPY web ./web

ARG MOMIJI_VERSION=""
ARG MOMIJI_COMMIT=""
ARG MOMIJI_BUILD_DATE=""

RUN MOMIJI_VERSION="${MOMIJI_VERSION}" \
    MOMIJI_COMMIT="${MOMIJI_COMMIT}" \
    MOMIJI_BUILD_DATE="${MOMIJI_BUILD_DATE}" \
    npm run build

# Stage 2: Build static Go binary (CGO_ENABLED=0) embedding web/dist
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27-alpine AS go-builder
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
COPY web/embed.go ./web/embed.go
COPY VERSION ./VERSION
COPY --from=web-builder /src/web/dist ./web/dist

ARG TARGETOS=linux
ARG TARGETARCH
ARG TARGETVARIANT=""
ARG MOMIJI_VERSION=""
ARG MOMIJI_COMMIT="unknown"
ARG MOMIJI_BUILD_DATE="unknown"
ARG MOMIJI_DIRTY="false"

RUN --mount=type=cache,target=/root/.cache/go-build \
    VER="${MOMIJI_VERSION:-$(tr -d '[:space:]' < VERSION)}" && \
    GOARM_VAL="" && \
    if [ "${TARGETARCH}" = "arm" ]; then GOARM_VAL="${TARGETVARIANT#v}"; fi && \
    CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" GOARM="${GOARM_VAL}" \
    go build -trimpath \
      -ldflags="-s -w -X github.com/vulpeculaconst/momiji/internal/buildinfo.version=${VER} -X github.com/vulpeculaconst/momiji/internal/buildinfo.commit=${MOMIJI_COMMIT} -X github.com/vulpeculaconst/momiji/internal/buildinfo.buildDate=${MOMIJI_BUILD_DATE} -X github.com/vulpeculaconst/momiji/internal/buildinfo.dirty=${MOMIJI_DIRTY}" \
      -o /out/momiji ./cmd/momiji && \
    install -d -m 0700 -o 65532 -g 65532 /out/data

# Stage 3: Minimal non-root runtime image with CA certs and tzdata
FROM gcr.io/distroless/static-debian12:nonroot

ARG MOMIJI_VERSION="dev"
ARG MOMIJI_COMMIT="unknown"
ARG MOMIJI_BUILD_DATE="unknown"

LABEL org.opencontainers.image.title="Momiji" \
      org.opencontainers.image.description="Multi-user Kanji & Radical Spaced Repetition System (SRS)" \
      org.opencontainers.image.source="https://github.com/vulpeculaconst/momiji" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${MOMIJI_VERSION}" \
      org.opencontainers.image.revision="${MOMIJI_COMMIT}" \
      org.opencontainers.image.created="${MOMIJI_BUILD_DATE}"

COPY --from=go-builder --chown=65532:65532 /out/data /data
COPY --from=go-builder /out/momiji /momiji

ENV MOMIJI_ADDR=":8080" \
    MOMIJI_DB_PATH="/data/momiji.db"

EXPOSE 8080
VOLUME ["/data"]
USER 65532:65532

ENTRYPOINT ["/momiji"]
