#!/usr/bin/env bash
set -euo pipefail
real=$(command -v bazel)
mkdir -p "$RUNNER_TEMP/bazel-cached" "$HOME/.cache/seeds-bazel"
# rtly ignores every rc file, so the flags go on Bazel's command line. The action puts a random
# folder on PATH, which would change every cache key without the strict environment.
cat > "$RUNNER_TEMP/bazel-cached/bazel" <<EOF
#!/usr/bin/env bash
case " \$* " in
  *" build "* | *" test "*)
    exec "$real" "\$@" "--disk_cache=$HOME/.cache/seeds-bazel/disk" \\
      "--repository_cache=$HOME/.cache/seeds-bazel/repos" --incompatible_strict_action_env
    ;;
esac
exec "$real" "\$@"
EOF
chmod +x "$RUNNER_TEMP/bazel-cached/bazel"
echo "$RUNNER_TEMP/bazel-cached" >> "$GITHUB_PATH"
