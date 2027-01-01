#!/usr/bin/env bash
# Only the final Actions job has write access. Never replace a published tag.
set -euo pipefail
tag="${GITHUB_REF_NAME:?}"
repo="${GITHUB_REPOSITORY:?}"
[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
[[ "$tag" == "v$(jq -r .version mygo.json)" ]]
[[ "$(git rev-parse HEAD)" == "$GITHUB_SHA" ]]
cd dist
sha256sum -c SHA256SUMS
files=(SealTrace-arm64.apk SealTrace.apk SealTrace-unsigned.ipa SHA256SUMS)
review() {
  gh release view "$tag" --repo "$repo" --json isDraft,tagName,assets > "$RUNNER_TEMP/release.json"
}
if ! review; then
  gh release create "$tag" --repo "$repo" --draft --verify-tag --target "$GITHUB_SHA" \
    --title "签迹 SealTrace $tag" --notes-file ../release.md
  review
fi
state="$RUNNER_TEMP/release.json"
jq -e --arg tag "$tag" '.tagName == $tag' "$state" >/dev/null
if jq -e '.isDraft' "$state" >/dev/null; then
  gh release upload "$tag" --repo "$repo" --clobber "${files[@]}"
  review
fi
jq -e '.assets | length == 4' "$state" >/dev/null
for file in "${files[@]}"; do
  digest="sha256:$(sha256sum "$file" | cut -d' ' -f1)"
  jq -e --arg f "$file" --arg d "$digest" \
    '.assets | any(.name == $f and .state == "uploaded" and .digest == $d)' "$state" >/dev/null
  echo "$file matches uploaded SHA-256"
done
if jq -e '.isDraft' "$state" >/dev/null; then
  gh release edit "$tag" --repo "$repo" --draft=false --latest
fi
gh release view "$tag" --repo "$repo" --json url,isDraft,isPrerelease \
  --jq 'select(.isDraft == false and .isPrerelease == false) | .url' | grep -F "/releases/tag/$tag"
