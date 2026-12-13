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

# Answers are compiled in the Go Playground, so the runtime image needs
# neither a Go toolchain nor a writable filesystem.
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/gost /usr/local/bin/gost
ENV GOST_ADDR=0.0.0.0:8787 \
    GOST_OPEN=false
EXPOSE 8787
ENTRYPOINT ["/usr/local/bin/gost"]
