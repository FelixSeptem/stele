ARG STELE_GO_IMAGE=golang:1.25-bookworm
ARG STELE_RUNTIME_IMAGE=debian:bookworm-slim
ARG STELE_GOPROXY=https://goproxy.cn,direct
FROM ${STELE_GO_IMAGE} AS build
ARG STELE_GOPROXY=https://goproxy.cn,direct
ARG TARGETOS
ARG TARGETARCH
ARG STELE_VERSION=dev
ARG STELE_COMMIT=unknown
ARG STELE_BUILD_TIMESTAMP=unknown

WORKDIR /src

COPY go.mod go.sum ./
ENV GOPROXY=${STELE_GOPROXY}
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build -trimpath -ldflags="-s -w -X github.com/FelixSeptem/stele/internal/app.BuildVersion=${STELE_VERSION} -X github.com/FelixSeptem/stele/internal/app.BuildID=${STELE_COMMIT} -X github.com/FelixSeptem/stele/internal/app.BuildTimestamp=${STELE_BUILD_TIMESTAMP}" -o /out/stele ./cmd/stele

FROM ${STELE_RUNTIME_IMAGE}
ARG STELE_VERSION=dev
ARG STELE_COMMIT=unknown
ARG STELE_BUILD_TIMESTAMP=unknown

LABEL org.opencontainers.image.title="stele" \
	org.opencontainers.image.description="Self-hosted agent memory service" \
	org.opencontainers.image.version="${STELE_VERSION}" \
	org.opencontainers.image.revision="${STELE_COMMIT}" \
	org.opencontainers.image.created="${STELE_BUILD_TIMESTAMP}" \
	org.opencontainers.image.source="https://github.com/FelixSeptem/stele"

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=build /out/stele /usr/local/bin/stele

USER 65532:65532

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
	CMD curl -fsS "${STELE_HEALTHCHECK_URL:-http://127.0.0.1:8080/health}" >/dev/null || exit 1

ENTRYPOINT ["/usr/local/bin/stele"]