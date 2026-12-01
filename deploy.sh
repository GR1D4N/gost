#!/bin/sh
set -eu

# One-command Docker deployment after cloning the repository.
docker compose up -d --build
