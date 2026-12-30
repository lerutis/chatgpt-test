#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir -p dist "$stage/src"
(
 cd src
 go mod verify
 go vet ./...
 GOOS=windows GOARCH=amd64 go vet ./...
 go test -race -count=1 ./...
 GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$stage/Sund.exe" .
)
cp src/*.go src/index.html src/go.mod src/go.sum "$stage/src/"
cp ./*.ps1 ./*.cmd LAS-MIG.txt DISCORD.md LICENSE-*.txt "$stage/"
cp -R connect "$stage/"
bash bundle.sh "$stage"
out="$PWD/dist/Sund-0.14-Windows-x64.zip"
(
 cd "$stage"
 sha256sum Sund.exe engine/* connect/* *.ps1 *.cmd > SHA256.txt
 zip -rq "$stage.zip" .
)
mv "$stage.zip" "$out"
unzip -tq "$out"
(cd dist && sha256sum Sund-0.14-Windows-x64.zip transmission-4.1.5.tar.xz > SHA256SUMS.txt)
