# syntax=docker/dockerfile:1

FROM golang:1.26-bookworm AS build
WORKDIR /src
ENV GOTOOLCHAIN=local GOPROXY=off GOWORK=off GO111MODULE=on
COPY go.mod ./
RUN go mod download
COPY . .
# Никаких секретов в образе: в проде GOST_SESSION_SECRET задаётся только
# через окружение (см. config.go, валидация при старте упадёт без него).
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /out/gost .

# Answers are compiled and tested in a private Go Playground instance
# (GOST_PLAYGROUND_URL), so the runtime image needs neither a Go toolchain
# nor a writable filesystem.
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/gost /usr/local/bin/gost
ENV GOST_ADDR=0.0.0.0:8787 \
    GOST_OPEN=false \
    GOST_ENV=production
EXPOSE 8787
ENTRYPOINT ["/usr/local/bin/gost"]
