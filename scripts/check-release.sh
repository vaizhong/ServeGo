#!/usr/bin/env bash
# Run in the source checkout on a Linux amd64 release runner.
set -euo pipefail

tag=$(git describe --tags --exact-match)
prefix="dist/servego_${tag#v}_"
(cd dist && sha256sum --check SHA256SUMS)

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
for target in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64 windows_amd64 source; do
  dir="$work/$target"
  mkdir "$dir"
  case "$target" in
    windows_amd64|source) unzip -q "$prefix$target.zip" -d "$dir" ;;
    *) tar -xzf "$prefix$target.tar.gz" -C "$dir" ;;
  esac
  for file in LICENSE THIRD_PARTY_NOTICES.txt *.md docs/*.md docs/images/*.png examples/servers.csv web/public/servego.svg; do
    cmp "$file" "$dir/$file"
  done
  case "$target" in
    windows_amd64) test -s "$dir/servego.exe" ;;
    source) diff -u <(git ls-files | LC_ALL=C sort) <(cd "$dir" && find . -type f -printf '%P\n' | LC_ALL=C sort) ;;
    *) test -x "$dir/servego" ;;
  esac
done

"$work/linux_amd64/servego" version | grep -Fx "ServeGo $tag (linux/amd64)"
