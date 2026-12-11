# syntax=docker/dockerfile:1

FROM node:26-alpine AS frontend
WORKDIR /src
COPY package.json package-lock.json .npmrc ./
# The `syntax` directive at the top of the file is BuildKit's frontend, which is what the
# cache mounts below need: they keep npm's downloads and the Go build cache on the builder
# between builds instead of inside a layer that is thrown away. A changed .go file then costs
# a rebuild of the packages that depend on it — a few seconds — rather than of the standard
# library too. The first build on a machine, and one after a dependency change, still fetches
# and compiles everything.
RUN --mount=type=cache,target=/root/.npm npm ci
COPY scripts/build.mjs scripts/ui.jsx scripts/tailwind-compat.js scripts/math.js scripts/
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY *.go ./
COPY internal ./internal
COPY web ./web
COPY --from=frontend /src/web/vendor ./web/vendor
# Any change to the Go sources invalidates the copies above, so this build runs on most
# deploys; the cache mount is what keeps it quick.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /shartifacts .

# The Rust toolchain for the runner: the official image's, moved out of rustup's layout so
# the runner runs its cargo and rustc directly. Its host target is musl, whose binaries are
# static, which is what backends need to start in their sandbox.
FROM rust:1.100-alpine3.24 AS rust
RUN cp -a "$(rustc --print sysroot)" /opt/rust

# The app runner sidecar: the same binary, with the Go and Rust toolchains that build app
# backends. It runs them with only the apps directory mounted (compose.yaml), never the
# artifacts. gcc and musl-dev are Rust's linker and the C library it links into each
# binary; they also compile the C inside crates such as rusqlite's bundled SQLite.
FROM golang:1.27-alpine AS runner
RUN apk add --no-cache gcc musl-dev \
    && addgroup -g 10001 app && adduser -D -u 10001 -G app app && mkdir /apps && chown app:app /apps
COPY --from=rust /opt/rust /usr/local/rust
COPY --from=backend /shartifacts /usr/local/bin/shartifacts
ENV PATH=/usr/local/rust/bin:$PATH GOTOOLCHAIN=local CGO_ENABLED=0 SHARTIFACTS_RUNNER_LISTEN=:8090 SHARTIFACTS_APPS_DIR=/apps
USER app
EXPOSE 8090
VOLUME /apps
HEALTHCHECK --interval=30s --timeout=3s CMD wget -q -O /dev/null http://127.0.0.1:8090/healthz || exit 1
ENTRYPOINT ["shartifacts", "-runner"]

# shartifacts itself (the default target). Configure it with SHARTIFACTS_* environment
# variables or flags after the image name; docs/configuration.md lists them.
FROM alpine:3.25
RUN addgroup -g 10001 app && adduser -D -u 10001 -G app app && mkdir /data && chown app:app /data
COPY --from=backend /shartifacts /usr/local/bin/shartifacts
ENV SHARTIFACTS_DATA=/data
USER app
EXPOSE 8080
VOLUME /data
HEALTHCHECK --interval=30s --timeout=3s CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["shartifacts"]
