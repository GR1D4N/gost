#!/bin/sh
set -eu

# Production Docker deployment.
# - Generates GOST_SESSION_SECRET into .env if it is not set anywhere.
# - Requires GOST_PLAYGROUND_URL (private Go Playground) from the
#   environment or .env; the public playground is a deliberate opt-in only.

cd "$(dirname "$0")"
touch .env
chmod 600 .env 2>/dev/null || true

env_value() {
  # $1 = variable name; echoes env value or value from .env (first match).
  eval "printf '%s' \"\${$1:-}\""
}

file_value() {
  grep -E "^$1=" .env 2>/dev/null | head -n 1 | cut -d= -f2- || true
}

set_in_env() {
  # $1 = name, $2 = value
  tmp=".env.tmp.$$"
  grep -v -E "^$1=" .env > "$tmp" || true
  printf '%s=%s\n' "$1" "$2" >> "$tmp"
  mv "$tmp" .env
  chmod 600 .env 2>/dev/null || true
}

secret="$(env_value GOST_SESSION_SECRET)"
[ -n "$secret" ] || secret="$(file_value GOST_SESSION_SECRET)"
if [ -z "$secret" ]; then
  if command -v openssl >/dev/null 2>&1; then
    secret="$(openssl rand -hex 32)"
  else
    secret="$(head -c 32 /dev/urandom | od -An -N32 -tx1 | tr -d ' \n')"
  fi
  set_in_env GOST_SESSION_SECRET "$secret"
  echo "Generated GOST_SESSION_SECRET into .env (chmod 600). Keep it safe."
fi

pg_url="$(env_value GOST_PLAYGROUND_URL)"
[ -n "$pg_url" ] || pg_url="$(file_value GOST_PLAYGROUND_URL)"
if [ -z "$pg_url" ]; then
  cat >&2 <<'EOF'
GOST_PLAYGROUND_URL is not set.

Production runs code in a PRIVATE Go Playground instance, not at
play.golang.org. Deploy one (upstream: https://github.com/golang/playground,
needs its sandbox backend with gVisor/Docker) and set e.g.:

  GOST_PLAYGROUND_URL=https://sandbox.internal.example.com ./deploy.sh

For a throwaway pilot only you may opt into the public playground:

  GOST_ALLOW_PUBLIC_PLAYGROUND=true GOST_PLAYGROUND_URL=https://play.golang.org ./deploy.sh
EOF
  exit 1
fi

# Export resolved values so docker compose interpolation sees them.
GOST_SESSION_SECRET="$secret" GOST_PLAYGROUND_URL="$pg_url" \
  docker compose up -d --build
