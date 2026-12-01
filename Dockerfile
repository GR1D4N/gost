# syntax=docker/dockerfile:1

FROM golang:1.24-bookworm AS build
WORKDIR /src
ENV GOTOOLCHAIN=local GOPROXY=off GOWORK=off GO111MODULE=on
COPY go.mod ./
RUN go mod download
COPY . .
# A random build-time secret keeps signed sessions valid across all instances
# of this deployment. Override with GOST_SESSION_SECRET in Vercel if needed.
RUN secret="$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')" \
    && CGO_ENABLED=0 go build -trimpath -buildvcs=false \
       -ldflags "-X main.generatedSessionSecret=$secret" -o /out/gost .

# Runtime needs Go because user answers are checked with `go test` / `go build`.
FROM golang:1.24-bookworm AS runtime
WORKDIR /app
ENV HOME=/tmp \
    TMPDIR=/tmp \
    GOTMPDIR=/tmp \
    GOST_TMPDIR=/tmp/gost/checks \
    GOST_GOCACHE=/tmp/gost/gocache \
    GOST_GOMODCACHE=/tmp/gost/gomodcache \
    GOCACHE=/tmp/gost/gocache \
    GOMODCACHE=/tmp/gost/gomodcache \
    GOTOOLCHAIN=local \
    GOPROXY=off \
    GOSUMDB=off \
    GOWORK=off \
    GO111MODULE=on \
    GOENV=off \
    CGO_ENABLED=1 \
    GOST_ADDR=0.0.0.0:8787 \
    GOST_OPEN=false
COPY --from=build /out/gost /usr/local/bin/gost
RUN useradd --system --uid 10001 --user-group --no-create-home --home-dir /tmp gost \
    && mkdir -p /tmp/gost/checks /tmp/gost/gocache /tmp/gost/gomodcache \
    && chown -R 10001:10001 /tmp/gost
USER 10001:10001
EXPOSE 8787
ENTRYPOINT ["/usr/local/bin/gost"]
