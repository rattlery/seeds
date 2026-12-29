#!/usr/bin/env bash
set -euo pipefail
pkg=$1
caller=".github/plain-callers/$pkg.rt"
if [ ! -f "$caller" ]; then
  if grep -qx 'mod all;' "$pkg/src/lib.rt"; then
    echo "::error::$pkg has no plain caller: add $caller"
    exit 1
  fi
  exit 0
fi
dir="plain-caller-$pkg"
mkdir "$dir"
trap 'rm -rf "$dir"' EXIT
cp "$caller" "$dir/main.rt"
cat > "$dir/BUILD.bazel" <<EOF
load("@rattle//bazel:rules.bzl", "rattle_binary")

rattle_binary(
    name = "caller",
    srcs = ["main.rt"],
    root = "main.rt",
    deps = ["//$pkg:${pkg//-/_}", "@rattle//library/std"],
)
EOF
bazel --ignore_all_rc_files build --check_visibility=false "//$dir:caller"
