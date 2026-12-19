# SPDX-License-Identifier: Apache-2.0
# Copyright (C) 2026 SukramJ.
#
# One static binary in an image without a shell. A release builds this file
# for each architecture and publishes the image (.github/workflows/
# release.yml); on the development channel the Supervisor builds it from
# the App directory, with buildx and BUILD_VERSION
# (supervisor/apps/build.py:216-260 @6ebc26e). Both base images are pinned
# by digest, which Dependabot moves. The compiler runs on the build host
# and cross-compiles: Go needs no emulation for another architecture.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
ARG BUILD_VERSION=0.0.0-dev
ARG TARGETARCH
ENV CGO_ENABLED=0 GOARCH=$TARGETARCH
# Dependencies come from vendor/; the build fetches nothing.
RUN go build -mod=vendor -trimpath \
      -ldflags="-s -w -X github.com/SukramJ/ha-airlock/internal/build.Version=${BUILD_VERSION}" \
      -o /out/ha-airlock ./cmd/ha-airlock
# The helper that alone may read a secrets.yaml (apparmor.txt, ADR 0020).
RUN go build -mod=vendor -trimpath -ldflags="-s -w" \
      -o /out/ha-airlock-secrets ./cmd/ha-airlock-secrets
# The licence texts of what the binaries are built from travel with them:
# Go's own and every vendored module's (THIRD-PARTY-NOTICES.md).
RUN { printf '== Go (the standard library and runtime)\n\n'; cat "$(go env GOROOT)/LICENSE"; \
      for f in $(find vendor -type f -name 'LICENSE*' | sort); do \
        printf '\n== %s\n\n' "${f#vendor/}"; cat "$f"; done; } > /out/LICENSES

# The process runs as root inside the container: the Supervisor creates the
# App's /data directory as root and does not hand it over
# (supervisor/apps/app.py:998-1002 at 98a2322), and the audit log and the
# credential live there. The container itself gets no extra privilege.
FROM gcr.io/distroless/static-debian12@sha256:d75cdd72874d4790092fcb1b058493ecf6bb5bf2b2b897045b00ff01d91843f2
COPY --from=builder /out/ha-airlock /app/ha-airlock
COPY --from=builder /out/ha-airlock-secrets /app/ha-airlock-secrets
COPY --from=builder /out/LICENSES /app/LICENSES
ENTRYPOINT ["/app/ha-airlock"]
CMD ["serve"]
