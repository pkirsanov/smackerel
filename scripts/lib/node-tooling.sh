#!/usr/bin/env bash
# Pinned Node toolchain for the unit lane. The single place the Node image is
# named, mirroring SMACKEREL_GO_TOOLING_IMAGE in smackerel.sh. Node runs ONLY in
# this container: never the host's node, so the Air, evo-x2 and CI all test
# with the same runtime.
#
# Version choice: the PWA node:test files run under `--experimental-strip-types`
# (Node >= 22.6); CI provisions Node 22 (ci.yml, e2e-ui.yml). 22.24.0 is the
# current Node 22 LTS patch, verified to run both tests. Bump the image and the
# workflows' node-version together (tests/unit/cli/unit_lane_no_host_node_test.sh
# fails on major drift).
#
# The tests use only node built-ins and repo-local .ts files, so no npm/pnpm
# install and therefore no package-cache volume is needed or created.
SMACKEREL_NODE_TOOLING_IMAGE="node:22.24.0-bookworm-slim"

# smackerel_run_node <repo_root> [-e KEY=VALUE]... -- <node args, paths relative to repo root>
# Runs `node <args>` in the pinned image with the repo mounted read-only at
# /workspace (container user: the image default, no host secrets mounted).
smackerel_run_node() {
  local repo_root="$1"
  shift
  local env_args=()
  while [[ $# -gt 0 && "$1" != "--" ]]; do
    if [[ "$1" != "-e" || $# -lt 2 ]]; then
      echo "smackerel_run_node: expected '-e KEY=VALUE' or '--', got '$1'" >&2
      return 2
    fi
    env_args+=(-e "$2")
    shift 2
  done
  [[ "${1:-}" == "--" ]] || { echo "smackerel_run_node: missing '--'" >&2; return 2; }
  shift
  command -v docker >/dev/null 2>&1 || { echo "smackerel_run_node: docker is required" >&2; return 1; }
  docker run --rm \
    -v "$repo_root:/workspace:ro" \
    -w /workspace \
    ${env_args[@]+"${env_args[@]}"} \
    "$SMACKEREL_NODE_TOOLING_IMAGE" node "$@"
}
