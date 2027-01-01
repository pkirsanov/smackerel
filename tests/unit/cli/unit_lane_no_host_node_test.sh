#!/usr/bin/env bash
# Guard: the `test unit` lane must never invoke the HOST node. Node runs only in
# the image pinned by SMACKEREL_NODE_TOOLING_IMAGE (scripts/lib/node-tooling.sh),
# so the Air, evo-x2 and CI test with the same runtime.
#   A. behavioral: run each Node-backed unit test with a PATH whose `node` is a
#      tripwire (exit 97 + marker); both must still pass and the marker must not
#      exist.
#   B. static: no bare `node` command / `command -v node` in the Node-backed
#      tests; the image tag is defined only in node-tooling.sh.
#   C. drift: the pinned image's Node major equals the workflows' setup-node major.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
fail() { echo "FAIL: $1" >&2; exit 1; }
pass() { echo "PASS: $1"; }

TESTS=(
  "$REPO_ROOT/tests/unit/cli/spec_077_playwright_config_fail_loud_test.sh"
  "$REPO_ROOT/tests/unit/web/bug_077_002_login_session_reuse_test.sh"
)

# --- A. tripwire ---
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/bin"
cat > "$TMP/bin/node" <<SHIM
#!/bin/sh
echo "host node invoked: \$0 \$*" >> "$TMP/tripped"
echo "host node invoked by the unit lane" >&2
exit 97
SHIM
chmod +x "$TMP/bin/node"
for t in "${TESTS[@]}"; do
  rc=0
  PATH="$TMP/bin:$PATH" bash "$t" >"$TMP/out" 2>&1 || rc=$?
  if [[ -e "$TMP/tripped" ]]; then
    cat "$TMP/tripped" >&2
    fail "$(basename "$t") invoked the host node"
  fi
  [[ $rc -eq 0 ]] || { tail -20 "$TMP/out" >&2; fail "$(basename "$t") failed under the node tripwire (rc=$rc)"; }
  pass "$(basename "$t") passes with a tripwire host node and never calls it"
done

# --- B. static ---
for t in "${TESTS[@]}"; do
  if grep -Eq '(command -v node|^[[:space:]]*(env [^#]*)?node[[:space:]\\]|\$\(node[[:space:]])' "$t"; then
    grep -En 'command -v node|^[[:space:]]*(env [^#]*)?node[[:space:]\\]|\$\(node[[:space:]]' "$t" >&2
    fail "$(basename "$t") contains a bare host node invocation"
  fi
done
pass "no bare host node invocation in the Node-backed unit tests"

defs="$(grep -rEl 'node:[0-9]+(\.[0-9]+)*-' "$REPO_ROOT/smackerel.sh" "$REPO_ROOT/scripts" "$REPO_ROOT/tests/unit" 2>/dev/null | grep -v unit_lane_no_host_node_test.sh || true)"
[[ "$defs" == "$REPO_ROOT/scripts/lib/node-tooling.sh" ]] || fail "node image tag must be defined only in scripts/lib/node-tooling.sh, found: $defs"
pass "node image tag defined in exactly one place"

# --- C. drift vs CI ---
# shellcheck source=../../../scripts/lib/node-tooling.sh
source "$REPO_ROOT/scripts/lib/node-tooling.sh"
img_major="${SMACKEREL_NODE_TOOLING_IMAGE#node:}"; img_major="${img_major%%.*}"
for wf in ci.yml e2e-ui.yml; do
  wf_major="$(grep -E "node-version:" "$REPO_ROOT/.github/workflows/$wf" | head -n1 | tr -dc '0-9.' | cut -d. -f1)"
  [[ "$wf_major" == "$img_major" ]] || fail "$wf setup-node major '$wf_major' != pinned image major '$img_major'"
done
pass "pinned image major ($img_major) matches CI setup-node"
echo "unit_lane_no_host_node: OK"
