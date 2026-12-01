# syntax=docker/dockerfile:1.7
# Stoots container image, built entirely from this repository.
#
#   docker buildx build --build-arg VERSION=0.1.0 -t stoots .

# stage 1: bundle the web assets, and collect the licences of the JavaScript dependencies
FROM --platform=${BUILDPLATFORM} node:lts-alpine AS bundler
WORKDIR /src
COPY web web
RUN (command -v yarn >/dev/null || npm install -g yarn@1.22.22) && \
    yarn --cwd ./web/source install --frozen-lockfile && \
    yarn --cwd ./web/source ts-patch install && \
    yarn --cwd ./web/source build && \
    for f in $(find ./web/source/node_modules | grep -iE '.*/license(\.\w+)?$'); do \
        printf -- '----------------------------------------------------------\n\n%s:\n\n' "$f"; cat "$f"; echo; \
    done > /js-licenses.txt && \
    rm -rf ./web/source

# stage 2: build the binary, the API reference and the licence bundle
FROM --platform=${BUILDPLATFORM} golang:1.26-alpine AS builder
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY . .
COPY --from=bundler /js-licenses.txt /tmp/js-licenses.txt
RUN go run ./vendor/github.com/go-swagger/go-swagger/cmd/swagger generate spec --scan-models --exclude-deps -o web/assets/swagger.yaml && \
    sed -i "s/REPLACE_ME/${VERSION}/" web/assets/swagger.yaml && \
    sh ./scripts/bundle_licenses.sh && \
    cat /tmp/js-licenses.txt >> web/assets/all_licenses.txt
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath \
        -tags "netgo osusergo static_build timetzdata nomsgpack stdlibjson" \
        -ldflags "-s -w -extldflags '-static' -X 'main.Version=${VERSION}'" \
        -o /out/stoots ./cmd/stoots

# stage 3: the image itself
FROM alpine:3.24 AS executor

# run as a non-root user:group
USER 1000:1000

# Docker's WORKDIR makes these folders, owned by 1000:1000, without needing
# to run anything for the target platform. /stoots is where Stoots runs from.
WORKDIR "/stoots/storage"
WORKDIR "/stoots/.cache"
WORKDIR "/stoots"

COPY --chown=1000:1000 --from=builder /out/stoots /stoots/stoots
COPY --chown=1000:1000 --from=bundler /src/web /stoots/web
COPY --chown=1000:1000 --from=builder /src/web/assets/swagger.yaml /stoots/web/assets/swagger.yaml
COPY --chown=1000:1000 --from=builder /src/web/assets/all_licenses.txt /stoots/web/assets/all_licenses.txt

LABEL org.opencontainers.image.title="Stoots" \
      org.opencontainers.image.description="A fast, light, safety-focused ActivityPub server." \
      org.opencontainers.image.url="https://docs.stoots.stuxie.dev" \
      org.opencontainers.image.source="https://github.com/StuxieDev/Stoots" \
      org.opencontainers.image.vendor="StuxieDev" \
      org.opencontainers.image.licenses="AGPL-3.0-or-later"

VOLUME [ "/stoots/storage", "/stoots/.cache" ]
ENTRYPOINT [ "/stoots/stoots", "server", "start" ]
