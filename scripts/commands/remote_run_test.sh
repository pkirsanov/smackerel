#!/usr/bin/env bash
# Docker-free, network-free unit harness for scripts/commands/remote-run.sh:
# command allowlist/refusals, config validation, path/name handling, and the
# guarantee that --print-plan leaves the real git index alone and never
# touches the network. Run: ./smackerel.sh remote-run --self-test
set -euo pipefail

REPO_ROOT="${REPO_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
SCRIPT="$REPO_ROOT/scripts/commands/remote-run.sh"
PASS=0

fail() { echo "FAIL: $1" >&2; exit 1; }
pass() { PASS=$((PASS + 1)); echo "PASS: $1"; }

# Valid baseline configuration; tests override single keys via CFG_* variables.
CFG_HOST="ci@build.invalid"
CFG_BASE="smackerel-dev"
CFG_LIVE="smackerel-live"
CFG_NAME="unit-test"

# plan <cli args...>: runs --print-plan with a scrubbed environment.
plan() {
  local envs=(PATH="$PATH" HOME="$HOME" SMACKEREL_REMOTE_NAME="$CFG_NAME")
  [[ -n "$CFG_HOST" ]] && envs+=(SMACKEREL_REMOTE_HOST="$CFG_HOST")
  [[ -n "$CFG_BASE" ]] && envs+=(SMACKEREL_REMOTE_BASE_DIR="$CFG_BASE")
  [[ -n "$CFG_LIVE" ]] && envs+=(SMACKEREL_REMOTE_LIVE_PROJECT="$CFG_LIVE")
  env -i "${envs[@]}" bash "$SCRIPT" --print-plan "$@" 2>&1
}

expect_refused() {
  local label="$1" needle="$2"
  shift 2
  local out rc=0
  out="$(plan "$@")" || rc=$?
  [[ $rc -eq 2 ]] || fail "$label: expected exit 2, got $rc ($out)"
  [[ "$out" == *"$needle"* ]] || fail "$label: output lacked '$needle': $out"
  [[ "$out" != *"remote-run: host="* ]] || fail "$label: reached the plan stage despite refusal"
  pass "$label refused (exit 2, '$needle')"
}

expect_ok() {
  local label="$1" needle="$2"
  shift 2
  local out rc=0
  out="$(plan "$@")" || rc=$?
  [[ $rc -eq 0 ]] || fail "$label: expected exit 0, got $rc ($out)"
  [[ "$out" == *"$needle"* ]] || fail "$label: output lacked '$needle': $out"
  pass "$label accepted ('$needle')"
}

# --- command allowlist: destructive and live-stack-adjacent commands ---
for cmd in clean down deploy deploy-target build build-push up release upkeep backup logs status package auth connector; do
  expect_refused "command '$cmd'" "not allowed" "$cmd"
done
expect_refused "clean hidden behind test" "not allowed" test unit clean
expect_refused "clean full" "not allowed" clean full
expect_refused "down --volumes" "not allowed" down --volumes
expect_refused "format without --check" "only 'format --check'" format
expect_refused "format --check extra arg" "only 'format --check'" format --check --fix
expect_refused "check with extra args" "takes no extra arguments" check --anything
expect_refused "unknown test lane" "not allowed" test e2e-ui
expect_refused "integration-light lane" "not allowed" test integration-light
expect_refused "stress lane" "not allowed" test stress
expect_refused "no args" "usage:"
expect_refused "--env prod" "--env 'prod' is not allowed" --env prod check
expect_refused "--env self-hosted" "is not allowed" --env=self-hosted test unit
expect_refused "--env dev for integration" "runs only with --env test" --env dev test integration
expect_refused "--env with no value" "--env requires a value" check --env

# --- accepted commands and lane classification ---
expect_ok "check" "lane=static" check
expect_ok "lint" "lane=static" lint
expect_ok "format --check" "lane=static" format --check
expect_ok "test unit" "lane=unit" test unit
expect_ok "test unit --go-run" "lane=unit" test unit --go --go-run 'Foo|Bar'
expect_ok "test integration" "lane=stack" test integration
expect_ok "test e2e --env test" "lane=stack" --env test test e2e
expect_ok "test e2e --go-run" "lane=stack" test e2e --go-run TestX

# --- required configuration: no defaults ---
CFG_HOST="" expect_refused "missing host" "SMACKEREL_REMOTE_HOST is required" check
CFG_BASE="" expect_refused "missing base dir" "SMACKEREL_REMOTE_BASE_DIR is required" check
CFG_LIVE="" expect_refused "missing live project" "SMACKEREL_REMOTE_LIVE_PROJECT is required" check

# --- host / dir / project validation ---
CFG_HOST="no-at-sign" expect_refused "host without user@" "must look like user@host" check
CFG_HOST="a@b;rm -rf /" expect_refused "host with shell metachars" "must look like user@host" check
CFG_BASE="qf-dev" expect_refused "base dir qf-dev" "must be relative and start with 'smackerel-dev'" check
CFG_BASE="/home/x/smackerel-dev" expect_refused "absolute base dir" "must be relative" check
CFG_BASE="smackerel-build-1f160962" expect_refused "existing smackerel-build dir" "must be relative and start with 'smackerel-dev'" check
CFG_BASE="smackerel-dev/../qf-dev" expect_refused "base dir traversal" "must not contain" check
CFG_BASE="smackerel-dev/./x" expect_refused "base dir dot segment" "must not contain" check
CFG_BASE='smackerel-dev; echo pwn' expect_refused "base dir with shell metachars" "must be relative" check
CFG_LIVE="smackerel-test" expect_refused "live project is a test project" "must be the live stack" check
CFG_LIVE="Bad Name" expect_refused "invalid live project" "not a valid compose project" check
CFG_NAME="../evil" expect_ok "name traversal is sanitised" "dir=~/smackerel-dev/..-evil" check
CFG_NAME=".." expect_refused "name '..' rejected" "is not usable" check
CFG_NAME="feat/my branch" expect_ok "branch-like name sanitised" "dir=~/smackerel-dev/feat-my-branch" check

# --- plan output and index safety ---
index_file="$(git -C "$REPO_ROOT" rev-parse --git-path index)"
[[ "$index_file" == /* ]] || index_file="$REPO_ROOT/$index_file"
before_sum="$(shasum -a 256 "$index_file" | cut -d' ' -f1)"
out="$(plan test integration)"
after_sum="$(shasum -a 256 "$index_file" | cut -d' ' -f1)"
[[ "$before_sum" == "$after_sum" ]] || fail "real git index changed during --print-plan"
pass "real git index untouched by snapshot"
[[ "$out" == *"host=ci@build.invalid dir=~/smackerel-dev/unit-test lane=stack snapshot="* ]] || fail "plan line malformed: $out"
pass "plan shows host, dir, lane and snapshot"

# --- remote payload is syntactically valid bash and carries the safety rails ---
payload="$(bash -c 'source "$1"; rr_remote_payload' _ "$SCRIPT")"
bash -n <<<"$payload" || fail "remote payload does not parse"
pass "remote payload parses"
for needle in "flock -n 9" "PREFLIGHT FAIL: test port" "existing smackerel-test* resource" "live_assert_healthy" "-u SMACKEREL_TEST_OLLAMA" "-u SMACKEREL_PREFLIGHT_OVERRIDE"; do
  [[ "$payload" == *"$needle"* ]] || fail "remote payload missing: $needle"
done
pass "remote payload has lock, port/resource preflight, live health check, opt-in strippers"
for forbidden in "docker compose down" "docker system prune" "docker rm" "docker volume rm" "docker stop" "docker kill" "clean full" "deploy"; do
  [[ "$payload" != *"$forbidden"* ]] || fail "remote payload contains destructive text: $forbidden"
done
pass "remote payload contains no destructive docker/CLI verbs"

echo "remote-run self-test: $PASS checks passed"
