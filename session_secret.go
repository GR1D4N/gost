package main

// generatedSessionSecret is filled at image build time with
//
//	go build -ldflags "-X main.generatedSessionSecret=<random>"
//
// so every instance of one deployment verifies the same anonymous-session
// tokens. It can be overridden at runtime with GOST_SESSION_SECRET.
// Local `go run .` / `go build .` leave it empty and use a per-process secret.
var generatedSessionSecret = ""
