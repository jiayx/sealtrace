#!/usr/bin/env bash
set -euo pipefail
keys="${SEALTRACE_KEYS:-$HOME/.local/share/sealtrace-signing}"
tools="$ANDROID_HOME/build-tools/36.0.0"
"$tools/apksigner" sign --ks "$keys/sealtrace.p12" --ks-key-alias sealtrace \
  --ks-pass "file:$keys/password" --out dist/SealTrace.apk dist/SealTrace-unsigned.apk
"$tools/apksigner" verify --verbose --print-certs dist/SealTrace.apk
