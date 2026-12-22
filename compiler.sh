#!/usr/bin/env bash
# Recompile les programmes du dossier dist/ (nécessite Go).
set -euo pipefail
cd "$(dirname "$0")/src"
export CGO_ENABLED=0 GOARCH=amd64
GOOS=linux go build -trimpath -ldflags '-s -w' -o ../dist/luncher-linux-amd64 .
GOOS=windows go build -trimpath -ldflags '-s -w' -o ../dist/LuncherServeur.exe .
cd ../dist
sha256sum luncher-linux-amd64 LuncherServeur.exe >SHA256SUMS
