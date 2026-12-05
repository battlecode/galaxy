# Build go app
FROM golang:1.23.4-bookworm AS go

ENV BUILD_HOME /build
WORKDIR $BUILD_HOME

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /saturn -ldflags="-s -w" ./cmd/saturn/main.go

# Link intermediate container for python
FROM python:3.12-slim-bookworm as python

FROM eclipse-temurin:21-jdk

# Setup - Install JDK8 (base image provides JDK21)
RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates wget gnupg && \
    wget -qO /tmp/adoptium.key https://packages.adoptium.net/artifactory/api/gpg/key/public && \
    gpg --dearmor -o /usr/share/keyrings/adoptium.gpg /tmp/adoptium.key && \
    echo "deb [signed-by=/usr/share/keyrings/adoptium.gpg] https://packages.adoptium.net/artifactory/deb $(. /etc/os-release && echo $VERSION_CODENAME) main" \
      > /etc/apt/sources.list.d/adoptium.list && \
    apt-get update && \
    apt-get install -y --no-install-recommends temurin-8-jdk && \
    ln -s /usr/lib/jvm/temurin-8-jdk-$(dpkg --print-architecture) /usr/lib/jvm/java-8-openjdk-amd64 && \
    apt-get clean && \
    rm -f /tmp/adoptium.key && \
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

ENV APP_HOME /app
WORKDIR $APP_HOME

ARG REVISION_ARG=nightly
ENV SATURN_REVISION=$REVISION_ARG

EXPOSE 8005

COPY --from=go /saturn .
ENTRYPOINT ["./saturn"]
