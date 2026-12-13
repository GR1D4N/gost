package main

// generatedSessionSecret is filled at image build time with
//
//	go build -ldflags "-X main.generatedSessionSecret=<random>"
//
// Dockerfile.vercel does this to generate a per-deployment secret shared by
// all instances of that deployment (zero-config Vercel deploys).
// GOST_SESSION_SECRET from the environment always takes precedence over
// this value (see newSessionStore and the production check in config.go).
// The generic Dockerfile never sets it, so there production requires the
// env secret. Local `go run .` leaves it empty and uses a per-process
// random secret.
var generatedSessionSecret = ""
