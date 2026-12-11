# Build go app
FROM golang:1.25-bookworm AS go

ENV BUILD_HOME /build
WORKDIR $BUILD_HOME

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /saturn -ldflags="-s -w" ./cmd/saturn/main.go

# Link intermediate container for python
FROM python:3.12-slim-bookworm as python

# Toolchains that compile Python, C++ and Rust submissions into WebAssembly
# components (see wasm/build-bot.sh). Everything lands in /opt/wasm.
FROM debian:bookworm-slim AS wasm
ARG TARGETARCH
ARG RUST_VERSION=1.100.1
ARG WASI_SDK_VERSION=34
ARG WASM_TOOLS_VERSION=1.264.0
ARG WIT_BINDGEN_VERSION=0.64.0
ENV RUSTUP_HOME=/opt/wasm/rust/rustup \
  CARGO_HOME=/opt/wasm/rust/cargo
RUN apt-get update && \
  apt-get install -y --no-install-recommends ca-certificates curl gcc libc6-dev && \
  rm -rf /var/lib/apt/lists/*
RUN set -eu; \
  case "${TARGETARCH:-amd64}" in \
    amd64) ARCH=x86_64; SDK_ARCH=x86_64 ;; \
    arm64) ARCH=aarch64; SDK_ARCH=arm64 ;; \
    *) echo "unsupported arch: $TARGETARCH" >&2; exit 1 ;; \
  esac; \
  mkdir -p /opt/wasm/bin /opt/wasm/wasi-sdk; \
  curl -fsSL "https://github.com/WebAssembly/wasi-sdk/releases/download/wasi-sdk-${WASI_SDK_VERSION}/wasi-sdk-${WASI_SDK_VERSION}.0-${SDK_ARCH}-linux.tar.gz" \
    | tar -xz --strip-components=1 -C /opt/wasm/wasi-sdk; \
  curl -fsSL "https://github.com/bytecodealliance/wasm-tools/releases/download/v${WASM_TOOLS_VERSION}/wasm-tools-${WASM_TOOLS_VERSION}-${ARCH}-linux.tar.gz" \
    | tar -xz --strip-components=1 -C /opt/wasm/bin --wildcards '*/wasm-tools'; \
  curl -fsSL "https://github.com/bytecodealliance/wit-bindgen/releases/download/v${WIT_BINDGEN_VERSION}/wit-bindgen-${WIT_BINDGEN_VERSION}-${ARCH}-linux.tar.gz" \
    | tar -xz --strip-components=1 -C /opt/wasm/bin --wildcards '*/wit-bindgen'; \
  curl -fsSL https://sh.rustup.rs | sh -s -- -y --no-modify-path --profile minimal \
    --default-toolchain "${RUST_VERSION}" --target wasm32-wasip2; \
  /opt/wasm/bin/wasm-tools --version; /opt/wasm/bin/wit-bindgen --version; /opt/wasm/wasi-sdk/bin/clang --version
# Vendor the crates that Rust submissions may use, so builds run offline.
COPY wasm/rust-vendor-template /tmp/rust-vendor-template
RUN cd /tmp/rust-vendor-template && \
  /opt/wasm/rust/cargo/bin/cargo vendor --locked /opt/wasm/rust/vendor
COPY wasm/build-bot.sh /opt/wasm/bin/build-bot.sh
RUN chmod 0755 /opt/wasm/bin/build-bot.sh && chmod -R a+rX /opt/wasm

FROM eclipse-temurin:21-jdk

# Setup - Install JDK8 (base image provides JDK21)
# Add Ubuntu universe repository for openjdk-8
# RUN apt-get update && \
#   apt-get install -y software-properties-common && \
#   add-apt-repository ppa:openjdk-r/ppa -y && \
#   apt-get update && \
#   apt-get install -y openjdk-8-jdk && \
#   apt-get clean && \
#   rm -rf /var/lib/apt/lists/*
RUN apt-get update && \
  apt-get install -y --no-install-recommends \
      ca-certificates wget gnupg && \
  wget -qO - https://packages.adoptium.net/artifactory/api/gpg/key/public \
      | gpg --dearmor -o /usr/share/keyrings/adoptium.gpg && \
  echo "deb [signed-by=/usr/share/keyrings/adoptium.gpg] https://packages.adoptium.net/artifactory/deb $(. /etc/os-release && echo $VERSION_CODENAME) main" \
> /etc/apt/sources.list.d/adoptium.list && \
  apt-get update && \
  apt-get install -y --no-install-recommends temurin-8-jdk && \
  java -version && \
  rm -rf /var/lib/apt/lists/*

# Copy Python executable, libraries, standard library, site-packages, include files, binary files, and Python path
COPY --from=python /usr/local/bin/python3.12 /usr/local/bin/python3.12
COPY --from=python /usr/local/lib/libpython3.* /usr/local/lib/
COPY --from=python /usr/local/lib/python3.12 /usr/local/lib/python3.12
COPY --from=python /usr/local/include/python3.12 /usr/local/include/python3.12
COPY --from=python /usr/local/bin/pip* /usr/local/bin/
ENV PYTHONPATH=/usr/local/lib/python3.12:/usr/local/lib/python3.12/site-packages

# Install google cloud package for use in the scaffold
RUN python3.12 -m pip install google-cloud-storage

# WebAssembly toolchains (Python, C++, Rust submissions). gcc is the host
# linker cargo needs for build scripts and proc macros such as wit-bindgen's.
# git lets go-git clone local scaffolds in development.
ARG COMPONENTIZE_PY_VERSION=0.25.0
ARG RUST_VERSION=1.100.1
COPY --from=wasm /opt/wasm /opt/wasm
RUN apt-get update && \
  apt-get install -y --no-install-recommends gcc libc6-dev git && \
  rm -rf /var/lib/apt/lists/* && \
  python3.12 -m pip install "componentize-py==${COMPONENTIZE_PY_VERSION}"
ENV WASM_HOME=/opt/wasm \
  RUSTUP_HOME=/opt/wasm/rust/rustup \
  RUSTUP_TOOLCHAIN=${RUST_VERSION} \
  PATH=/opt/wasm/bin:/opt/wasm/rust/cargo/bin:$PATH

# Install Docker CLI for containerized execution
# Note: We only install the CLI, not the daemon. Saturn will use the host's Docker daemon via socket mounting.
RUN apt-get update && \
  apt-get install -y \
  ca-certificates \
  curl \
  gnupg && \
  install -m 0755 -d /etc/apt/keyrings && \
  curl -fsSL https://download.docker.com/linux/debian/gpg | gpg --dearmor -o /etc/apt/keyrings/docker.gpg && \
  chmod a+r /etc/apt/keyrings/docker.gpg && \
  echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/debian bookworm stable" | \
  tee /etc/apt/sources.list.d/docker.list > /dev/null && \
  apt-get update && \
  apt-get install -y docker-ce-cli && \
  apt-get clean && \
  rm -rf /var/lib/apt/lists/*

# Create battlecode user for running containerized tasks
# Use UID/GID 10000 to avoid conflicts with existing system users
RUN groupadd -g 10000 battlecode && \
  useradd -u 10000 -g battlecode -m -s /bin/bash battlecode

ENV APP_HOME /app
WORKDIR $APP_HOME

ARG REVISION_ARG=nightly
ENV SATURN_REVISION=$REVISION_ARG

EXPOSE 8005

COPY --from=go /saturn .
ENTRYPOINT ["./saturn"]
