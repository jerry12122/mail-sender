#!/usr/bin/env bash
# Cross-compile and package every supported platform into dist/.
# Usage: scripts/build.sh <version>
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:?usage: scripts/build.sh <version>}
rm -rf dist
mkdir dist

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${target%/*} arch=${target#*/}
  name=mail-sender_${version}_${os}_${arch}
  bin=mail-sender
  [ "$os" = windows ] && bin=mail-sender.exe

  mkdir "dist/$name"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags='-s -w' -o "dist/$name/$bin" .
  cp LICENSE readme.md Readme_en.md config.example.yaml "dist/$name/"

  if [ "$os" = windows ]; then
    (cd "dist/$name" && zip -q "../$name.zip" ./*)
  else
    tar -czf "dist/$name.tar.gz" -C "dist/$name" .
  fi
  rm -r "dist/${name:?}"
done

(cd dist && sha256sum -- * > checksums.txt && cat checksums.txt)
