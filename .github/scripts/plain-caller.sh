#!/usr/bin/env bash
set -euo pipefail
pkg=$1
caller=".github/plain-callers/$pkg.rt"
if [ ! -f "$caller" ] || grep -qx '#!\[dialect(Rust)\]' "$pkg/src/lib.rt"; then
  echo "::error::$pkg: a plain Rattle app must be able to call it. Keep #![dialect(Rust)] out of src/lib.rt (put the code in src/all.rt) and add $caller"
  exit 1
fi
if ! grep -q "\b${pkg//-/_}::" "$caller"; then
  echo "::error::$pkg: $caller must use something from the package"
  exit 1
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
bazel build --check_visibility=false "//$dir:caller"
