#!/bin/sh
set -eu
base=${BASE_URL:-http://127.0.0.1:18337}
auth='Authorization: Bearer development-token'
tmp=${TMPDIR:-/tmp}/fits-pipeline-smoke
mkdir -p "$tmp"
go run ./cmd/fits-simulator -output "$tmp/reference.fits"
go run ./cmd/fits-simulator -output "$tmp/science.fits" -transient
curl -fsS "$base/healthz"
curl -fsS -H "$auth" -H 'Content-Type: application/fits' --data-binary @"$tmp/reference.fits" "$base/v1/exposures?id=reference"
curl -fsS -H "$auth" -H 'Content-Type: application/fits' --data-binary @"$tmp/science.fits" "$base/v1/exposures?id=science"
curl -fsS -H "$auth" -H 'Content-Type: application/json' -d '{"version":"catalog-v1","stars":[{"id":"known-1","ra":180.003,"dec":29.997,"magnitude":12.3}]}' "$base/v1/catalog"
curl -fsS -H "$auth" -H 'Content-Type: application/json' -d '{"exposure_id":"science","reference_id":"reference"}' "$base/v1/process"
curl -fsS -H "$auth" "$base/v1/candidates?exposure_id=science"
