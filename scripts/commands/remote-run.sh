#!/usr/bin/env bash
# Run ./smackerel.sh on a remote build host, from this working tree.
#
#   ./smackerel.sh remote-run check
#   ./smackerel.sh remote-run test unit --go
#   ./smackerel.sh remote-run test integration
#
# Sends the tree as it is now (committed or not, gitignored files excluded) to
# <SMACKEREL_REMOTE_BASE_DIR>/<name> under the remote user's home, and runs
# the repo CLI there, streaming output and the exit code back. The host needs
# git, bash, Docker and ss; it does not need GitHub access.
#
# The build host may also run the LIVE smackerel stack, so this wrapper is an
# allowlist, not a denylist: only check, lint, format --check, test unit,
# test integration and test e2e are accepted. Everything else (clean, down,
# deploy, build, up, release, ...) is refused before any network call.
#
# Required configuration (environment, normally the gitignored
# .smackerel.local.env that smackerel.sh sources; NO defaults, missing = fatal):
#   SMACKEREL_REMOTE_HOST          user@host to ssh to
#   SMACKEREL_REMOTE_BASE_DIR      checkout root relative to the remote home,
#                                  must start with smackerel-dev
#   SMACKEREL_REMOTE_LIVE_PROJECT  compose project of the live stack on that
#                                  host; its containers are health-checked
#                                  before and after every run and must not move
# Required only when the remote checkout has no .smackerel.local.env yet:
#   SMACKEREL_REMOTE_OLLAMA_URL, SMACKEREL_REMOTE_HARDWARE_TIER
# Optional:
#   SMACKEREL_REMOTE_NAME          checkout name (default: current branch)
#
# Options (before the CLI args): --print-plan  validate, snapshot, print the
# plan, and stop before any ssh/git push.
set -euo pipefail

rr_die() {
  echo "remote-run: $*" >&2
  exit 2
}

rr_usage() {
  sed -n '2,/^set -euo/p' "${BASH_SOURCE[0]}" | sed '$d' | sed 's/^# \{0,1\}//'
}

# rr_require_env NAME -> value, fatal when unset or empty.
rr_require_env() {
  local name="$1"
  local value="${!name:-}"
  [[ -n "$value" ]] || rr_die "$name is required (set it in .smackerel.local.env); no default is applied"
  printf '%s' "$value"
}

# Refuses anything that is not a plain, relative smackerel-dev path. The
# existing /home/phwp/smackerel-build-* dirs and ~/qf-dev are never reachable.
rr_validate_base_dir() {
  local base="$1"
  [[ "$base" =~ ^smackerel-dev[A-Za-z0-9._/-]*$ ]] \
    || rr_die "SMACKEREL_REMOTE_BASE_DIR must be relative and start with 'smackerel-dev' (got '$base')"
  case "/$base/" in
    */../* | */./* | *//*) rr_die "SMACKEREL_REMOTE_BASE_DIR must not contain '.', '..' or empty segments (got '$base')" ;;
  esac
}

rr_sanitize_name() {
  local name="${1//[^A-Za-z0-9._-]/-}"
  [[ -n "$name" && "$name" != "." && "$name" != ".." && "$name" != -* ]] \
    || rr_die "checkout name '$1' is not usable; set SMACKEREL_REMOTE_NAME"
  printf '%s' "$name"
}

rr_validate_host() {
  [[ "$1" =~ ^[A-Za-z0-9._-]+@[A-Za-z0-9._:-]+$ ]] \
    || rr_die "SMACKEREL_REMOTE_HOST must look like user@host (got '$1')"
}

rr_validate_project() {
  [[ "$1" =~ ^[a-z0-9][a-z0-9_-]*$ ]] \
    || rr_die "SMACKEREL_REMOTE_LIVE_PROJECT is not a valid compose project name (got '$1')"
  [[ "$1" != smackerel-test* ]] \
    || rr_die "SMACKEREL_REMOTE_LIVE_PROJECT must be the live stack, not a smackerel-test* project"
}

# rr_classify_args <cli args...>
# Prints the lane ("static", "unit", "stack") on stdout, or refuses (exit 2).
# "stack" lanes bring up the disposable smackerel-test compose project.
rr_classify_args() {
  [[ $# -gt 0 ]] || rr_die "usage: ./smackerel.sh remote-run <check|lint|format --check|test unit|test integration|test e2e> [options]"
  local arg
  local env_value=""
  local expect_env=false
  local rest=()
  for arg in "$@"; do
    if $expect_env; then
      env_value="$arg"
      expect_env=false
      continue
    fi
    case "$arg" in
      --env) expect_env=true ;;
      --env=*) env_value="${arg#*=}" ;;
      *) rest+=("$arg") ;;
    esac
  done
  $expect_env && rr_die "--env requires a value"
  case "$env_value" in
    "" | dev | test) ;;
    *) rr_die "--env '$env_value' is not allowed (only dev or test)" ;;
  esac
  # Any argument that names a destructive or non-allowlisted command is refused
  # wherever it appears, so `remote-run test clean` style tricks fail too.
  for arg in ${rest[@]+"${rest[@]}"}; do
    case "$arg" in
      clean | down | deploy | deploy-target | build | build-push | up | release | upkeep | backup | restore-test | backup-restore-test | local-client-build | auth | connector | assistant | package | logs | status | --volumes | --no-cache)
        rr_die "'$arg' is not allowed on a shared build host" ;;
    esac
  done
  local cmd="${rest[0]:-}"
  local sub="${rest[1]:-}"
  case "$cmd" in
    check | lint)
      [[ ${#rest[@]} -eq 1 ]] || rr_die "'$cmd' takes no extra arguments"
      echo static
      ;;
    format)
      [[ ${#rest[@]} -eq 2 && "$sub" == "--check" ]] || rr_die "only 'format --check' is allowed (format without --check rewrites files)"
      echo static
      ;;
    test)
      case "$sub" in
        unit)
          echo unit
          ;;
        integration | e2e)
          [[ -z "$env_value" || "$env_value" == test ]] || rr_die "test $sub runs only with --env test"
          echo stack
          ;;
        *) rr_die "'test $sub' is not allowed (allowed: unit, integration, e2e)" ;;
      esac
      ;;
    *) rr_die "'$cmd' is not allowed (allowed: check, lint, format --check, test unit|integration|e2e)" ;;
  esac
}

# The script executed on the remote host. Parameters arrive as shell-quoted
# assignments prepended by the caller (RR_*). Kept in one heredoc so it can be
# unit-checked with bash -n.
rr_remote_payload() {
  cat <<'REMOTE'
set -euo pipefail
cd "$HOME/$RR_BASE/$RR_NAME"
git checkout -q --force --detach refs/remote-run/head

# Throwaway per-checkout operator overlay; smackerel generates its own dev
# tokens, so this is the only per-machine input config generate needs.
if [ ! -f .smackerel.local.env ]; then
  [ -n "$RR_OLLAMA_URL" ] && [ -n "$RR_HARDWARE_TIER" ] || {
    echo "remote-run: remote checkout has no .smackerel.local.env and SMACKEREL_REMOTE_OLLAMA_URL / SMACKEREL_REMOTE_HARDWARE_TIER are not set" >&2
    exit 2
  }
  umask 077
  printf 'SMACKEREL_OLLAMA_URL=%s\nSMACKEREL_HARDWARE_TIER=%s\n' "$RR_OLLAMA_URL" "$RR_HARDWARE_TIER" > .smackerel.local.env
fi

live_snapshot() {
  local names n
  names="$(docker ps -a --filter "label=com.docker.compose.project=$RR_LIVE" --format '{{.Names}}' | sort)"
  [ -n "$names" ] || { echo "remote-run: no containers found for live project '$RR_LIVE'" >&2; return 1; }
  while read -r n; do
    docker inspect -f '{{.Name}} status={{.State.Status}} started={{.State.StartedAt}} health={{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}} restarts={{.RestartCount}}' "$n"
  done <<< "$names"
}

live_assert_healthy() {
  local bad
  bad="$(printf '%s\n' "$1" | grep -v -E 'status=running .*health=(healthy|none) ' || true)"
  if [ -n "$bad" ]; then
    echo "remote-run: live stack '$RR_LIVE' is not fully running/healthy:" >&2
    printf '%s\n' "$bad" >&2
    return 1
  fi
}

echo "== remote-run: live stack '$RR_LIVE' before =="
before="$(live_snapshot)"
printf '%s\n' "$before"
live_assert_healthy "$before" || exit 3

if [ "$RR_LANE" = stack ]; then
  exec 9> "$HOME/$RR_BASE/.remote-run.lock"
  flock -n 9 || { echo "remote-run: another integration/e2e run holds $HOME/$RR_BASE/.remote-run.lock" >&2; exit 3; }

  echo "== remote-run: preflight (disposable test stack) =="
  ./smackerel.sh --env test config generate > /dev/null
  envf=config/generated/test.env
  getv() { grep -E "^$1=" "$envf" | head -n1 | cut -d= -f2-; }
  proj="$(getv COMPOSE_PROJECT)"
  [ -n "$proj" ] || { echo "remote-run: COMPOSE_PROJECT missing from $envf" >&2; exit 3; }
  case "$proj" in smackerel-test*) ;; *) echo "remote-run: test COMPOSE_PROJECT '$proj' is not smackerel-test*; refusing" >&2; exit 3 ;; esac
  [ "$proj" != "$RR_LIVE" ] || { echo "remote-run: test project equals live project; refusing" >&2; exit 3; }
  fail=0
  ports="$(grep -E '^[A-Z_]*HOST_PORT=[0-9]+$' "$envf" | cut -d= -f2 | sort -u)"
  [ -n "$ports" ] || { echo "remote-run: no *_HOST_PORT keys in $envf" >&2; exit 3; }
  listening="$(ss -ltnH | awk '{print $4}')"
  for p in $ports; do
    if printf '%s\n' "$listening" | grep -q -E "[:.]$p\$"; then
      echo "remote-run: PREFLIGHT FAIL: test port $p is already listening" >&2
      fail=1
    fi
  done
  # Volumes named in the test env must not be the live stack's.
  while read -r vol; do
    case "$vol" in "$RR_LIVE"*) echo "remote-run: PREFLIGHT FAIL: test volume '$vol' collides with live project" >&2; fail=1 ;; esac
  done < <(grep -E '^[A-Z_]*VOLUME_NAME=' "$envf" | cut -d= -f2)
  for kind in "ps -a --format {{.Names}}" "volume ls --format {{.Name}}" "network ls --format {{.Name}}"; do
    # shellcheck disable=SC2086
    found="$(docker $kind | grep -E '^smackerel-test' || true)"
    if [ -n "$found" ]; then
      echo "remote-run: PREFLIGHT FAIL: existing smackerel-test* resource(s) from another run (docker ${kind%% --format*}):" >&2
      printf '%s\n' "$found" >&2
      fail=1
    fi
  done
  [ "$fail" = 0 ] || { echo "remote-run: preflight failed; nothing was started" >&2; exit 3; }
  echo "preflight OK: project=$proj ports: $(echo $ports)"
fi

echo "== remote-run: ./smackerel.sh $RR_ARGS_DISPLAY =="
rc=0
# Opt-in knobs that widen the lane (model pulls, preflight/host-guard bypass)
# are stripped here whatever the remote login environment carries.
eval "env -u SMACKEREL_TEST_OLLAMA -u SMACKEREL_PREFLIGHT_OVERRIDE -u SMACKEREL_SKIP_HOST_PREFLIGHT ./smackerel.sh $RR_ARGS_QUOTED" < /dev/null || rc=$?

echo "== remote-run: live stack '$RR_LIVE' after (exit of CLI: $rc) =="
after="$(live_snapshot)" || { echo "remote-run: LIVE STACK CHECK FAILED after run" >&2; exit 4; }
printf '%s\n' "$after"
live_assert_healthy "$after" || exit 4
if [ "$before" != "$after" ]; then
  echo "remote-run: live stack changed during the run (restart/health drift):" >&2
  diff <(printf '%s\n' "$before") <(printf '%s\n' "$after") >&2 || true
  exit 4
fi
echo "live stack unchanged and healthy"
if [ "$RR_LANE" = stack ]; then
  left="$(docker ps -a --format '{{.Names}}' | grep -E '^smackerel-test' || true)"
  [ -z "$left" ] || { echo "remote-run: WARNING smackerel-test* containers left behind:" >&2; printf '%s\n' "$left" >&2; }
fi
exit "$rc"
REMOTE
}

rr_main() {
  local print_plan=false
  case "${1:-}" in
    --self-test) exec bash "$(dirname "${BASH_SOURCE[0]}")/remote_run_test.sh" ;;
    --help | -h) rr_usage; return 0 ;;
    --print-plan) print_plan=true; shift ;;
  esac

  local lane
  lane="$(rr_classify_args "$@")" || return $?

  local host base live ollama_url tier
  host="$(rr_require_env SMACKEREL_REMOTE_HOST)"
  base="$(rr_require_env SMACKEREL_REMOTE_BASE_DIR)"
  live="$(rr_require_env SMACKEREL_REMOTE_LIVE_PROJECT)"
  rr_validate_host "$host"
  rr_validate_base_dir "$base"
  rr_validate_project "$live"
  ollama_url="${SMACKEREL_REMOTE_OLLAMA_URL:-}"
  tier="${SMACKEREL_REMOTE_HARDWARE_TIER:-}"

  local root name
  root="$(git rev-parse --show-toplevel)"
  cd "$root"
  name="$(rr_sanitize_name "${SMACKEREL_REMOTE_NAME:-$(git rev-parse --abbrev-ref HEAD)}")"

  # Snapshot the working tree as a commit without touching the real index.
  local tree commit
  RR_INDEX="$(mktemp)"
  trap 'rm -f "$RR_INDEX"' EXIT
  cp "$(git rev-parse --git-path index)" "$RR_INDEX"
  GIT_INDEX_FILE="$RR_INDEX" git add -A
  tree="$(GIT_INDEX_FILE="$RR_INDEX" git write-tree)"
  if [[ "$tree" == "$(git rev-parse 'HEAD^{tree}')" ]]; then
    commit="$(git rev-parse HEAD)"
  else
    commit="$(git commit-tree "$tree" -p HEAD -m "remote-run snapshot")"
  fi

  echo "remote-run: host=$host dir=~/$base/$name lane=$lane snapshot=$commit live=$live"
  echo "remote-run: args=$*"
  if $print_plan; then
    return 0
  fi

  local ssh_opts=(-o BatchMode=yes -o ConnectTimeout=15 -o ServerAliveInterval=30)
  # shellcheck disable=SC2029  # values validated above; meant to expand locally
  ssh "${ssh_opts[@]}" "$host" "mkdir -p ~/$base/$name && cd ~/$base/$name && { [ -d .git ] || git init -q; }"
  GIT_SSH_COMMAND="ssh ${ssh_opts[*]}" git push -q --force "$host:$base/$name" "$commit:refs/remote-run/head"

  local quoted display
  quoted="$(printf '%q ' "$@")"
  display="$*"
  {
    printf 'RR_BASE=%q RR_NAME=%q RR_LIVE=%q RR_LANE=%q RR_OLLAMA_URL=%q RR_HARDWARE_TIER=%q RR_ARGS_QUOTED=%q RR_ARGS_DISPLAY=%q\n' \
      "$base" "$name" "$live" "$lane" "$ollama_url" "$tier" "$quoted" "$display"
    rr_remote_payload
  } | ssh "${ssh_opts[@]}" "$host" "bash -s"
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  rr_main "$@"
fi
