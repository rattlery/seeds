#!/usr/bin/env bash
set -euo pipefail

usage="usage: run.sh <checkout of rattlery/seeds> [work folder]"
[ $# -ge 1 ] || {
  echo "$usage" >&2
  exit 2
}
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir -p "${2:-$HOME/.cache/planted-bugs}"
work=$(cd "${2:-$HOME/.cache/planted-bugs}" && pwd)
bazel=${BAZEL:-bazel}
limit=${LIMIT:-2400}
rattle=${RATTLE:-$work/toolchain/src/rattle}
results=$work/results.csv
packages=(hex base64 semver varint luhn)

for tool in "$bazel" gcc curl tar sha256sum timeout patch; do
  command -v "$tool" >/dev/null || {
    echo "$tool is needed" >&2
    exit 2
  }
done

# The toolchain package github.com/rattlery/rattle-toolchain 0.1.2, the compiler these results come from.
sum=27936da2e3019dfa4f1a0d5e733d281cfeb16bfb6751257f3d774a635a124cfe
if [ -z "${RATTLE:-}" ] && [ ! -x "$rattle/build/rattle" ]; then
  curl -fsSL --retry 3 -o "$work/toolchain.tar.gz" "https://files.rattlery.com/a/$sum"
  echo "$sum  $work/toolchain.tar.gz" | sha256sum -c --quiet
  mkdir -p "$work/toolchain"
  tar -xzf "$work/toolchain.tar.gz" -C "$work/toolchain"
  mkdir -p "$rattle/build"
  cp "$work/toolchain/bin/rattle" "$rattle/build/rattle"
fi
rattle=$(cd "$rattle" && pwd)

mkdir -p "$work/logs" "$work/ws"
[ -f "$results" ] || echo "package,bug,refused" >"$results"

workspace() {
  local ws=$work/ws/$1
  rm -rf "$ws"
  cp -a "$repo/$1" "$ws"
  if [ -f "$rattle/.bazelversion" ]; then cp "$rattle/.bazelversion" "$ws/"; fi
  cat >"$ws/MODULE.bazel" <<EOF
module(name = "recheck", version = "0.0.0")

bazel_dep(name = "rattle")
bazel_dep(name = "rules_cc", version = "0.2.18")
bazel_dep(name = "rules_python", version = "1.7.0")
bazel_dep(name = "rules_shell", version = "0.8.0")
local_path_override(module_name = "rattle", path = "$rattle")
EOF
  cat >"$ws/.bazelrc" <<EOF
build --incompatible_strict_action_env
build --sandbox_default_allow_network=false
build --repository_cache=$work/repository-cache
build --repo_contents_cache=
EOF
}

build() {
  local pkg=$1 log=$2
  shift 2
  (cd "$work/ws/$pkg" && timeout -k 30 "$limit" "$bazel" --batch --nohome_rc --nosystem_rc \
    --output_user_root="$work/out/$pkg" build --color=no --curses=no --disk_cache="$work/disk-cache" \
    "$@" "//:$pkg") >"$log" 2>&1
}

# Sets outcome to passed, refused or failed. Only a failed contract or theorem check is a refusal.
check() {
  local pkg=$1 log=$work/logs/$1-$2 status=0
  outcome=failed
  build "$pkg" "$log.compile.log" --output_groups=code || return 0
  build "$pkg" "$log.proof.log" || status=$?
  if [ "$status" -eq 0 ]; then
    outcome=passed
  elif [ "$status" -eq 1 ] && grep -Eq 'ERROR: .*: Checking the (contracts|theorem) of //[^ ]* failed' "$log.proof.log"; then
    outcome=refused
  fi
}

for pkg in "${packages[@]}"; do
  workspace "$pkg"
  check "$pkg" unchanged
  if [ "$outcome" != passed ]; then
    echo "$pkg: the unchanged package does not prove, see $work/logs" >&2
    exit 1
  fi
  for patch in "$here/patches/$pkg"/*.patch; do
    bug=$(basename "$patch" .patch)
    if grep -q "^$pkg,$bug," "$results"; then continue; fi
    workspace "$pkg"
    patch -s -p2 --no-backup-if-mismatch -d "$work/ws/$pkg" -i "$patch"
    check "$pkg" "$bug"
    case $outcome in
      refused) echo "$pkg,$bug,yes" | tee -a "$results" ;;
      passed) echo "$pkg,$bug,no" | tee -a "$results" ;;
      *) echo "$pkg,$bug: the build failed for another reason, see $work/logs" >&2 ;;
    esac
  done
done
echo "results in $results"
