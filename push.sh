#!/usr/bin/env bash
set -e

cd "$(dirname "$0")"

ARCH="${1:-amd64}"
REMOTE_USER="root"
REMOTE_HOST="39.97.177.28"
REMOTE_DIR="/data/wwwroot/auth"

mkdir -p ./exe

# 二进制
#CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -o ./exe/apps.bin main.go
# 混淆二进制
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 garble -literals -tiny build -o ./exe/apps.bin main.go
echo "build success: ./exe/apps.bin ($ARCH)"

scp ./exe/apps.bin "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_DIR}/"
echo "upload success: ${REMOTE_HOST}:${REMOTE_DIR}/apps.bin"