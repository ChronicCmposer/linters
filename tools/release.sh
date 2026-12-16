#!/bin/sh
set -eu

if [ "$#" -gt 1 ]; then
  echo "usage: $0 [output-dir]" >&2
  exit 2
fi

version=$(git describe --tags --exact-match HEAD 2>/dev/null) || {
  echo "release: HEAD must have an exact tag vX.Y.Z" >&2
  exit 1
}
if ! printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$'; then
  echo "release: tag '$version' is not vX.Y.Z" >&2
  exit 1
fi
if [ "$(git cat-file -t "refs/tags/$version")" != "tag" ]; then
  echo "release: tag '$version' must be annotated" >&2
  exit 1
fi
status=$(git status --porcelain=v1 --untracked-files=all)
if [ -n "$status" ]; then
  echo "release: working tree is not clean:" >&2
  printf '%s\n' "$status" >&2
  exit 1
fi

out=${1:-dist}
mkdir -p "$out"
for lang in c rust starlark; do
  for arch in x86_64 aarch64; do
    src="bazel-bin/release/linters_${lang}_${arch}.tar.gz"
    if [ ! -f "$src" ]; then
      echo "release: missing $src; run: bazel build --config=release //release:release_tars" >&2
      exit 1
    fi
    if ! tar -xzOf "$src" --wildcards '*/BUILD-INFO.txt' | grep -qx "GIT_TAG=$version"; then
      echo "release: $src is not stamped with $version" >&2
      exit 1
    fi
    dest="$out/linters-${lang}-linux-${arch}-${version}.tar.gz"
    cp "$src" "$dest"
    chmod 0644 "$dest"
    sha256sum "$dest"
  done
done
