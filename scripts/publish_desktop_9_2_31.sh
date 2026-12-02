#!/usr/bin/env bash
set -euo pipefail
version=$(sed -n 's/^const appVersion = "\(.*\)"$/\1/p' version.go)
test "$version" = "9.2.31"
tag="v$version-desktop"
if gh release view "$tag" --repo "$GITHUB_REPOSITORY" >/dev/null 2>&1; then
  echo "Ya existe la publicación $tag; no se sustituirá automáticamente."
  exit 1
fi
root="$ARTIFACT_ROOT"
out="$RUNNER_TEMP/cine-release"
mkdir -p "$out"
win="Selector_Cine_365_Windows_$version.exe"
intel="Selector_Cine_365_Mac_Intel_$version.zip"
arm="Selector_Cine_365_Mac_Apple_Silicon_$version.zip"
linux="Selector_Cine_365_Linux_x86_64_$version.tar.gz"
cp "$root/Linux/$linux" "$out/"
tar -tzf "$out/$linux" | grep -Fx Selector_Cine_365
cp "$root/Windows/$win" "$out/"
cp "$root/Mac_Intel/$intel" "$out/"
cp "$root/Mac_Apple_Silicon/$arm" "$out/"
for file in "$win" "$intel" "$arm" "$linux"; do test -s "$out/$file"; done
unzip -tq "$out/$intel"
unzip -tq "$out/$arm"
(cd "$out"; sha256sum "$win" "$intel" "$arm" "$linux" > SHA256SUMS.txt; sha256sum -c SHA256SUMS.txt)
for name in MANUAL_COMPLETO_SELECTOR_CINE_365 GUIA_SINCRONIZACION_SEGURA; do
  for ext in pdf docx; do test -s "$root/Manuals/$name.$ext"; done
done
# Only publish the exact tested main head. Never force-push or overwrite a release.
test "$GITHUB_REF" = "refs/heads/main"
merge_sha="$GITHUB_SHA"
git fetch --no-tags origin main
test "$(git rev-parse origin/main)" = "$merge_sha"
git diff --exit-code "$GITHUB_SHA" "$merge_sha" --
git switch --detach "$merge_sha"
for name in MANUAL_COMPLETO_SELECTOR_CINE_365 GUIA_SINCRONIZACION_SEGURA; do
  for ext in pdf docx; do cp "$root/Manuals/$name.$ext" "docs/$name.$ext"; done
done
git config user.name "github-actions[bot]"
git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
git add docs/MANUAL_COMPLETO_SELECTOR_CINE_365.{pdf,docx} docs/GUIA_SINCRONIZACION_SEGURA.{pdf,docx}
if ! git diff --cached --quiet; then git commit -m "docs: generar manuales de escritorio 9.2.31 en PDF y Word"; fi
git push origin HEAD:main
target=$(git rev-parse HEAD)
# Tag the actual merged source plus the generated manuals; only docs differ from
# the tested source. Upload to a draft before making the release public.
gh release create "$tag" "$out/$win" "$out/$intel" "$out/$arm" "$out/$linux" "$out/SHA256SUMS.txt" \
  --repo "$GITHUB_REPOSITORY" --target "$target" --title "Selector Cine 365 $version · escritorio" \
  --notes-file RELEASE_NOTES_v9_2_31_DESKTOP.md --draft
gh release view "$tag" --repo "$GITHUB_REPOSITORY" --json assets --jq '.assets[].name' | sort > "$out/actual-assets.txt"
printf '%s\n' "$win" "$intel" "$arm" "$linux" SHA256SUMS.txt | sort > "$out/expected-assets.txt"
diff -u "$out/expected-assets.txt" "$out/actual-assets.txt"
gh release edit "$tag" --repo "$GITHUB_REPOSITORY" --draft=false --latest
gh release view "$tag" --repo "$GITHUB_REPOSITORY" --json url,isDraft,tagName
