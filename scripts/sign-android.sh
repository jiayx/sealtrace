#!/usr/bin/env bash
set -euo pipefail
keys="${SEALTRACE_KEYS:-$HOME/.local/share/sealtrace-signing}"
tools="$ANDROID_HOME/build-tools/36.0.0"
for name in SealTrace SealTrace-arm64; do
  "$tools/apksigner" sign --ks "$keys/sealtrace.p12" --ks-key-alias sealtrace \
    --ks-pass "file:$keys/password" --out "dist/$name.apk" "dist/$name-intermediate.apk"
  "$tools/apksigner" verify --verbose --print-certs "dist/$name.apk"
done
