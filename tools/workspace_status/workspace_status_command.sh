#!/bin/sh
set -eu
for candidate in \
  bazel-bin/tools/workspace_status/workspace_status_/workspace_status \
  bazel-out/*/bin/tools/workspace_status/workspace_status_/workspace_status; do
  if [ -x "$candidate" ]; then
    exec "$candidate" "$@"
  fi
done
echo "workspace_status: binary not built; run: bazel build --workspace_status_command=/bin/true //tools/workspace_status:workspace_status" >&2
exit 1
