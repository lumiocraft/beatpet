#!/usr/bin/env sh
# Build the Windows release zip from Linux, macOS or Git Bash. Needs Go 1.26.6+.
set -eu
VERSION="${1:-1.5.0}"
mkdir -p dist
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$VERSION" -o dist/lumio-beatpet.exe .
cp LICENSE NOTICE.md README.md dist/
(cd dist && zip -q "LumioBeatPet-$VERSION-windows-amd64.zip" lumio-beatpet.exe LICENSE NOTICE.md README.md)
echo "built dist/LumioBeatPet-$VERSION-windows-amd64.zip"
