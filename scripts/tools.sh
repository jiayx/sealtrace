#!/usr/bin/env bash
# Sourced by build.sh. Tools are local to the checkout. Always verify cached
# archives too, especially on CI where multiple builds share the cache.
nsh_version=v0.11.1
cache="$root/.build/downloads"
mkdir -p "$cache" "$root/.build/bin"
export PATH="$root/.build/bin:$PATH"

fetch() {
  local file="$cache/$1" url="$2" sha="$3"
  if [[ ! -f "$file" ]]; then
    curl --proto '=https' --proto-redir '=https' --fail --location --silent --show-error \
      --retry 3 --max-time 600 "$url" -o "$file.part"
    mv "$file.part" "$file"
  fi
  if ! echo "$sha  $file" | shasum -a 256 --check --status; then
    echo "Checksum mismatch: $file" >&2
    exit 1
  fi
}

nsh_asset() {
  fetch "$1" "https://github.com/longbridge/nsh/releases/download/$nsh_version/$1" "$2"
}

setup_nsh() {
  local name sha
  case "$(uname -s)-$(uname -m)" in
    Darwin-arm64)  name=macos-arm64;  sha=d9256eac09a4ace10a65efadf1b0251a7bd8da655676c7fa828d42bcad7ecbbd ;;
    Darwin-x86_64) name=macos-x86_64; sha=e55aea7dc651340f83a15d0a3e35955ccd40bd8e31e25bb5a3bed71bae8aa607 ;;
    Linux-x86_64)  name=linux-x86_64; sha=2458511b198e31e2c561a5ca4ac34bc84d0f4bcf3359eff6980d3c23385087b5 ;;
    *) echo "Unsupported build host" >&2; exit 1 ;;
  esac
  nsh_asset "nsh-$name.tar.gz" "$sha"
  tar -xzf "$cache/nsh-$name.tar.gz" -C .build
  export PATH="$root/.build/nsh/bin:$PATH"
  nsh --version
}

setup_android() {
  nsh_asset nsh-embed-android.zip 9102f125ad1effbe613f8ba07bb566d066819c179c7f1775907211337ca4e2c8
  unzip -oq "$cache/nsh-embed-android.zip" 'nsh-embed-android/nsh.aar' -d .build
  export ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
  export ANDROID_NDK_HOME="${ANDROID_NDK_HOME:-$ANDROID_HOME/ndk/29.0.14206865}"
}

setup_ios() {
  nsh_asset nsh-embed-ios.zip 3d01eb66dca7d8f3402506ca27c8c5fe0778e7606e972faf5f62d4787e1d6541
  unzip -oq "$cache/nsh-embed-ios.zip" 'nsh-embed-ios/NativeShell.xcframework/*' -d .build
  fetch xcodegen.zip https://github.com/yonaskolb/XcodeGen/releases/download/2.49.1/xcodegen.zip \
    85a9fc411a8d0c1679093b9cd56f6cc4d6b360758eb8a0819cc730e10730f63b
  unzip -oq "$cache/xcodegen.zip" -d .build
  export PATH="$root/.build/xcodegen/bin:$PATH"
}
