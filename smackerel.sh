#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/scripts/lib/runtime.sh"

# Single pin for every dockerized Go tooling/test runner below. Must track the
# Go minor line in go.mod and the Dockerfile builder stage (golang:1.26.x-alpine);
# bump all three together. (R-DIR-07: a stale 1.25 pin failed the unit lane.)
SMACKEREL_GO_TOOLING_IMAGE="golang:1.26.9-bookworm"
# spec 103 — age-bounded, project-scoped, dev-plane-only unused-image reclamation
# helper (build_unused_image_prune_argv / assert_dev_plane / prune_unused_images_aged),
# wired into the `clean smart` arm below. Sourced here so the monolith can call
# the executor; the same helper is sourced directly by the Docker-free unit
# harness (scripts/commands/clean_image_reclamation_test.sh) via `clean test`.
source "$SCRIPT_DIR/scripts/lib/cleanup-image-reclamation.sh"
# Pinned Node image + smackerel_run_node (unit lane never uses host node).
source "$SCRIPT_DIR/scripts/lib/node-tooling.sh"

# Spec 061 SCOPE-06c (Round 71d) — source per-machine hardware-tier overlay
# (gitignored). Operator copies .smackerel.local.env.example → .smackerel.local.env
# and writes SMACKEREL_HARDWARE_TIER={cpu,accel}. Subcommands (notably
# `config generate`) fail-loud if the var is unset, so we just source the file
# when present and let the fail-loud guard fire downstream when it's not.
if [[ -f "$SCRIPT_DIR/.smackerel.local.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$SCRIPT_DIR/.smackerel.local.env"
  set +a
fi

# remote-run forwards its arguments verbatim to a remote build host, so it must
# see them BEFORE the global option loop below consumes --env/--check/--volumes.
if [[ "${1:-}" == "remote-run" ]]; then
  shift
  exec bash "$SCRIPT_DIR/scripts/commands/remote-run.sh" "$@"
fi

TARGET_ENV="dev"
NO_CACHE=false
FORMAT_CHECK=false
DOWN_VOLUMES=false

usage() {
  cat <<'EOF'
Usage: ./smackerel.sh [--env dev|test] <command> [options]

Commands:
  config generate             Generate config/generated/<env>.env from config/smackerel.yaml
  build [--no-cache]          Build docker images for the current environment
  backup                      Create a compressed pg_dump backup in backups/
  backup-restore-test         Spec 048 — restore a backup into a disposable postgres and verify
  auth <subcommand> [args]    Spec 060 — passthrough wrapper that forwards args
                              verbatim to `smackerel auth ...` inside the running
                              smackerel-core container (enroll|rotate|revoke|
                              list-users|bootstrap|keygen|inspect). Embedded `,`
                              in `--scope extension:bookmarks,history` is NOT split.
  mcp <command> [args]        Spec 109 — passthrough wrapper that forwards args
                              verbatim to `smackerel-core mcp ...` inside the
                              running smackerel-core container: client register|
                              issue|revoke|list|show|effective, grant add|revoke,
                              source add|remove. `client issue` prints the MCP
                              credential to stdout exactly once; never logged.
  connector <args>            BUG-056-002 — passthrough wrapper that forwards args
                              verbatim to `smackerel-core connector ...` inside the
                              running smackerel-core container (twitter
                              authorize-begin|authorize-finalize|authorize-status:
                              the User-Context OAuth 2.0 PKCE authorize flow).
  assistant <subcommand>      Spec 071 — passthrough wrapper that forwards args
                              verbatim to `smackerel-core assistant ...` inside the
                              running smackerel-core container (replay-intent
                              <trace_id>: load one persisted IntentTrace row and
                              run dry-run replay comparison).
  check                       Validate generated config and docker-compose wiring
  lint                        Run Go vet, Python ruff, and web asset validation
  format [--check]            Format Go and Python files, or check formatting
  package extension           Package browser extension for Chrome and Firefox distribution
  test unit [--go|--python] [--go-run <regex>] [--python-k <expr>] [--verbose]   Run unit tests; focused selectors require their matching language
  test integration [--go-run <regex>] Run live-stack integration validation; optionally run only matching Go integration tests
  test integration-light [--go-run <regex>] Stores-only (postgres+nats) live integration lane; LIGHT preflight floor, no core/ml build or ml_sidecar gate. Optionally run only matching Go integration tests
  test e2e [--go-package assistant] [--go-run <regex>] [--shell-run <path>] Run E2E tests; optionally run one Go package, matching Go tests, or one shell test
  test stress [--go-run <regex>] Run live-stack stress smoke test; optionally run only matching Go stress tests
  test e2e-ui [--help|--print-compose-project] Run PWA browser end-to-end UI tests via Playwright against the disposable
                              Compose project `smackerel-test-e2e-ui` (spec 077)
  test e2e-ext [--help] [-- <playwright args>] Run the MV3 Chrome extension bridge end-to-end harness in real headless
                              Chromium; self-contained (per-test recording server, no live stack) (spec 058)
  test extension-supplychain [--help] Run the LOCAL cosign sign + verify-blob proof for the chrome-bridge sideload
                              zip (sha256 binding + offline sign/verify + tamper detection) (spec 058 Scope 4)
  test pre-push               Fast host-side static gate (no Docker): the macOS/WSL
                              portability guard over the host-run operator surface
                              (smackerel.sh + scripts/). Fails on any GNU/BSD-only
                              shell construct. No bypass flag.
  remote-run <cli args>       Run check | lint | format --check | test unit|integration|e2e
                              on the remote build host (allowlist; refuses clean,
                              down, deploy, build and anything touching the live
                              stack). Needs SMACKEREL_REMOTE_HOST/_BASE_DIR/
                              _LIVE_PROJECT in .smackerel.local.env; see
                              docs/Development.md "Remote build host".
  up                          Start the stack for the current environment
  pre-flight                  Spec 099 — check host RAM/disk vs the SST minimums
                              (config/smackerel.yaml runtime.preflight.*) before
                              heavy ops; exit 0 = ok, 1 = below threshold.
                              SMACKEREL_PREFLIGHT_OVERRIDE=1 bypasses with a loud
                              WARNING. Auto-run before build, up, and
                              test integration|e2e|e2e-ui|stress.
  down [--volumes]            Stop the stack; optionally remove named volumes
  status                      Show docker status and health endpoint output
  logs [service]              Stream docker compose logs
  clean status                Show project-scoped cleanup state
  clean measure               Show docker disk usage
  clean smart                 Stop the stack (persistent volumes preserved), then
                              reclaim aged unused project images on the dev plane
                              (spec 103; gated by config/smackerel.yaml cleanup.*)
  clean full                  Stop the current stack and remove project-scoped volumes
  clean test                  Run the Docker-free cleanup image-reclamation unit
                              harness (spec 103; no Docker, no generated env)
  deploy <target>             Zero-manual deploy orchestrator (knb spec 019).
                              Sources scripts/deploy/orchestrator.sh from the
                              knb checkout resolved via $KNB_REPO_ROOT or
                              $DEPLOY_TARGETS_ROOT (default: $HOME/knb).
                              Flags forwarded to orchestrator: --source-sha,
                              --knb-rev, --auto-cleanup-stale-images,
                              --dry-run, --rollback (see orchestrator --help).
  local-client-build --target <target> [--allow-dirty] [--out-dir <dir>]
                              Spec 086 — build the Flutter Android client
                              (clients/mobile/assistant) LOCALLY, operator-sign
                              it (cosign sign-blob, trustModel local-operator),
                              and emit a local build manifest clients: block
                              (provenance local-operator) consumable by the knb
                              target adapter. The knb adapter consumes +
                              verifies; this command BUILDS + SIGNS. Target:
                              self-hosted. The REAL flutter build + operator-sign
                              run on <deploy-host>.
  deploy-target <target> <action> [args]
                              Run a deployment-target adapter action (legacy
                              spec-017/018 form; preserved for backward compat).
                              Targets: any adapter resolved by deploy/<target> or DEPLOY_TARGETS_ROOT
                              Actions: preconditions | bootstrap | apply | rollback |
                                       verify | teardown | status | manifest | params
EOF
}

require_docker() {
  command -v docker >/dev/null 2>&1 || {
    echo "docker is required" >&2
    exit 1
  }
}

run_go_tooling() {
  local script_path="$1"
  shift || true
  smackerel_prepare_tooling_git_mount_args "$SCRIPT_DIR"
  docker run --rm \
    -v "$SCRIPT_DIR:/workspace" \
    "${SMACKEREL_TOOLING_GIT_MOUNT_ARGS[@]}" \
    -v smackerel-gomod-cache:/go/pkg/mod \
    -v smackerel-gobuild-cache:/root/.cache/go-build \
    -e SMACKEREL_PREFLIGHT_OVERRIDE \
    -w /workspace \
    "$SMACKEREL_GO_TOOLING_IMAGE" bash "$script_path" "$@"
}

run_python_tooling() {
  local script_path="$1"
  shift || true
  smackerel_prepare_tooling_git_mount_args "$SCRIPT_DIR"
  docker run --rm \
    -v "$SCRIPT_DIR:/workspace" \
    "${SMACKEREL_TOOLING_GIT_MOUNT_ARGS[@]}" \
    -v smackerel-pip-cache:/root/.cache/pip \
    -w /workspace \
    python:3.12-slim bash "$script_path" "$@"
}

positional=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    --env)
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        echo "ERROR: --env requires dev or test" >&2
        exit 1
      fi
      TARGET_ENV="$2"
      shift 2
      ;;
    --env=*)
      TARGET_ENV="${1#*=}"
      shift
      ;;
    --no-cache)
      NO_CACHE=true
      shift
      ;;
    --check)
      FORMAT_CHECK=true
      shift
      ;;
    --volumes)
      DOWN_VOLUMES=true
      shift
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *)
      positional+=("$1")
      shift
      ;;
  esac
done
set -- "${positional[@]}"

smackerel_require_env_value() {
  local env_file="$1"
  local key="$2"
  local value

  value="$(smackerel_env_value "$env_file" "$key")"
  if [[ -z "$value" ]]; then
    echo "ERROR: $key missing from $env_file" >&2
    exit 1
  fi
  printf '%s\n' "$value"
}

smackerel_assert_host_ports_free() {
  local env_file="$1"
  local host_bind_address
  local compose_project
  local enable_ollama
  local port_key
  local port_value
  local wait_timeout_s=180
  local wait_interval_s=2
  local port_specs=()

  host_bind_address="$(smackerel_require_env_value "$env_file" "HOST_BIND_ADDRESS")"
  compose_project="$(smackerel_require_env_value "$env_file" "COMPOSE_PROJECT")"
  enable_ollama="$(smackerel_require_env_value "$env_file" "ENABLE_OLLAMA")"

  for port_key in CORE_HOST_PORT ML_HOST_PORT POSTGRES_HOST_PORT NATS_CLIENT_HOST_PORT NATS_MONITOR_HOST_PORT; do
    port_value="$(smackerel_require_env_value "$env_file" "$port_key")"
    port_specs+=("${port_key}=${port_value}")
  done

  if smackerel_is_truthy "$enable_ollama"; then
    port_value="$(smackerel_require_env_value "$env_file" "OLLAMA_HOST_PORT")"
    port_specs+=("OLLAMA_HOST_PORT=${port_value}")
  fi

  python3 - "$host_bind_address" "$compose_project" "$wait_timeout_s" "$wait_interval_s" "${port_specs[@]}" <<'PY'
import os
import socket
import subprocess
import sys
import time

bind_address = sys.argv[1]
compose_project = sys.argv[2]
wait_timeout_s = int(sys.argv[3])
wait_interval_s = float(sys.argv[4])
port_specs = sys.argv[5:]
ports = []


def conflict_message(key, raw_port, exc):
    return f"{key}={raw_port} on {bind_address}:{raw_port}: {exc}"


def parse_ports():
    parsed = []
    parse_errors = []
    for port_spec in port_specs:
        key, raw_port = port_spec.split("=", 1)
        try:
            port = int(raw_port)
        except ValueError:
            parse_errors.append({
                "key": key,
                "port": raw_port,
                "message": f"{key}={raw_port} is not a numeric port",
                "owners": [],
                "external_owners": [],
            })
            continue
        parsed.append((key, raw_port, port))
    return parsed, parse_errors


def bind_conflicts():
    conflicts = []
    for key, raw_port, port in ports:
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
            try:
                sock.bind((bind_address, port))
            except OSError as exc:
                conflicts.append({
                    "key": key,
                    "port": port,
                    "raw_port": raw_port,
                    "message": conflict_message(key, raw_port, exc),
                    "owners": [],
                    "external_owners": [],
                })
    return conflicts


def listen_inodes_by_port():
    inodes = {}
    for proc_file in ("/proc/net/tcp", "/proc/net/tcp6"):
        try:
            with open(proc_file, "r", encoding="utf-8") as handle:
                rows = handle.readlines()[1:]
        except OSError:
            continue
        for row in rows:
            fields = row.split()
            if len(fields) < 10 or fields[3] != "0A":
                continue
            local = fields[1]
            if ":" not in local:
                continue
            _, raw_port = local.rsplit(":", 1)
            try:
                port = int(raw_port, 16)
            except ValueError:
                continue
            inodes.setdefault(port, set()).add(fields[9])
    return inodes


def process_owners_for_ports(target_ports):
    inodes = listen_inodes_by_port()
    wanted = {inode: port for port in target_ports for inode in inodes.get(port, set())}
    owners = {port: [] for port in target_ports}
    if not wanted:
        return owners

    for pid in os.listdir("/proc"):
        if not pid.isdigit():
            continue
        fd_dir = f"/proc/{pid}/fd"
        try:
            fd_names = os.listdir(fd_dir)
        except OSError:
            continue
        matched_ports = set()
        for fd_name in fd_names:
            try:
                target = os.readlink(os.path.join(fd_dir, fd_name))
            except OSError:
                continue
            if not target.startswith("socket:[") or not target.endswith("]"):
                continue
            inode = target[8:-1]
            port = wanted.get(inode)
            if port is not None:
                matched_ports.add(port)
        if not matched_ports:
            continue

        cmdline = ""
        try:
            with open(f"/proc/{pid}/cmdline", "rb") as handle:
                cmdline = handle.read().replace(b"\x00", b" ").decode("utf-8", "replace").strip()
        except OSError:
            pass
        if not cmdline:
            try:
                with open(f"/proc/{pid}/comm", "r", encoding="utf-8") as handle:
                    cmdline = handle.read().strip()
            except OSError:
                cmdline = "<unavailable>"

        for port in matched_ports:
            owners[port].append(f"process pid={pid} cmd={cmdline}")
    return owners


def docker_owners_for_ports(target_ports):
    owners = {port: [] for port in target_ports}
    format_arg = '{{.ID}}\t{{.Names}}\t{{.Status}}\t{{.Ports}}\t{{.Label "com.docker.compose.project"}}'
    try:
        result = subprocess.run(
            ["docker", "ps", "-a", "--format", format_arg],
            check=False,
            text=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
        )
    except OSError as exc:
        for port in target_ports:
            owners[port].append(f"docker owner lookup unavailable: {exc}")
        return owners

    if result.returncode != 0:
        message = result.stderr.strip() or f"docker ps exited {result.returncode}"
        for port in target_ports:
            owners[port].append(f"docker owner lookup failed: {message}")
        return owners

    for row in result.stdout.splitlines():
        parts = row.split("\t")
        if len(parts) != 5:
            continue
        container_id, names, status, published_ports, project = parts
        for port in target_ports:
            if f":{port}->" in published_ports or f"0.0.0.0:{port}->" in published_ports or f"127.0.0.1:{port}->" in published_ports:
                owners[port].append(
                    f"docker container id={container_id} name={names} status={status} compose_project={project or '<none>'} ports={published_ports}"
                )
    return owners


def attach_owners(conflicts):
    target_ports = [conflict["port"] for conflict in conflicts if isinstance(conflict.get("port"), int)]
    process_owners = process_owners_for_ports(target_ports)
    docker_owners = docker_owners_for_ports(target_ports)
    for conflict in conflicts:
        port = conflict.get("port")
        if not isinstance(port, int):
            continue
        owners = docker_owners.get(port, []) + process_owners.get(port, [])
        if not owners:
            owners = ["no process owner visible from /proc or docker ps"]
        conflict["owners"] = owners
        external = []
        for owner in owners:
            if owner.startswith("docker container"):
                if f"compose_project={compose_project}" not in owner:
                    external.append(owner)
                continue
            if "docker-proxy" in owner or "rootlesskit" in owner:
                continue
            if "owner lookup" in owner or "no process owner visible" in owner:
                continue
            external.append(owner)
        conflict["external_owners"] = external
    return conflicts


def print_conflicts(header, conflicts):
    print(header, file=sys.stderr)
    print("Unavailable test port(s):", file=sys.stderr)
    for conflict in conflicts:
        print(f"  - {conflict['message']}", file=sys.stderr)
        for owner in conflict.get("owners", []):
            print(f"    owner: {owner}", file=sys.stderr)


ports, initial_errors = parse_ports()
if initial_errors:
    print_conflicts("ERROR: Smackerel host port preflight failed due to invalid generated port config.", initial_errors)
    sys.exit(1)

started_at = time.monotonic()
reported_wait = False

while True:
    conflicts = bind_conflicts()
    if not conflicts:
        if reported_wait:
            elapsed = time.monotonic() - started_at
            print(f"Configured test host ports became free after {elapsed:.1f}s.")
        sys.exit(0)

    attach_owners(conflicts)
    external_conflicts = [conflict for conflict in conflicts if conflict.get("external_owners")]
    if external_conflicts:
        print_conflicts(
            "ERROR: Smackerel host port preflight found non-Smackerel listener(s).",
            external_conflicts,
        )
        print("Stop the reported non-Smackerel listener before starting the disposable test stack.", file=sys.stderr)
        sys.exit(1)

    elapsed = time.monotonic() - started_at
    if elapsed >= wait_timeout_s:
        print_conflicts(
            f"ERROR: Smackerel host port preflight timed out after {wait_timeout_s}s waiting for project-scoped port release.",
            conflicts,
        )
        print("Project-scoped cleanup completed, but one or more configured test ports stayed bound.", file=sys.stderr)
        sys.exit(1)

    if not reported_wait:
        print(f"Waiting for configured test host ports to be released after project-scoped cleanup (timeout {wait_timeout_s}s)...")  # portable-ok: word "timeout" in a log message, not the timeout(1) command
        reported_wait = True
    time.sleep(wait_interval_s)
PY
}

smackerel_assert_host_resources_profile() {
  # Spec 099 — local resource pre-flight, profile-aware core. Before a gated
  # op verify available RAM + repo-fs available disk meet the SST minimums for
  # the requested profile (config/smackerel.yaml runtime.preflight.* ->
  # generated env PREFLIGHT_MIN_AVAILABLE_*[_LIGHT]). The Go evaluator
  # (cmd/preflight -> internal/preflight) exits non-zero when below threshold,
  # printing current-vs-required + remediation; that aborts the op BEFORE it
  # can OOM-die (exit 137) or fill the disk. Set SMACKEREL_PREFLIGHT_OVERRIDE=1
  # to bypass with a loud WARNING.
  #
  # Path selection is OS-aware because internal/preflight reads RAM from Linux
  # /proc/meminfo, which does NOT exist on macOS/darwin (a host-native `go run`
  # there crashes: "read host RAM: open /proc/meminfo: no such file or
  # directory", blocking every gated op — BUG-099-001):
  #   - Linux host WITH host Go: host-native `go run` (fast, no container). The
  #     Linux host IS where the containers run, so host /proc/meminfo + statfs
  #     on the real repo path are the correct "can I bring the stack up" signal.
  #   - Otherwise (macOS, OR Linux without host Go): the dockerized golang
  #     runner via run_go_tooling (require_docker first). On macOS+Docker-Desktop
  #     the stack runs inside the Docker VM, and the runner (NO --memory cgroup
  #     limit) reads THAT VM's /proc/meminfo — the SEMANTICALLY CORRECT signal,
  #     because every container shares the VM's memory, NOT the macOS host's
  #     free RAM. The repo bind-mount at /workspace makes statfs follow to the
  #     host repo fs. This keeps the guard working on macOS instead of crashing
  #     on the missing /proc/meminfo (wsl-macos-compatibility).
  #
  # Both args are required (NO-DEFAULTS): the caller MUST name the env AND the
  # threshold profile (heavy|light); preflight.sh / cmd/preflight reject a
  # missing profile — there is no hidden default.
  local target_env="$1"
  local profile="$2"
  local status=0
  if [[ "$(uname -s)" == "Linux" ]] && command -v go >/dev/null 2>&1; then
    ( cd "$SCRIPT_DIR" && go run ./cmd/preflight --env "$target_env" --repo-root "$SCRIPT_DIR" --profile "$profile" ) || status=$?
  else
    require_docker
    run_go_tooling /workspace/scripts/runtime/preflight.sh "$target_env" "$profile" || status=$?
  fi
  return "$status"
}

smackerel_assert_host_resources() {
  # Heavy back-compat wrapper. Every caller of THIS wrapper (build, up,
  # integration|e2e|stress, pre-flight) gates a HEAVY op, so the profile is
  # pinned to `heavy` here — this preserves the existing thresholds exactly.
  # The stores-only integration-light lane calls
  # smackerel_assert_host_resources_profile <env> light directly; the no-ML
  # PWA browser e2e-ui lane calls it with the `ui` profile (spec 100
  # F-100-OPT-02).
  smackerel_assert_host_resources_profile "$1" heavy
}

smackerel_prepare_test_stack_for_up() {
  local env_file="$1"

  echo "Preparing disposable test stack..."
  smackerel_compose test down --timeout 60 --remove-orphans
  smackerel_assert_host_ports_free "$env_file"
}

smackerel_stack_lock_file() {
  local target_env="$1"
  local user_id

  user_id="$(id -u)"
  printf '/tmp/smackerel-%s-%s-stack.lock\n' "$user_id" "$target_env"
}

smackerel_test_suite_lock_file() {
  local target_env="$1"
  local user_id

  user_id="$(id -u)"
  printf '/tmp/smackerel-%s-%s-test-suite.lock\n' "$user_id" "$target_env"
}

smackerel_e2e_suite_lock_file() {
  local target_env="$1"
  local user_id

  user_id="$(id -u)"
  printf '/tmp/smackerel-%s-%s-e2e-suite.lock\n' "$user_id" "$target_env"
}

smackerel_acquire_test_suite_lock() {
  local target_env="$1"
  local suite_label="$2"
  local lock_file
  local legacy_lock_file

  if [[ "${SMACKEREL_TEST_SUITE_LOCK_HELD:-0}" == "1" ]]; then
    return 0
  fi

  if ! command -v flock >/dev/null 2>&1; then
    echo "ERROR: flock is required for serialized Smackerel test-stack suite operations" >&2
    exit 1
  fi

  lock_file="$(smackerel_test_suite_lock_file "$target_env")"
  exec {SMACKEREL_TEST_SUITE_LOCK_FD}>"$lock_file"
  if ! flock -n "$SMACKEREL_TEST_SUITE_LOCK_FD"; then
    echo "ERROR: another Smackerel ${target_env} test-stack suite is already running; wait for it to finish or stop the stale runner before starting the ${suite_label} suite" >&2
    exit 73
  fi

  # Preserve compatibility with any already-running older E2E wrapper that
  # still holds the legacy E2E-only suite lock.
  legacy_lock_file="$(smackerel_e2e_suite_lock_file "$target_env")"
  exec {SMACKEREL_LEGACY_E2E_SUITE_LOCK_FD}>"$legacy_lock_file"
  if ! flock -n "$SMACKEREL_LEGACY_E2E_SUITE_LOCK_FD"; then
    echo "ERROR: another Smackerel ${target_env} E2E suite is already running; wait for it to finish before starting the ${suite_label} suite" >&2
    exit 73
  fi

  export SMACKEREL_TEST_SUITE_LOCK_HELD=1
}

smackerel_acquire_e2e_suite_lock() {
  local target_env="$1"

  if [[ "${SMACKEREL_E2E_SUITE_LOCK_HELD:-0}" == "1" ]]; then
    return 0
  fi

  smackerel_acquire_test_suite_lock "$target_env" "E2E"
  export SMACKEREL_E2E_SUITE_LOCK_HELD=1
}

smackerel_with_stack_lock() {
  local target_env="$1"
  local lock_file
  shift

  if ! command -v flock >/dev/null 2>&1; then
    echo "ERROR: flock is required for serialized Smackerel stack lifecycle operations" >&2
    exit 1
  fi

  lock_file="$(smackerel_stack_lock_file "$target_env")"
  (
    flock -x 9
    "$@"
  ) 9>"$lock_file"
}

smackerel_run_up() {
  local target_env="$1"
  local env_file="$2"
  local compose_wait_timeout_s="$3"
  local up_status

  if [[ "$target_env" == "test" ]]; then
    smackerel_prepare_test_stack_for_up "$env_file"
    # Build-fresh before the disposable test stack comes up so EVERY
    # `./smackerel.sh --env test up` reflects current source. Every CLI-driven
    # live-stack lane (integration, e2e isolated-lifecycle + shared-shell,
    # stress, and the standalone regression scripts) funnels through this one
    # code path, so this is the single choke point for the repo-wide freshness
    # convention. Without it a bare `up` silently reuses a stale prebuilt
    # smackerel-core image, so a green run can mask an unbuilt change and a red
    # run can reflect stale code — the SCN-083-K01 reconcile hazard the e2e-ui
    # lane hit. tests/integration/test_runtime_health.sh delegates freshness to
    # this path so each integration startup builds exactly once. This matches
    # the e2e-ui lane's `up --build` behavior. `--build-arg
    # GO_BUILD_TAGS=e2e` matches the `build` subcommand's test-image contract.
    # The stores-only integration-light lane bypasses this path entirely (it
    # brings up ONLY postgres+nats via `smackerel_compose ... up ... postgres
    # nats` in tests/integration/test_runtime_health_light.sh), so it is never
    # force-built. A cached build reuses layers when nothing changed.
    echo "Building disposable test stack images before up (freshness convention)..."
    smackerel_compose "$target_env" build --build-arg GO_BUILD_TAGS=e2e
    set +e
    smackerel_compose "$target_env" up -d --wait --wait-timeout "$compose_wait_timeout_s"
    up_status=$?
    set -e
    if [[ "$up_status" -eq 0 ]]; then
      set +e
      smackerel_prewarm_test_model "$env_file"
      local prewarm_status=$?
      set -e
      if [[ "$prewarm_status" -ne 0 ]]; then
        echo "Test stack prewarm failed (exit ${prewarm_status}); aborting up (spec 061 SCOPE-06a fail-loud SST contract)." >&2
      fi
      return "$prewarm_status"
    fi

    echo "Test stack start failed once (exit ${up_status}); retrying after project-scoped teardown..." >&2
    smackerel_compose "$target_env" down --timeout 60 --remove-orphans
    smackerel_assert_host_ports_free "$env_file"
    smackerel_compose "$target_env" up -d --wait --wait-timeout "$compose_wait_timeout_s"
    up_status=$?
    if [[ "$up_status" -ne 0 ]]; then
      return "$up_status"
    fi
    set +e
    smackerel_prewarm_test_model "$env_file"
    local prewarm_status=$?
    set -e
    if [[ "$prewarm_status" -ne 0 ]]; then
      echo "Test stack prewarm failed (exit ${prewarm_status}) after retry; aborting up (spec 061 SCOPE-06a fail-loud SST contract)." >&2
    fi
    return "$prewarm_status"
  fi
  smackerel_compose "$target_env" up -d --wait --wait-timeout "$compose_wait_timeout_s"
}

# Spec 061 SCOPE-06a — post-up pre-warm hook for the test stack.
# Sources the generated test env file so AGENT_PROVIDER_DEFAULT_MODEL
# and OLLAMA_URL are available, then runs scripts/runtime/stack.sh
# which performs one num_predict=1 /api/generate call to load the
# SST-resolved model into Ollama memory before the BS-002 / BS-007
# fixtures fire. Skips silently when ollama_enabled is false.
smackerel_prewarm_test_model() {
  local env_file="$1"
  local ollama_enabled
  ollama_enabled="$(smackerel_env_value "$env_file" "OLLAMA_ENABLED")"
  if [[ "$ollama_enabled" != "true" && "$ollama_enabled" != "1" ]]; then
    return 0
  fi
  (
    set -a
    # shellcheck disable=SC1090
    source "$env_file"
    set +a
    bash "$SCRIPT_DIR/scripts/runtime/stack.sh"
  )
}

smackerel_run_down() {
  local target_env="$1"
  local down_volumes="$2"

  if [[ "$down_volumes" == true ]]; then
    smackerel_compose "$target_env" down --timeout 30 -v --remove-orphans
  else
    smackerel_compose "$target_env" down --timeout 30 --remove-orphans
  fi
}

# Host resource preflight for heavy (multi-minute, multi-GB) commands.
#
# Optional and host-local: a NO-OP when the guards are not on PATH, so CI and
# other developer machines are unaffected. Turns two silent, expensive failure
# modes into an actionable refusal BEFORE a long build starts:
#   - OOM-kill (exit 137) when the shared WSL host is out of RAM
#   - disk-full wedge when C: (which backs the WSL vhdx) has no room left
# Opt out with SMACKEREL_SKIP_HOST_PREFLIGHT=1. Thresholds live in the guards.
#
# Both guards emit their banner on STDERR (`>&2`), never stdout. They are
# diagnostics, and stdout is a machine-readable channel: accessors such as
# `test e2e-ui --print-compose-project` must emit their value and nothing else.
# Without this redirect the guards' OK banner is captured by any caller reading
# stdout, which is a host-dependent failure — the guards are optional and
# host-local, so a machine without them on PATH sees a clean value and a machine
# with them sees a polluted one. Exit status is unaffected: `>&2` redirects the
# stream, not the return code, so a refusing guard still fails the command.
host_resource_preflight() {
  [[ "${SMACKEREL_SKIP_HOST_PREFLIGHT:-}" == "1" ]] && return 0

  if command -v oom-preflight.sh >/dev/null 2>&1; then
    oom-preflight.sh >&2 || return 1
  fi
  if command -v disk-preflight.sh >/dev/null 2>&1; then
    disk-preflight.sh >&2 || return 1
  fi
  return 0
}

COMMAND="${1:-help}"
shift || true

# Gate only the heavy commands; status/logs stay instant.
case "$COMMAND" in
  build | test | up)
    host_resource_preflight || exit 1
    ;;
esac

case "$COMMAND" in
  config)
    SUBCOMMAND="${1:-}"
    shift || true
    case "$SUBCOMMAND" in
      generate)
        smackerel_generate_config "$TARGET_ENV" "$@"
        ;;
      *)
        usage
        exit 1
        ;;
    esac
    ;;
  build)
    # Spec 017 scope 03 — `./smackerel.sh build --target self-hosted` runs
    # the local-build deploy pipeline (operator-key signing, SBOM,
    # Trivy gate, local-build-manifest emission). Replaces the
    # external-CI build path for accel-tier deployments. See
    # knb/specs/017-local-build-deploy-pipeline/ for the full design
    # and knb/docs/new-product-onboarding.md for the operator workflow.
    if [[ "${1:-}" == "--target" ]]; then
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        echo "ERROR: --target requires a target name (e.g. self-hosted)" >&2
        exit 1
      fi
      case "$2" in
        self-hosted)
          shift 2
          bash "$SCRIPT_DIR/scripts/commands/build-self-hosted.sh" "$@"
          exit 0
          ;;
        *)
          echo "ERROR: unknown --target value: $2 (supported: self-hosted)" >&2
          exit 1
          ;;
      esac
    fi
    # Spec 058 Scope 4 — `./smackerel.sh build --extension chrome-bridge`
    # dispatches to the Chrome Bridge extension build pipeline instead of
    # the default core/ml image build. Any other `--extension <name>` is
    # rejected fail-loud (no silent fallback to a default builder).
    if [[ "${1:-}" == "--extension" ]]; then
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        echo "ERROR: --extension requires a target name (e.g. chrome-bridge)" >&2
        exit 1
      fi
      case "$2" in
        chrome-bridge)
          bash "$SCRIPT_DIR/scripts/commands/build-chrome-bridge.sh"
          exit 0
          ;;
        *)
          echo "ERROR: unknown --extension target: $2" >&2
          exit 1
          ;;
      esac
    fi
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    smackerel_assert_host_resources "$TARGET_ENV"
    build_args=(build)
    if [[ "$NO_CACHE" == true ]]; then
      build_args+=(--no-cache)
    fi
    if [[ "$TARGET_ENV" == "test" ]]; then
      build_args+=(--build-arg GO_BUILD_TAGS=e2e)
    fi
    smackerel_compose "$TARGET_ENV" "${build_args[@]}"
    ;;
  backup)
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    bash "$SCRIPT_DIR/scripts/commands/backup.sh" --env "$TARGET_ENV"
    ;;
  auth)
    # Spec 060 Scope 3 — passthrough wrapper to `smackerel-core auth ...`
    # inside the running smackerel-core container. Args are forwarded
    # verbatim via "$@" — no flag rewriting, no comma splitting (the
    # embedded `,` in `extension:bookmarks,history` belongs to one
    # scope value). Operator MUST have `./smackerel.sh up` already; if
    # the container is not running, docker compose exec fails loud
    # (the wrapper does NOT silently start the stack or fall back to
    # a host-installed binary — Gate G028 / NO-DEFAULTS SST).
    #
    # Note: the in-container binary is `smackerel-core` (per Dockerfile
    # ENTRYPOINT). The first `smackerel-core` arg below is the docker
    # compose service name; the second is the binary name. They are
    # identical only because the service and binary share a name.
    # Discovered by DI-060-02 integration test (cli_auth_passthrough_test.go)
    # during the post-certification quick-win sweep.
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    smackerel_compose "$TARGET_ENV" exec smackerel-core smackerel-core auth "$@"
    ;;
  mcp)
    # Spec 109 SCOPE-08 — passthrough wrapper to `smackerel-core mcp ...` inside
    # the running smackerel-core container, copied from the `auth)` case: the
    # operator surface for MCP clients (client register|issue|revoke|list|show|
    # effective, grant add|revoke, source add|remove). Args are forwarded
    # verbatim via "$@" — no flag rewriting. The credential printed by
    # `mcp client issue` goes to stdout exactly once and is never logged.
    # Operator MUST have `./smackerel.sh up` already; if the container is not
    # running, docker compose exec fails loud (the wrapper does NOT silently
    # start the stack or fall back to a host-installed binary — Gate G028 /
    # NO-DEFAULTS SST).
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    smackerel_compose "$TARGET_ENV" exec smackerel-core smackerel-core mcp "$@"
    ;;
  connector)
    # BUG-056-002 Scope B — passthrough wrapper to `smackerel-core connector ...`
    # inside the running smackerel-core container, mirroring the `auth)` case.
    # Args are forwarded verbatim via "$@" — no flag rewriting. Operator MUST
    # have `./smackerel.sh up` already; if the container is not running, docker
    # compose exec fails loud (the wrapper does NOT silently start the stack or
    # fall back to a host-installed binary — Gate G028 / NO-DEFAULTS SST).
    #
    # The in-container binary is `smackerel-core` (per Dockerfile ENTRYPOINT).
    # The first `smackerel-core` arg below is the docker compose service name;
    # the second is the binary name (identical only because the service and
    # binary share a name).
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    smackerel_compose "$TARGET_ENV" exec smackerel-core smackerel-core connector "$@"
    ;;
  assistant)
    # Spec 071 SCOPE-03 — passthrough wrapper to `smackerel-core assistant ...`
    # inside the running smackerel-core container, mirroring the `auth)` and
    # `connector)` cases. Subcommands:
    #   replay-intent <trace_id>  Load one persisted IntentTrace row and run
    #                             it through the dry-run replay comparison.
    # Args are forwarded verbatim via "$@" — no flag rewriting. Operator MUST
    # have `./smackerel.sh up` already; if the container is not running, docker
    # compose exec fails loud (the wrapper does NOT silently start the stack or
    # fall back to a host-installed binary — Gate G028 / NO-DEFAULTS SST).
    #
    # The in-container binary is `smackerel-core` (per Dockerfile ENTRYPOINT).
    # The first `smackerel-core` arg below is the docker compose service name;
    # the second is the binary name (identical only because the service and
    # binary share a name).
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    smackerel_compose "$TARGET_ENV" exec smackerel-core smackerel-core assistant "$@"
    ;;
  backup-restore-test)
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    bash "$SCRIPT_DIR/scripts/commands/restore-test.sh" --env "$TARGET_ENV" "$@"
    ;;
  check)
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    smackerel_compose "$TARGET_ENV" config -q
    # Config drift check — verify generated env files match SST
    if ! git diff --quiet -- config/generated/ 2>/dev/null; then
        echo "ERROR: Config drift detected — generated files differ from SST. Run: ./smackerel.sh config generate"
        exit 1
    fi
    echo "Config is in sync with SST"
    # env_file drift guard — verify core/ml services use env_file, not individual SST vars
    if ! grep -q 'env_file:' docker-compose.yml; then
        echo "ERROR: docker-compose.yml missing env_file: directive — SST vars must flow through config/generated/dev.env"
        exit 1
    fi
    # Build comprehensive SST var list from the generated env file, then check that
    # none appear as individual declarations in the core/ml environment blocks.
    # Only check services that use env_file (core and ml); postgres/nats keep their own blocks.
    # Allowed overrides in core/ml (container-path remaps, not SST-managed):
    ALLOWED_OVERRIDES="^(PORT|BOOKMARKS_IMPORT_DIR|MAPS_IMPORT_DIR|BROWSER_HISTORY_PATH|TWITTER_ARCHIVE_DIR|PROMPT_CONTRACTS_DIR|AGENT_SCENARIO_DIR|LOG_LEVEL)$"
    env_file="$(smackerel_env_file "$TARGET_ENV")"
    # Extract the smackerel-core and smackerel-ml service blocks (indented 4+ spaces under the service)
    core_ml_env="$(awk '
        /^  smackerel-core:|^  smackerel-ml:/ { in_svc=1; next }
        /^  [a-z]/ && in_svc { in_svc=0 }
        in_svc && /^\s+environment:/ { in_env=1; next }
        in_svc && in_env && /^      [A-Z_]+:/ { print; next }
        in_svc && in_env && /^    [a-z]/ { in_env=0 }
    ' docker-compose.yml)"
    drift_violations=""
    while IFS='=' read -r key _; do
        # Skip comments and empty lines
        [[ "$key" =~ ^#.*$ || -z "$key" ]] && continue
        # Skip allowed container-path overrides
        if echo "$key" | grep -qE "$ALLOWED_OVERRIDES"; then
            continue
        fi
        # Check if this SST var appears in core/ml environment blocks
        if echo "$core_ml_env" | grep -qE "^\s+${key}:"; then
            drift_violations="${drift_violations}  - ${key}\n"
        fi
    done < "$env_file"
    if [[ -n "$drift_violations" ]]; then
        echo "ERROR: docker-compose.yml core/ml services contain individual SST-managed env declarations — use env_file: instead"
        printf "Offending vars:\n%b" "$drift_violations"
        exit 1
    fi
    echo "env_file drift guard: OK"
    # Spec 037 Scope 10 — scenario-lint guards every scenario YAML
    # against the load-time rules (BS-009 / BS-010 / BS-011) before any
    # runtime can pick them up.
    run_go_tooling /workspace/scripts/runtime/scenario-lint.sh "config/generated/${TARGET_ENV}.env"
    echo "scenario-lint: OK"
    ;;
  lint)
    run_go_tooling /workspace/scripts/runtime/go-lint.sh
    run_python_tooling /workspace/scripts/runtime/python-lint.sh
    run_python_tooling /workspace/scripts/runtime/web-validate.sh
    ;;
  package)
    SUBCOMMAND="${1:-}"
    case "$SUBCOMMAND" in
      extension)
        bash "$SCRIPT_DIR/scripts/commands/package-extension.sh"
        ;;
      *)
        echo "Unknown package target: $SUBCOMMAND" >&2
        echo "Available: extension" >&2
        exit 1
        ;;
    esac
    ;;
  format)
    if [[ "$FORMAT_CHECK" == true ]]; then
      run_go_tooling /workspace/scripts/runtime/go-format.sh --check
      run_python_tooling /workspace/scripts/runtime/python-format.sh --check
    else
      run_go_tooling /workspace/scripts/runtime/go-format.sh
      run_python_tooling /workspace/scripts/runtime/python-format.sh
    fi
    ;;
  test)
    SUBCOMMAND="${1:-}"
    shift || true
    export COMPOSE_PROGRESS=plain
    case "$SUBCOMMAND" in
      unit)
        # Spec 045 / BUG-045-001 — accept optional --go-run / --verbose
        # so report evidence can capture focused subtest output via the
        # repo-standard CLI (matches `test e2e --go-run` pattern).
        UNIT_GO_RUN_SELECTOR=""
        UNIT_PYTHON_K_SELECTOR=""
        UNIT_VERBOSE=""
        UNIT_LANG_FILTER=""
        while [[ $# -gt 0 ]]; do
          case "$1" in
            --go|--python)
              if [[ -n "$UNIT_LANG_FILTER" ]]; then
                echo "ERROR: only one of --go or --python may be specified" >&2
                exit 1
              fi
              UNIT_LANG_FILTER="$1"
              shift
              ;;
            --go-run)
              if [[ $# -lt 2 ]] || [[ -z "$2" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              UNIT_GO_RUN_SELECTOR="$2"
              shift 2
              ;;
            --go-run=*)
              UNIT_GO_RUN_SELECTOR="${1#*=}"
              if [[ -z "$UNIT_GO_RUN_SELECTOR" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              shift
              ;;
            --python-k)
              if [[ $# -lt 2 ]] || [[ -z "$2" ]]; then
                echo "ERROR: --python-k requires a non-empty pytest expression" >&2
                exit 1
              fi
              UNIT_PYTHON_K_SELECTOR="$2"
              shift 2
              ;;
            --python-k=*)
              UNIT_PYTHON_K_SELECTOR="${1#*=}"
              if [[ -z "$UNIT_PYTHON_K_SELECTOR" ]]; then
                echo "ERROR: --python-k requires a non-empty pytest expression" >&2
                exit 1
              fi
              shift
              ;;
            --verbose|-v)
              UNIT_VERBOSE="--verbose"
              shift
              ;;
            *)
              echo "Unknown test unit option: $1" >&2
              exit 1
              ;;
          esac
        done

        if [[ -n "$UNIT_GO_RUN_SELECTOR" || -n "$UNIT_VERBOSE" ]] && [[ "$UNIT_LANG_FILTER" != "--go" ]]; then
          # --go-run / --verbose are Go-runtime concepts; require --go
          # so the operator's intent is unambiguous and python-unit.sh
          # is never invoked with Go-runtime flags.
          if [[ -z "$UNIT_LANG_FILTER" ]]; then
            echo "ERROR: --go-run / --verbose require --go (Go-runtime focused selection)" >&2
            exit 1
          fi
        fi
        if [[ -n "$UNIT_PYTHON_K_SELECTOR" ]] && [[ "$UNIT_LANG_FILTER" != "--python" ]]; then
          echo "ERROR: --python-k requires --python (Python-runtime focused selection)" >&2
          exit 1
        fi

        unit_go_args=()
        unit_python_args=()
        if [[ -n "$UNIT_VERBOSE" ]]; then
          unit_go_args+=("$UNIT_VERBOSE")
        fi
        if [[ -n "$UNIT_GO_RUN_SELECTOR" ]]; then
          unit_go_args+=(--run "$UNIT_GO_RUN_SELECTOR")
        fi
        if [[ -n "$UNIT_PYTHON_K_SELECTOR" ]]; then
          unit_python_args+=(--k "$UNIT_PYTHON_K_SELECTOR")
        fi

        if [[ "$UNIT_LANG_FILTER" == "--go" ]]; then
          run_go_tooling /workspace/scripts/runtime/go-unit.sh "${unit_go_args[@]}"
        elif [[ "$UNIT_LANG_FILTER" == "--python" ]]; then
          run_python_tooling /workspace/scripts/runtime/python-unit.sh "${unit_python_args[@]}"
        else
          run_go_tooling /workspace/scripts/runtime/go-unit.sh
          run_python_tooling /workspace/scripts/runtime/python-unit.sh
          # Spec 077 SCOPE-1a (TP-077-01-04) — discover and run shell-level
          # CLI unit tests under tests/unit/cli/*.sh. These cover dispatcher
          # routing and other smackerel.sh surface invariants. Scoped to
          # tests/unit/cli/ so it does not change behavior for legacy shell
          # tests living directly under tests/unit/. Skipped when --go/--python
          # language filter is set so single-language runs stay focused.
          # Spec 077 SCOPE-2 extends the discovery to tests/unit/web/ and
          # tests/unit/docs/ so the discovery-convention pin (TP-077-02-01),
          # the doc/CLI parity check (TP-077-02-03), and the no-stub-bodies
          # check (TP-077-03-06) all auto-discover with no further dispatcher
          # edits.
          for shell_unit_dir in \
              "$SCRIPT_DIR/tests/unit/cli" \
              "$SCRIPT_DIR/tests/unit/web" \
              "$SCRIPT_DIR/tests/unit/docs"; do
            if [[ ! -d "$shell_unit_dir" ]]; then
              continue
            fi
            shopt -s nullglob
            shell_unit_tests=("$shell_unit_dir"/*.sh)
            shopt -u nullglob
            if [[ ${#shell_unit_tests[@]} -gt 0 ]]; then
              echo "[test unit] running ${#shell_unit_tests[@]} shell unit test(s) from ${shell_unit_dir#$SCRIPT_DIR/}/"
              for shell_unit_test in "${shell_unit_tests[@]}"; do
                echo "[test unit] -> bash $shell_unit_test"
                bash "$shell_unit_test"
              done
              echo "[test unit] shell unit tests in ${shell_unit_dir#$SCRIPT_DIR/}/ finished OK"
            fi
          done
        fi
        ;;
      integration)
        GO_INTEGRATION_RUN_SELECTOR=""
        while [[ $# -gt 0 ]]; do
          case "$1" in
            --go-run)
              if [[ $# -lt 2 ]] || [[ -z "$2" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              GO_INTEGRATION_RUN_SELECTOR="$2"
              shift 2
              ;;
            --go-run=*)
              GO_INTEGRATION_RUN_SELECTOR="${1#*=}"
              if [[ -z "$GO_INTEGRATION_RUN_SELECTOR" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              shift
              ;;
            *)
              echo "Unknown test integration option: $1" >&2
              exit 1
              ;;
          esac
        done
        go_integration_args=()
        if [[ -n "$GO_INTEGRATION_RUN_SELECTOR" ]]; then
          go_integration_args+=(--run "$GO_INTEGRATION_RUN_SELECTOR")
        fi
        smackerel_acquire_test_suite_lock test "integration"
        require_docker
        smackerel_generate_config test >/dev/null
        env_file="$(smackerel_require_env_file test)"
        smackerel_assert_host_resources test
        pg_host_port="$(smackerel_env_value "$env_file" "POSTGRES_HOST_PORT")"
        nats_host_port="$(smackerel_env_value "$env_file" "NATS_CLIENT_HOST_PORT")"
        pg_container_port="$(smackerel_env_value "$env_file" "POSTGRES_CONTAINER_PORT")"
        nats_container_port="$(smackerel_env_value "$env_file" "NATS_CLIENT_PORT")"
        auth_token="$(smackerel_env_value "$env_file" "SMACKEREL_AUTH_TOKEN")"
        pg_user="$(smackerel_env_value "$env_file" "POSTGRES_USER")"
        pg_pass="$(smackerel_env_value "$env_file" "POSTGRES_PASSWORD")"
        pg_db="$(smackerel_env_value "$env_file" "POSTGRES_DB")"
        ml_sidecar_url="$(smackerel_env_value "$env_file" "ML_SIDECAR_URL")"
        # C2 (BUG-031-008): this runner joins the compose network, so live
        # tests must reach core via the in-network service name, NOT the host
        # port mapping baked into the env-file's CORE_EXTERNAL_URL
        # (127.0.0.1:PORT, unreachable from inside this container). Mirrors the
        # ML_SIDECAR_URL=http://smackerel-ml:PORT in-network pattern.
        core_container_port="$(smackerel_env_value "$env_file" "CORE_CONTAINER_PORT")"
        agent_scenario_dir="$(smackerel_env_value "$env_file" "AGENT_SCENARIO_DIR")"
        # The Go test runner sets CWD per-package, so a repo-relative scenario
        # dir (`config/prompt_contracts`) won't resolve from the test package
        # working directory. Anchor to /workspace inside the test container.
        if [[ -n "$agent_scenario_dir" && "$agent_scenario_dir" != /* ]]; then
          agent_scenario_dir="/workspace/${agent_scenario_dir}"
        fi
        agent_routing_fallback_scenario_id="$(smackerel_env_value "$env_file" "AGENT_ROUTING_FALLBACK_SCENARIO_ID")"
        compose_network="$(smackerel_compose_project test)_default"

        # Spec 037 Scope 10 — orchestrator owns the test-stack
        # lifecycle so the Go integration runner sees a live stack.
        # KEEP_STACK_UP=1 is explicit because the trap below owns final
        # teardown regardless of test outcome.
        integration_cleanup() {
          local cleanup_status=0

          echo "Running project-scoped integration test stack teardown (exit cleanup, timeout 180s)..."  # portable-ok: word "timeout" in a log message, not the timeout(1) command
          smackerel_run_with_timeout --kill-after=20s 180 "$SCRIPT_DIR/smackerel.sh" --env test down --volumes || cleanup_status=$?
          if [[ "$cleanup_status" -ne 0 ]]; then
            echo "ERROR: integration test stack teardown failed during exit cleanup (exit ${cleanup_status})." >&2
            return "$cleanup_status"
          fi
          return 0
        }
        integration_cleanup_trap() {
          local status=$?
          local cleanup_status=0

          trap - EXIT
          integration_cleanup || cleanup_status=$?
          if [[ "$status" -eq 0 && "$cleanup_status" -ne 0 ]]; then
            exit "$cleanup_status"
          fi
          exit "$status"
        }
        trap integration_cleanup_trap EXIT

        # Run the shell-based health probe (one cold image build, stack start,
        # and health assertions) under the same bounded budget used by other
        # full-stack lanes.
        smackerel_run_with_timeout --kill-after=30s 900 env KEEP_STACK_UP=1 bash "$SCRIPT_DIR/tests/integration/test_runtime_health.sh"

        # Run Go integration tests against the live test stack
        searxng_url=""
        searxng_container_port="$(smackerel_env_value "$env_file" "SEARXNG_CONTAINER_PORT")"
        enable_searxng="$(smackerel_env_value "$env_file" "ENABLE_SEARXNG")"
        if smackerel_is_truthy "$enable_searxng" && [[ -n "$searxng_container_port" ]]; then
          # Spec 064 SCOPE-07 — test stack auto-starts the `searxng`
          # compose profile (environments.test.searxng_enabled=true);
          # inject the in-network URL so TestSearxNGIntegration_Smoke
          # runs against the real container instead of skipping.
          searxng_url="http://searxng:${searxng_container_port}"
        fi
        set +e
        docker run --rm \
          --network "$compose_network" \
          -v "$SCRIPT_DIR:/workspace" \
          -v smackerel-gomod-cache:/go/pkg/mod \
          -v smackerel-gobuild-cache:/root/.cache/go-build \
          -w /workspace \
          --env-file "$env_file" \
          -e "DATABASE_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
          -e "POSTGRES_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
          -e "NATS_URL=nats://${auth_token}@nats:${nats_container_port}" \
          -e "SMACKEREL_AUTH_TOKEN=${auth_token}" \
          -e "OPEN_KNOWLEDGE_SEARXNG_URL=${searxng_url}" \
          -e "ML_SIDECAR_URL=${ml_sidecar_url}" \
          -e "CORE_EXTERNAL_URL=http://smackerel-core:${core_container_port}" \
          -e "AGENT_SCENARIO_DIR=${agent_scenario_dir}" \
          -e "AGENT_ROUTING_FALLBACK_SCENARIO_ID=${agent_routing_fallback_scenario_id}" \
          "$SMACKEREL_GO_TOOLING_IMAGE" bash /workspace/scripts/runtime/go-integration.sh "${go_integration_args[@]}"
        go_integration_status=$?
        set -e
        if [[ "$go_integration_status" -eq 0 ]]; then
          echo "PASS: go-integration"
        else
          echo "FAIL: go-integration (exit=${go_integration_status})"
        fi

        set +e
        docker run --rm \
          --network "$compose_network" \
          -v "$SCRIPT_DIR:/workspace" \
          -v smackerel-pip-cache:/root/.cache/pip \
          -w /workspace \
          --env-file "$env_file" \
          -e "NATS_URL=nats://${auth_token}@nats:${nats_container_port}" \
          -e "SMACKEREL_INTEGRATION_TESTS=1" \
          python:3.12-slim bash /workspace/scripts/runtime/python-integration.sh
        python_integration_status=$?
        set -e
        if [[ "$python_integration_status" -eq 0 ]]; then
          echo "PASS: python-integration"
        else
          echo "FAIL: python-integration (exit=${python_integration_status})"
        fi

        if [[ "$go_integration_status" -ne 0 ]]; then
          exit "$go_integration_status"
        fi
        exit "$python_integration_status"
        ;;
      integration-light)
        # OPS-005 F-RUNBOOK — stores-only ("light") integration lane. Brings up
        # ONLY postgres + nats (NO core/ml image build, NO ml_sidecar gate) and
        # runs the selected Go integration test in-process against the two
        # durable stores. Gated by the LIGHT preflight floor
        # (PREFLIGHT_MIN_AVAILABLE_*_LIGHT) so it runs on a host too small for
        # the heavy `test integration` lane. Tests that need core/ml MUST use
        # `test integration`.
        GO_INTEGRATION_LIGHT_RUN_SELECTOR=""
        while [[ $# -gt 0 ]]; do
          case "$1" in
            --go-run)
              if [[ $# -lt 2 ]] || [[ -z "$2" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              GO_INTEGRATION_LIGHT_RUN_SELECTOR="$2"
              shift 2
              ;;
            --go-run=*)
              GO_INTEGRATION_LIGHT_RUN_SELECTOR="${1#*=}"
              if [[ -z "$GO_INTEGRATION_LIGHT_RUN_SELECTOR" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              shift
              ;;
            *)
              echo "Unknown test integration-light option: $1" >&2
              exit 1
              ;;
          esac
        done
        go_integration_light_args=()
        if [[ -n "$GO_INTEGRATION_LIGHT_RUN_SELECTOR" ]]; then
          go_integration_light_args+=(--run "$GO_INTEGRATION_LIGHT_RUN_SELECTOR")
        fi
        smackerel_acquire_test_suite_lock test "integration-light"
        require_docker
        smackerel_generate_config test >/dev/null
        env_file="$(smackerel_require_env_file test)"
        # LIGHT preflight FIRST — if the host is short on RAM/disk this REFUSES
        # cleanly (prints current-vs-required + remediation) and NO stack is
        # started. A clean refusal here is the lane gating correctly, NOT a
        # failure.
        smackerel_assert_host_resources_profile test light
        pg_container_port="$(smackerel_env_value "$env_file" "POSTGRES_CONTAINER_PORT")"
        nats_container_port="$(smackerel_env_value "$env_file" "NATS_CLIENT_PORT")"
        auth_token="$(smackerel_env_value "$env_file" "SMACKEREL_AUTH_TOKEN")"
        pg_user="$(smackerel_env_value "$env_file" "POSTGRES_USER")"
        pg_pass="$(smackerel_env_value "$env_file" "POSTGRES_PASSWORD")"
        pg_db="$(smackerel_env_value "$env_file" "POSTGRES_DB")"
        compose_network="$(smackerel_compose_project test)_default"
        # AGENT_SCENARIO_DIR is NOT a live-service URL (unlike the core/ml/searxng
        # URLs blanked in the go-test container below) — it is a repo-resident
        # config directory (config/prompt_contracts) mounted read-through at
        # /workspace, so the stores-only lane CAN supply it. Resolve the
        # repo-relative value to an absolute /workspace path EXACTLY as the heavy
        # `integration` lane does (the Go runner sets CWD per-package, so a
        # relative scenario dir does not resolve from a test package's working
        # directory). This lets the config-only
        # TestOpenKnowledgeRouting_ScenarioHealthProbe RUN and PASS here, while
        # TestOpenKnowledgeRouting_FallbackToOpenKnowledge still SKIPS on the
        # blanked ML_SIDECAR_URL (it needs the live embedder) and RUNS in the
        # heavy lane. Without this the container inherits the RELATIVE
        # AGENT_SCENARIO_DIR from --env-file and both tests hard-fail on an
        # unreachable path (`stat .../tests/integration/agent/config/prompt_contracts:
        # no such file or directory`) instead of skipping/running honestly.
        agent_scenario_dir="$(smackerel_env_value "$env_file" "AGENT_SCENARIO_DIR")"
        if [[ -n "$agent_scenario_dir" && "$agent_scenario_dir" != /* ]]; then
          agent_scenario_dir="/workspace/${agent_scenario_dir}"
        fi

        # Orchestrator owns the stores-only stack lifecycle so the Go runner
        # sees a live pg+nats stack. KEEP_STACK_UP=1 is explicit because the
        # trap below owns final teardown regardless of test outcome (defense in
        # depth with the trap inside test_runtime_health_light.sh).
        integration_light_cleanup() {
          local cleanup_status=0

          echo "Running project-scoped integration-light stack teardown (exit cleanup, timeout 120s)..."  # portable-ok: word "timeout" in a log message, not the timeout(1) command
          smackerel_run_with_timeout --kill-after=20s 120 "$SCRIPT_DIR/smackerel.sh" --env test down --volumes || cleanup_status=$?
          if [[ "$cleanup_status" -ne 0 ]]; then
            echo "ERROR: integration-light stack teardown failed during exit cleanup (exit ${cleanup_status})." >&2
            return "$cleanup_status"
          fi
          return 0
        }
        integration_light_cleanup_trap() {
          local status=$?
          local cleanup_status=0

          trap - EXIT
          integration_light_cleanup || cleanup_status=$?
          if [[ "$status" -eq 0 && "$cleanup_status" -ne 0 ]]; then
            exit "$cleanup_status"
          fi
          exit "$status"
        }
        trap integration_light_cleanup_trap EXIT

        # Bring up ONLY postgres + nats + health-gate on the two stores.
        smackerel_run_with_timeout --kill-after=30s 240 env KEEP_STACK_UP=1 bash "$SCRIPT_DIR/tests/integration/test_runtime_health_light.sh"

        # Apply the DB schema BEFORE the Go tests run. The stores-only lane
        # starts NO core, and it is cmd/core that runs the schema migrations at
        # startup in the heavy lane — so without this step the ephemeral test
        # postgres has an empty schema and every schema-dependent integration
        # test (e.g. TestMigrations_AllTablesExist, and the store CRUD tests)
        # fails. cmd/dbmigrate is the production migration entry point — the
        # SAME idempotent internal/db.Migrate runner cmd/core invokes at startup
        # (spec 047 R12) — so the light lane asserts against the REAL migrated
        # schema, not a hand-built one, keeping the lane meaningful. It reads
        # only DATABASE_URL and is idempotent (re-running is a no-op guarded by
        # schema_migrations), so this is harmless if ever run twice.
        echo "Applying DB migrations to the stores-only test postgres (cmd/dbmigrate)..."
        set +e
        docker run --rm \
          --network "$compose_network" \
          -v "$SCRIPT_DIR:/workspace" \
          -v smackerel-gomod-cache:/go/pkg/mod \
          -v smackerel-gobuild-cache:/root/.cache/go-build \
          -w /workspace \
          --env-file "$env_file" \
          -e "DATABASE_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
          "$SMACKEREL_GO_TOOLING_IMAGE" go run ./cmd/dbmigrate
        integration_light_migrate_status=$?
        set -e
        if [[ "$integration_light_migrate_status" -ne 0 ]]; then
          echo "FAIL: integration-light db migration (cmd/dbmigrate exit=${integration_light_migrate_status})" >&2
          exit "$integration_light_migrate_status"
        fi
        echo "PASS: integration-light db migration (schema applied via cmd/dbmigrate)"

        # Run the selected Go integration test against the live pg+nats stack.
        # Stores-only env subset: the heavy lane injects core/ml/searxng service
        # URLs; a stores-only test reaches only the two stores plus repo-resident
        # config. The generated test.env (passed via --env-file for the DB/NATS
        # config) ALSO carries live-service URLs that point at containers the
        # stores-only lane does NOT start: the core/ml/searxng service URLs
        # (CORE_API_URL, CORE_EXTERNAL_URL, ML_SIDECAR_URL,
        # OPEN_KNOWLEDGE_SEARXNG_URL) AND the spec-061 stub-providers geocoder
        # (ASSISTANT_SKILLS_WEATHER_GEOCODE_URL=http://stub-providers:8080/...).
        # NONE of those services run in this lane, so blank them out: the
        # live-stack integration tests gate on those URLs being SET (== "the
        # full stack is up") and skip HONESTLY when they are empty. Without this,
        # every core/ml/searxng test would hard-fail dialing an unreachable
        # smackerel-core / sidecar, and the OpenMeteo location-normalize test
        # (TestLocationNormalizeIntegration_OpenMeteoCanonicalLocations) would
        # hard-fail on the unreachable stub-providers geocoder (status "failed")
        # instead of skipping -- the heavy lane keeps the stub-providers geocoder
        # up, so that test skips-on-stub (Reykjavik) there. This realizes the
        # stores-only wiring the "stores-only env subset" note always intended.
        set +e
        docker run --rm \
          --network "$compose_network" \
          -v "$SCRIPT_DIR:/workspace" \
          -v smackerel-gomod-cache:/go/pkg/mod \
          -v smackerel-gobuild-cache:/root/.cache/go-build \
          -w /workspace \
          --env-file "$env_file" \
          -e "DATABASE_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
          -e "POSTGRES_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
          -e "NATS_URL=nats://${auth_token}@nats:${nats_container_port}" \
          -e "SMACKEREL_AUTH_TOKEN=${auth_token}" \
          -e "CORE_API_URL=" \
          -e "CORE_EXTERNAL_URL=" \
          -e "ML_SIDECAR_URL=" \
          -e "OPEN_KNOWLEDGE_SEARXNG_URL=" \
          -e "ASSISTANT_SKILLS_WEATHER_GEOCODE_URL=" \
          -e "AGENT_SCENARIO_DIR=${agent_scenario_dir}" \
          "$SMACKEREL_GO_TOOLING_IMAGE" bash /workspace/scripts/runtime/go-integration.sh "${go_integration_light_args[@]}"
        go_integration_light_status=$?
        set -e
        if [[ "$go_integration_light_status" -eq 0 ]]; then
          echo "PASS: go-integration-light"
        else
          echo "FAIL: go-integration-light (exit=${go_integration_light_status})"
        fi
        exit "$go_integration_light_status"
        ;;
      e2e)
        GO_E2E_RUN_SELECTOR=""
        GO_E2E_PACKAGE_SELECTOR=""
        SHELL_E2E_RUN_TARGET=""
        while [[ $# -gt 0 ]]; do
          case "$1" in
            --go-package)
              if [[ $# -lt 2 || -z "$2" ]]; then
                echo "ERROR: --go-package requires a non-empty package name" >&2
                exit 1
              fi
              if [[ "$2" != "assistant" ]]; then
                echo "ERROR: unsupported --go-package value: $2 (allowed: assistant)" >&2
                exit 1
              fi
              GO_E2E_PACKAGE_SELECTOR="$2"
              shift 2
              ;;
            --go-package=*)
              GO_E2E_PACKAGE_SELECTOR="${1#*=}"
              if [[ "$GO_E2E_PACKAGE_SELECTOR" != "assistant" ]]; then
                echo "ERROR: unsupported --go-package value: ${GO_E2E_PACKAGE_SELECTOR:-<empty>} (allowed: assistant)" >&2
                exit 1
              fi
              shift
              ;;
            --go-run)
              if [[ $# -lt 2 ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              if [[ -z "$2" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              GO_E2E_RUN_SELECTOR="$2"
              shift 2
              ;;
            --go-run=*)
              GO_E2E_RUN_SELECTOR="${1#*=}"
              if [[ -z "$GO_E2E_RUN_SELECTOR" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              shift
              ;;
            --shell-run)
              if [[ $# -lt 2 ]]; then
                echo "ERROR: --shell-run requires a non-empty shell test path" >&2
                exit 1
              fi
              if [[ -z "$2" ]]; then
                echo "ERROR: --shell-run requires a non-empty shell test path" >&2
                exit 1
              fi
              SHELL_E2E_RUN_TARGET="$2"
              shift 2
              ;;
            --shell-run=*)
              SHELL_E2E_RUN_TARGET="${1#*=}"
              if [[ -z "$SHELL_E2E_RUN_TARGET" ]]; then
                echo "ERROR: --shell-run requires a non-empty shell test path" >&2
                exit 1
              fi
              shift
              ;;
            *)
              echo "Unknown test e2e option: $1" >&2
              usage
              exit 1
              ;;
          esac
        done

        if [[ -n "$SHELL_E2E_RUN_TARGET" && ( -n "$GO_E2E_RUN_SELECTOR" || -n "$GO_E2E_PACKAGE_SELECTOR" ) ]]; then
          echo "ERROR: --shell-run cannot be combined with --go-run or --go-package" >&2
          exit 1
        fi

        smackerel_acquire_e2e_suite_lock test

        # Spec 099 — resource pre-flight BEFORE the e2e suite brings up the
        # disposable test stack (the shell-lifecycle block boots it at the first
        # `--env test up`). Generate config first so the thresholds exist.
        smackerel_generate_config test >/dev/null
        smackerel_assert_host_resources test

        e2e_child_pid=""
        e2e_child_pgid=""
        e2e_child_run_id=""
        e2e_cleanup_ran=0
        # Docker network removal can legitimately run past 60s on busy hosts;
        # keep the wrapper bounded while allowing slow successful teardown.
        E2E_STACK_DOWN_TIMEOUT_S=180
        E2E_STACK_DOWN_SLOW_WARN_S=60
        # Lifecycle scripts each boot (and, per the freshness convention at
        # smackerel.sh:638, BUILD) their own full stack, and they run while the
        # rest of the e2e lane loads the same host. Measured 2026-08-13:
        # test_persistence.sh completes in 3m40s standalone but exceeded the
        # previous 600s budget under lane contention — a ~3x slowdown against
        # only ~2.7x headroom, so the budget was reporting resource starvation
        # as a test failure.
        #
        # This bound exists to catch a HANG, not to enforce a performance SLA.
        # 1800s keeps a hang detectable (~8x the standalone baseline) while
        # tolerating the contention the lane's own design creates.
        E2E_LIFECYCLE_SHELL_TIMEOUT_S=1800
        E2E_SHARED_SHELL_TIMEOUT_S=300
        E2E_CHILD_RUN_LABEL="com.smackerel.e2e-child-run-id"

        e2e_process_group_has_members() {
          local process_group_id="$1"
          local group_members

          group_members="$(ps -o pid= -g "$process_group_id" 2>/dev/null || true)"
          [[ -n "${group_members//[[:space:]]/}" ]]
        }

        e2e_wait_child() {
          local child_pid="$1"
          local child_state=""
          local status=0

          while true; do
            child_state="$(ps -p "$child_pid" -o stat= 2>/dev/null || true)"
            if [[ -z "$child_state" || "$child_state" == Z* ]]; then
              wait "$child_pid"
              status=$?
              return "$status"
            fi
            sleep 0.2
          done
        }

        e2e_terminate_child_process_group() {
          local process_group_id="$1"
          local child_pid="${2:-}"
          local attempt

          if [[ -n "$process_group_id" ]] && e2e_process_group_has_members "$process_group_id"; then
            kill -TERM "-$process_group_id" 2>/dev/null || true
            for attempt in {1..20}; do
              if ! e2e_process_group_has_members "$process_group_id"; then
                return 0
              fi
              sleep 0.1
            done
            kill -KILL "-$process_group_id" 2>/dev/null || true
            return 0
          fi

          if [[ -n "$child_pid" ]] && kill -0 "$child_pid" 2>/dev/null; then
            kill -TERM "$child_pid" 2>/dev/null || true
            for attempt in {1..20}; do
              if ! kill -0 "$child_pid" 2>/dev/null; then
                return 0
              fi
              sleep 0.1
            done
            kill -KILL "$child_pid" 2>/dev/null || true
          fi
        }

        e2e_descendant_pids() {
          # Portable transitive descendant closure of a root PID, computed from a
          # single `ps` snapshot. `ps -Ao pid=,ppid=` is accepted by both GNU
          # coreutils and BSD/macOS `ps`, so this walk needs neither `/proc` nor
          # any GNU-only flag. Emits each descendant PID once, one per line.
          local root="$1"
          if [[ -z "$root" ]]; then
            return 0
          fi

          local snapshot_pid snapshot_ppid
          local -A parent_of=()
          local -a all_pids=()
          while read -r snapshot_pid snapshot_ppid; do
            if [[ -z "$snapshot_pid" || -z "$snapshot_ppid" ]]; then
              continue
            fi
            parent_of["$snapshot_pid"]="$snapshot_ppid"
            all_pids+=("$snapshot_pid")
          done < <(ps -Ao pid=,ppid= 2>/dev/null || true)

          local candidate cursor next guard
          for candidate in "${all_pids[@]}"; do
            cursor="$candidate"
            guard=0
            while [[ "$guard" -lt 100000 ]]; do
              next="${parent_of[$cursor]:-}"
              if [[ -z "$next" ]]; then
                break
              fi
              if [[ "$next" == "$root" ]]; then
                printf '%s\n' "$candidate"
                break
              fi
              if [[ "$next" == "0" || "$next" == "1" ]]; then
                break
              fi
              cursor="$next"
              guard=$((guard + 1))
            done
          done
        }

        e2e_child_marker_pids() {
          # Discover the live descendants of the current E2E child so a stubborn
          # grandchild -- one that ignores TERM and/or reparents to PID 1 once its
          # parent dies -- can still be terminated. Two complementary, portable
          # signals are unioned:
          #
          #   (1) The descendant closure of the tracked child PID, sourced from
          #       `ps`. This is the ONLY signal available on macOS, where `/proc`
          #       does not exist and a process environment is not readable via
          #       `ps` (SIP-restricted). It MUST be evaluated while the process
          #       tree is still intact -- before the tracked child is torn down --
          #       which is why e2e_stop_child now reaps first.
          #   (2) On Linux, the run-id carried in each process ENVIRONMENT via
          #       `/proc/<pid>/environ`. This preserves the original, proven,
          #       reparent-tolerant Linux match unchanged; it is skipped where
          #       `/proc` is absent so it never runs (and never no-ops the reaper)
          #       on macOS.
          local run_id="$1"
          local self_pid="$$"
          local current_pid="$BASHPID"
          local -A discovered=()
          local descendant process_dir process_id process_env emit_pid

          if [[ -n "${e2e_child_pid:-}" ]] && kill -0 "$e2e_child_pid" 2>/dev/null; then
            while read -r descendant; do
              if [[ -z "$descendant" || "$descendant" == "$self_pid" || "$descendant" == "$current_pid" ]]; then
                continue
              fi
              discovered["$descendant"]=1
            done < <(e2e_descendant_pids "$e2e_child_pid")
          fi

          if [[ -n "$run_id" && -d /proc ]]; then
            for process_dir in /proc/[0-9]*; do
              process_id="${process_dir##*/}"
              if [[ "$process_id" == "$self_pid" || "$process_id" == "$current_pid" ]]; then
                continue
              fi
              process_env="$({ tr '\0' '\n' <"$process_dir/environ"; } 2>/dev/null || true)"
              if [[ "$process_env" == *"SMACKEREL_E2E_CHILD_RUN_ID=$run_id"* ]]; then
                discovered["$process_id"]=1
              fi
            done
          fi

          for emit_pid in "${!discovered[@]}"; do
            printf '%s\n' "$emit_pid"
          done
        }

        e2e_terminate_marked_children() {
          local run_id="$1"
          local -A tracked=()
          local -a batch=()
          local attempt scan_pid check_pid any_alive _marker_pid

          batch=()
          while IFS= read -r _marker_pid; do
            batch+=("$_marker_pid")
          done < <(e2e_child_marker_pids "$run_id")
          for scan_pid in "${batch[@]}"; do
            if [[ -n "$scan_pid" ]]; then
              tracked["$scan_pid"]=1
            fi
          done
          if [[ ${#tracked[@]} -eq 0 ]]; then
            return 0
          fi

          # Escalate TERM -> (grace) -> KILL. The tracked set ACCUMULATES across
          # rescans and is killed by stable PID: a grandchild reparented to PID 1
          # mid-escalation keeps its PID, so it is still killed even after it drops
          # out of the (now-shrunken) descendant closure. On Linux each rescan also
          # re-matches via `/proc`, so any late-appearing run-id process is covered.
          kill -TERM "${!tracked[@]}" 2>/dev/null || true
          for ((attempt = 0; attempt < 20; attempt++)); do
            batch=()
            while IFS= read -r _marker_pid; do
              batch+=("$_marker_pid")
            done < <(e2e_child_marker_pids "$run_id")
            for scan_pid in "${batch[@]}"; do
              if [[ -n "$scan_pid" ]]; then
                tracked["$scan_pid"]=1
              fi
            done
            any_alive=0
            for check_pid in "${!tracked[@]}"; do
              if kill -0 "$check_pid" 2>/dev/null; then
                any_alive=1
                break
              fi
            done
            if [[ "$any_alive" -eq 0 ]]; then
              return 0
            fi
            sleep 0.1
          done

          kill -KILL "${!tracked[@]}" 2>/dev/null || true
        }

        e2e_docker_child_ids() {
          local run_id="$1"

          if [[ -z "$run_id" ]]; then
            return 0
          fi
          docker ps -aq --filter "label=${E2E_CHILD_RUN_LABEL}=${run_id}"
        }

        e2e_terminate_docker_children() {
          local run_id="$1"
          local -a container_ids=()
          local container_id

          while IFS= read -r container_id; do
            if [[ -n "$container_id" ]]; then
              container_ids+=("$container_id")
            fi
          done < <(e2e_docker_child_ids "$run_id")
          if [[ ${#container_ids[@]} -eq 0 ]]; then
            return 0
          fi

          echo "Stopping ${#container_ids[@]} Dockerized E2E child container(s) for run ${run_id}..."
          if ! "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=5s 30 \
            docker rm --force "${container_ids[@]}" >/dev/null; then
            echo "ERROR: failed to remove Dockerized E2E child containers for run ${run_id}" >&2
            return 1
          fi
          if [[ -n "$(e2e_docker_child_ids "$run_id")" ]]; then
            echo "ERROR: Dockerized E2E child containers remain for run ${run_id}" >&2
            return 1
          fi
        }

        e2e_stop_child() {
          local child_pid="${e2e_child_pid:-}"
          local process_group_id="${e2e_child_pgid:-}"
          local run_id="${e2e_child_run_id:-}"
          local cleanup_status=0

          # Docker daemon owns container processes independently of the host
          # docker CLI process tree. Reap exact-run-labeled containers first so
          # they cannot keep executing tests while Compose dependencies are
          # torn down by the parent cleanup trap.
          e2e_terminate_docker_children "$run_id" || cleanup_status=$?
          # Reap leaked descendants FIRST, while the process tree is still intact.
          # e2e_child_marker_pids derives the descendant closure from the live
          # tree; terminating the tracked child/group before reaping would orphan
          # a regrouped grandchild (for example one inside a `gtimeout` process
          # group) and break that closure on platforms without `/proc`.
          e2e_terminate_marked_children "$run_id"
          e2e_terminate_child_process_group "$process_group_id" "$child_pid"
          if [[ -n "$child_pid" ]]; then
            wait "$child_pid" 2>/dev/null || true
          fi
          e2e_child_pid=""
          e2e_child_pgid=""
          e2e_child_run_id=""
          return "$cleanup_status"
        }

        e2e_validate_shell_test_target() {
          local shell_test_target="$1"

          case "$shell_test_target" in
            ""|/*|*..*|*//*)
              echo "ERROR: --shell-run must reference a tests/e2e relative .sh path" >&2
              exit 1
              ;;
          esac
          if [[ "$shell_test_target" != *.sh ]]; then
            echo "ERROR: --shell-run target must be a .sh file" >&2
            exit 1
          fi
          if [[ ! -f "$SCRIPT_DIR/tests/e2e/$shell_test_target" ]]; then
            echo "ERROR: --shell-run target does not exist: tests/e2e/$shell_test_target" >&2
            exit 1
          fi
        }

        e2e_shell_timeout_for() {
          local shell_test_target="$1"

          case "$shell_test_target" in
            test_timeout_process_cleanup.sh|test_compose_start.sh|test_persistence.sh|test_postgres_readiness_gate.sh|test_config_fail.sh|synthesis_restart_durability_e2e_test.sh|synthesis_prior_source_compatibility_e2e_test.sh)
              printf '%s\n' "$E2E_LIFECYCLE_SHELL_TIMEOUT_S"
              ;;
            *)
              printf '%s\n' "$E2E_SHARED_SHELL_TIMEOUT_S"
              ;;
          esac
        }

        e2e_shell_test_manages_stack() {
          local shell_test_target="$1"

          case "$shell_test_target" in
            fixtures/test_timeout_child_fixture.sh|test_timeout_process_cleanup.sh|test_deploy_target_status.sh|test_compose_start.sh|test_persistence.sh|test_postgres_readiness_gate.sh|test_config_fail.sh|synthesis_restart_durability_e2e_test.sh|synthesis_prior_source_compatibility_e2e_test.sh)
              return 0
              ;;
            *)
              return 1
              ;;
          esac
        }

        e2e_print_test_stack_state() {
          local compose_project

          compose_project="$(smackerel_compose_project test)"
          echo "E2E test stack diagnostics for compose project ${compose_project}:" >&2
          docker ps -a --filter "label=com.docker.compose.project=${compose_project}" >&2 || true
          docker network ls --filter "label=com.docker.compose.project=${compose_project}" >&2 || true
          docker volume ls --filter "label=com.docker.compose.project=${compose_project}" >&2 || true
        }

        e2e_cleanup() {
          local cleanup_status=0
          local child_cleanup_status=0

          if [[ "${e2e_cleanup_ran:-0}" == "1" ]]; then
            return 0
          fi
          e2e_cleanup_ran=1
          e2e_stop_child || child_cleanup_status=$?
          e2e_down_test_stack "exit cleanup" || cleanup_status=$?
          if [[ "$child_cleanup_status" -ne 0 ]]; then
            return "$child_cleanup_status"
          fi
          return "$cleanup_status"
        }

        e2e_cleanup_trap() {
          local status=$?
          local cleanup_status=0

          trap - EXIT INT TERM HUP
          e2e_cleanup || cleanup_status=$?
          if [[ "$status" -eq 0 && "$cleanup_status" -ne 0 ]]; then
            exit "$cleanup_status"
          fi
          exit "$status"
        }

        e2e_signal_trap() {
          local exit_status="$1"

          trap - EXIT INT TERM HUP
          e2e_cleanup || true
          exit "$exit_status"
        }

        trap e2e_cleanup_trap EXIT
        trap 'e2e_signal_trap 130' INT
        trap 'e2e_signal_trap 143' TERM
        trap 'e2e_signal_trap 129' HUP

        e2e_run_child() {
          local -a child_command=("$@")

          e2e_child_run_id="smackerel-e2e-child-$$-$BASHPID-$(date +%s)-$RANDOM"
          if [[ "${child_command[0]:-}" == "docker" && "${child_command[1]:-}" == "run" ]]; then
            child_command=(
              docker run
              --label "${E2E_CHILD_RUN_LABEL}=${e2e_child_run_id}"
              "${child_command[@]:2}"
            )
          fi
          if command -v setsid >/dev/null 2>&1; then
            setsid --wait env SMACKEREL_E2E_CHILD_RUN_ID="$e2e_child_run_id" "${child_command[@]}" &
            e2e_child_pgid="$!"
          else
            env SMACKEREL_E2E_CHILD_RUN_ID="$e2e_child_run_id" "${child_command[@]}" &
            e2e_child_pgid=""
          fi
          e2e_child_pid=$!
          set +e
          e2e_wait_child "$e2e_child_pid"
          local status=$?
          if [[ "$status" -ne 0 ]]; then
            e2e_terminate_child_process_group "$e2e_child_pgid" "$e2e_child_pid"
          fi
          e2e_terminate_marked_children "$e2e_child_run_id"
          e2e_child_pid=""
          e2e_child_pgid=""
          e2e_child_run_id=""
          return "$status"
        }

        e2e_down_test_stack() {
          local phase="$1"
          local started_at finished_at duration status

          started_at="$(date +%s)"
          echo "Running project-scoped test stack teardown (${phase}, timeout ${E2E_STACK_DOWN_TIMEOUT_S}s)..."  # portable-ok: word "timeout" in a log message, not the timeout(1) command
          set +e
          e2e_run_child "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=30s "$E2E_STACK_DOWN_TIMEOUT_S" "$SCRIPT_DIR/smackerel.sh" --env test down --volumes
          status=$?
          set -e
          finished_at="$(date +%s)"
          duration=$((finished_at - started_at))

          if [[ "$status" -eq 0 ]]; then
            if (( duration > E2E_STACK_DOWN_SLOW_WARN_S )); then
              echo "Test stack teardown completed in ${duration}s; slow but within the ${E2E_STACK_DOWN_TIMEOUT_S}s budget."
            fi
            return 0
          fi

          echo "ERROR: project-scoped test stack teardown failed during ${phase} after ${duration}s (exit ${status}, timeout ${E2E_STACK_DOWN_TIMEOUT_S}s)." >&2  # portable-ok: word "timeout" in a log message, not the timeout(1) command
          e2e_print_test_stack_state
          return "$status"
        }

        e2e_shell_results=()
        e2e_shell_failures=0
        e2e_shell_skips=0
        e2e_required_shell_skips=0
        e2e_overall_status=0

        # A fixture can prove a behaviour, disprove it, or not run. Exit 77 is
        # this repository's shell convention for the third outcome; see
        # tests/e2e/assistant_regression/lib/regression_helpers.sh.
        E2E_SHELL_SKIP_EXIT_CODE=77

        # Shell E2E scripts whose skip must keep the lane non-green.
        # Requiredness is declared here by the runner, in the same explicit
        # named-array idiom the lane already uses for its script lists, so a
        # fixture cannot downgrade itself out of the required set by editing
        # its own body. This list mirrors REQUIRED_TESTS in
        # tests/e2e/run_all.sh so both classifiers agree on one rule.
        e2e_required_shell_tests=(
          test_timeout_process_cleanup.sh
          test_deploy_target_status.sh
          test_compose_start.sh
          test_persistence.sh
          test_postgres_readiness_gate.sh
          test_config_fail.sh
          test_capture_pipeline.sh
          test_voice_pipeline.sh
          test_llm_failure_e2e.sh
          test_capture_api.sh
          test_capture_errors.sh
          test_voice_capture_api.sh
          test_knowledge_graph.sh
          test_graph_entities.sh
          test_search.sh
          test_search_filters.sh
          test_search_empty.sh
          test_telegram.sh
          test_telegram_auth.sh
          test_telegram_voice.sh
          test_telegram_format.sh
          test_digest.sh
          test_digest_quiet.sh
          test_digest_telegram.sh
          synthesis_scheduler_cadence_e2e_test.sh
          synthesis_state_matrix_e2e_test.sh
          synthesis_restart_durability_e2e_test.sh
          synthesis_prior_source_compatibility_e2e_test.sh
          test_web_ui.sh
          test_web_detail.sh
          test_web_settings.sh
          test_connector_framework.sh
          test_imap_sync.sh
          test_caldav_sync.sh
          test_youtube_sync.sh
          test_bookmark_import.sh
          test_topic_lifecycle.sh
          test_settings_connectors.sh
          test_maps_import.sh
          test_browser_sync.sh
        )

        e2e_shell_test_is_required() {
          local candidate="$1"
          local required

          for required in "${e2e_required_shell_tests[@]}"; do
            [[ "$candidate" == "$required" ]] && return 0
          done
          return 1
        }

        e2e_record_shell_result() {
          local test_name="$1"
          local status="$2"

          if [[ "$status" -eq 0 ]]; then
            e2e_shell_results+=("PASS: ${test_name}")
            return 0
          fi

          if [[ "$status" -eq "$E2E_SHELL_SKIP_EXIT_CODE" ]]; then
            e2e_shell_skips=$((e2e_shell_skips + 1))
            # The fixture's own SKIP_REASON line is in the streamed output just
            # above this block; it is deliberately not lifted into the results
            # line. Capturing it here would mean running e2e_run_child through
            # tee, and that subshell discards the child pid the interrupt path
            # needs -- trading a real cleanup guarantee for a cosmetic one.
            # run_all.sh runs fixtures as plain processes with no such state to
            # lose, so it does attach the reason.
            if e2e_shell_test_is_required "$test_name"; then
              e2e_shell_results+=("SKIP: ${test_name} [required]")
              e2e_required_shell_skips=$((e2e_required_shell_skips + 1))
              # A required skip keeps the lane non-green because the behaviour
              # is unproven, but the raw child status is never propagated: the
              # lane must not exit 77 and claim a skip code as its own.
              if [[ "$e2e_overall_status" -eq 0 ]]; then
                e2e_overall_status=1
              fi
            else
              e2e_shell_results+=("SKIP: ${test_name}")
            fi
            return 0
          fi

          e2e_shell_results+=("FAIL: ${test_name} (exit=${status})")
          e2e_shell_failures=$((e2e_shell_failures + 1))
          if [[ "$e2e_overall_status" -eq 0 ]]; then
            e2e_overall_status="$status"
          fi
        }

        e2e_run_shell_test() {
          local test_name="$1"
          local status
          shift

          set +e
          # Deliberately NOT a pipeline, and not a subshell of any kind.
          # e2e_run_child records the child's pid, pgid and run id in shell
          # variables that the interrupt path reads to terminate the child and
          # its process group. A pipeline runs the function in a subshell, so
          # those assignments are discarded and the parent is left holding
          # nothing to kill. That is a silent failure: classification still
          # looks correct while cleanup has been disarmed.
          # Guarded by tests/e2e/test_timeout_process_cleanup.sh (BUG-031-004).
          e2e_run_child "$@"
          status=$?
          set -e
          e2e_record_shell_result "$test_name" "$status"
          return 0
        }

        e2e_print_shell_summary() {
          local total passed result

          total=${#e2e_shell_results[@]}
          if [[ "$total" -eq 0 ]]; then
            return 0
          fi

          passed=$((total - e2e_shell_failures - e2e_shell_skips))
          echo ""
          echo "========================================="
          echo "  Shell E2E Test Results"
          echo "========================================="
          for result in "${e2e_shell_results[@]}"; do
            echo "  $result"
          done
          echo ""
          echo "  Total:  $total"
          echo "  Passed: $passed"
          echo "  Failed: $e2e_shell_failures"
          echo "  Skipped: $e2e_shell_skips"
          if [[ "$e2e_required_shell_skips" -gt 0 ]]; then
            echo "  Required skips: $e2e_required_shell_skips (behaviour declared required is unproven)"
          fi
          echo "========================================="
          echo ""
        }

        if [[ -n "$SHELL_E2E_RUN_TARGET" ]]; then
          shell_e2e_timeout_s="$(e2e_shell_timeout_for "$SHELL_E2E_RUN_TARGET")"
          e2e_validate_shell_test_target "$SHELL_E2E_RUN_TARGET"
          echo "Running targeted shell E2E: $SHELL_E2E_RUN_TARGET"
          if e2e_shell_test_manages_stack "$SHELL_E2E_RUN_TARGET"; then
            e2e_run_shell_test "$SHELL_E2E_RUN_TARGET" "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=15s "$shell_e2e_timeout_s" bash "$SCRIPT_DIR/tests/e2e/$SHELL_E2E_RUN_TARGET"
          else
            e2e_down_test_stack "before targeted shared-stack shell E2E"
            set +e
            e2e_run_child "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=30s 360 "$SCRIPT_DIR/smackerel.sh" --env test up
            targeted_stack_status=$?
            set -e
            if [[ "$targeted_stack_status" -ne 0 ]]; then
              e2e_record_shell_result "targeted-stack-start" "$targeted_stack_status"
            else
              e2e_run_shell_test "$SHELL_E2E_RUN_TARGET" "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=15s "$shell_e2e_timeout_s" env E2E_STACK_MANAGED=1 bash "$SCRIPT_DIR/tests/e2e/$SHELL_E2E_RUN_TARGET"
            fi
          fi
          e2e_print_shell_summary
          if [[ "$e2e_overall_status" -ne 0 ]]; then
            exit "$e2e_overall_status"
          fi
          exit 0
        fi

        if [[ -z "$GO_E2E_RUN_SELECTOR" && -z "$GO_E2E_PACKAGE_SELECTOR" ]]; then
          # Lifecycle E2E scripts intentionally own their own stack boot,
          # restart, and teardown semantics.
          e2e_lifecycle_scripts=(
            test_timeout_process_cleanup.sh
            test_deploy_target_status.sh
            test_compose_start.sh
            test_persistence.sh
            test_postgres_readiness_gate.sh
            test_config_fail.sh
            synthesis_restart_durability_e2e_test.sh
            synthesis_prior_source_compatibility_e2e_test.sh
          )
          for e2e_script in "${e2e_lifecycle_scripts[@]}"; do
            echo "Running isolated lifecycle shell E2E: $e2e_script"
            e2e_run_shell_test "$e2e_script" "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=15s "$E2E_LIFECYCLE_SHELL_TIMEOUT_S" bash "$SCRIPT_DIR/tests/e2e/$e2e_script"
          done

          # Shared shell E2E scripts use one parent-owned disposable test
          # stack. Individual scripts run with E2E_STACK_MANAGED=1 so they
          # cannot boot, tear down, or leak fixed host-port listeners.
          e2e_shared_scripts=(
            # Scope 02: Processing pipeline
            test_capture_pipeline.sh
            test_voice_pipeline.sh
            test_llm_failure_e2e.sh
            # Scope 03: Active capture API
            test_capture_api.sh
            test_capture_errors.sh
            test_voice_capture_api.sh
            # Scope 04: Knowledge graph
            test_knowledge_graph.sh
            test_graph_entities.sh
            # Scope 05: Semantic search
            test_search.sh
            test_search_filters.sh
            test_search_empty.sh
            # Scope 06: Telegram bot
            test_telegram.sh
            test_telegram_auth.sh
            test_telegram_voice.sh
            test_telegram_format.sh
            # Scope 07: Daily digest
            test_digest.sh
            test_digest_quiet.sh
            test_digest_telegram.sh
            synthesis_scheduler_cadence_e2e_test.sh
            synthesis_state_matrix_e2e_test.sh
            # Scope 08: Web UI
            test_web_ui.sh
            test_web_detail.sh
            test_web_settings.sh
            # Phase 2: Passive Ingestion (connectors + topics + settings)
            test_connector_framework.sh
            test_imap_sync.sh
            test_caldav_sync.sh
            test_youtube_sync.sh
            test_bookmark_import.sh
            test_topic_lifecycle.sh
            test_settings_connectors.sh
            # Phase 4: Expansion (maps + browser history)
            test_maps_import.sh
            test_browser_sync.sh
          )

          echo "Booting shared shell E2E test stack for ${#e2e_shared_scripts[@]} scripts..."
          e2e_down_test_stack "before shared shell E2E block"
          set +e
          e2e_run_child "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=30s 360 "$SCRIPT_DIR/smackerel.sh" --env test up
          e2e_shared_stack_status=$?
          set -e

          if [[ "$e2e_shared_stack_status" -ne 0 ]]; then
            e2e_record_shell_result "shared-stack-start" "$e2e_shared_stack_status"
          else
            for e2e_script in "${e2e_shared_scripts[@]}"; do
              echo "Running shared-stack shell E2E: $e2e_script"
              e2e_run_shell_test "$e2e_script" "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=15s "$E2E_SHARED_SHELL_TIMEOUT_S" env E2E_STACK_MANAGED=1 bash "$SCRIPT_DIR/tests/e2e/$e2e_script"
            done
          fi

          echo "Tearing down shared shell E2E test stack..."
          e2e_shared_teardown_status=0
          e2e_down_test_stack "after shared shell E2E block" || e2e_shared_teardown_status=$?
          if [[ "$e2e_shared_teardown_status" -ne 0 ]]; then
            e2e_record_shell_result "shared-stack-teardown" "$e2e_shared_teardown_status"
          fi

          e2e_print_shell_summary
        fi
        # Go-based E2E tests (domain extraction, knowledge, capture-process-search)
        smackerel_generate_config test >/dev/null
        env_file="$(smackerel_require_env_file test)"
        core_host_port="$(smackerel_env_value "$env_file" "CORE_HOST_PORT")"
        pg_host_port="$(smackerel_env_value "$env_file" "POSTGRES_HOST_PORT")"
        nats_host_port="$(smackerel_env_value "$env_file" "NATS_CLIENT_HOST_PORT")"
        core_container_port="$(smackerel_env_value "$env_file" "CORE_CONTAINER_PORT")"
        pg_container_port="$(smackerel_env_value "$env_file" "POSTGRES_CONTAINER_PORT")"
        nats_container_port="$(smackerel_env_value "$env_file" "NATS_CLIENT_PORT")"
        auth_token="$(smackerel_env_value "$env_file" "SMACKEREL_AUTH_TOKEN")"
        pg_user="$(smackerel_env_value "$env_file" "POSTGRES_USER")"
        pg_pass="$(smackerel_env_value "$env_file" "POSTGRES_PASSWORD")"
        pg_db="$(smackerel_env_value "$env_file" "POSTGRES_DB")"
        qf_decisions_base_url="$(smackerel_env_value "$env_file" "QF_DECISIONS_BASE_URL")"
        compose_network="$(smackerel_compose_project test)_default"
        go_e2e_args=()
        if [[ -n "$GO_E2E_PACKAGE_SELECTOR" ]]; then
          go_e2e_args+=(--package "$GO_E2E_PACKAGE_SELECTOR")
        fi
        if [[ -n "$GO_E2E_RUN_SELECTOR" ]]; then
          go_e2e_args+=(--run "$GO_E2E_RUN_SELECTOR")
        fi

        # Bring up a fresh stack for the Go E2E block; the e2e trap owns
        # final teardown regardless of Go test outcome.
        set +e
        e2e_run_child "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=30s 300 env KEEP_STACK_UP=1 bash "$SCRIPT_DIR/tests/integration/test_runtime_health.sh"
        e2e_go_stack_status=$?
        set -e
        if [[ "$e2e_go_stack_status" -ne 0 ]]; then
          echo "FAIL: go-e2e-stack-start (exit=${e2e_go_stack_status})"
          if [[ "$e2e_overall_status" -eq 0 ]]; then
            e2e_overall_status="$e2e_go_stack_status"
          fi
        else
          set +e
          e2e_run_child docker run --rm \
            --network "$compose_network" \
            --network-alias qf-e2e-runner \
            -v "$SCRIPT_DIR:/workspace" \
            -v smackerel-gomod-cache:/go/pkg/mod \
            -v smackerel-gobuild-cache:/root/.cache/go-build \
            -w /workspace \
            --env-file "$env_file" \
            -e "CORE_EXTERNAL_URL=http://smackerel-core:${core_container_port}" \
            -e "DATABASE_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
            -e "POSTGRES_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
            -e "NATS_URL=nats://${auth_token}@nats:${nats_container_port}" \
            -e "SMACKEREL_AUTH_TOKEN=${auth_token}" \
            -e "QF_DECISIONS_BASE_URL=${qf_decisions_base_url}" \
            -e "SMACKEREL_TEST_ENV_FILE=/workspace/${env_file#$SCRIPT_DIR/}" \
            "$SMACKEREL_GO_TOOLING_IMAGE" bash /workspace/scripts/runtime/go-e2e.sh "${go_e2e_args[@]}"
          e2e_go_status=$?
          set -e
          if [[ "$e2e_go_status" -eq 0 ]]; then
            echo "PASS: go-e2e"
          else
            echo "FAIL: go-e2e (exit=${e2e_go_status})"
            if [[ "$e2e_overall_status" -eq 0 ]]; then
              e2e_overall_status="$e2e_go_status"
            fi
          fi
        fi

        # Spec 043 Scope 3 - Ollama happy-path agent E2E (opt-in via SMACKEREL_TEST_OLLAMA=1).
        # Requires the live Ollama profile (auto-started in test env per
        # config/smackerel.yaml::environments.test.ollama_enabled=true) plus a
        # ~397MB cold-pull of OLLAMA_TEST_MODEL. Skipped by default to keep the
        # baseline e2e lane fast; opt-in unlocks tests/e2e/agent/happy_path_test.go.
        if [[ "${SMACKEREL_TEST_OLLAMA:-}" == "1" || "${SMACKEREL_TEST_OLLAMA:-}" == "true" ]]; then
          echo "SMACKEREL_TEST_OLLAMA=1 - running Ollama happy-path agent E2E (build tag e2e_ollama)"

          ollama_test_model="$(smackerel_env_value "$env_file" "OLLAMA_TEST_MODEL")"
          ollama_pull_timeout="$(smackerel_env_value "$env_file" "OLLAMA_TEST_PULL_TIMEOUT_SECONDS")"
          ollama_test_request_temperature="$(smackerel_env_value "$env_file" "OLLAMA_TEST_REQUEST_TEMPERATURE")"
          ollama_test_request_top_p="$(smackerel_env_value "$env_file" "OLLAMA_TEST_REQUEST_TOP_P")"
          ollama_test_request_top_k="$(smackerel_env_value "$env_file" "OLLAMA_TEST_REQUEST_TOP_K")"
          ollama_test_request_seed="$(smackerel_env_value "$env_file" "OLLAMA_TEST_REQUEST_SEED")"
          ollama_test_request_num_predict="$(smackerel_env_value "$env_file" "OLLAMA_TEST_REQUEST_NUM_PREDICT")"
          ollama_host_port="$(smackerel_env_value "$env_file" "OLLAMA_HOST_PORT")"
          ollama_container_port="$(smackerel_env_value "$env_file" "OLLAMA_CONTAINER_PORT")"
          # F-001/F-005 (BUG-003): host-side pull script runs OUTSIDE the
          # compose network and MUST reach Ollama via the published host
          # port; the in-network test container MUST reach Ollama via the
          # compose service DNS name + container port. One variable for both
          # surfaces silently broke whichever surface wasn't loopback.
          ollama_host_url="http://127.0.0.1:${ollama_host_port}"
          ollama_network_url="http://ollama:${ollama_container_port}"

          set +e
          e2e_run_child env \
            OLLAMA_URL="$ollama_host_url" \
            OLLAMA_TEST_MODEL="$ollama_test_model" \
            OLLAMA_TEST_PULL_TIMEOUT_SECONDS="$ollama_pull_timeout" \
            bash "$SCRIPT_DIR/scripts/commands/ollama-test-pull.sh"
          e2e_ollama_pull_status=$?
          set -e

          if [[ "$e2e_ollama_pull_status" -ne 0 ]]; then
            echo "FAIL: ollama-test-pull (exit=${e2e_ollama_pull_status})"
            if [[ "$e2e_overall_status" -eq 0 ]]; then
              e2e_overall_status="$e2e_ollama_pull_status"
            fi
          else
            echo "PASS: ollama-test-pull"

            set +e
            e2e_run_child docker run --rm \
              --network "$compose_network" \
              -v "$SCRIPT_DIR:/workspace" \
              -v smackerel-gomod-cache:/go/pkg/mod \
              -v smackerel-gobuild-cache:/root/.cache/go-build \
              -w /workspace \
              -e "CORE_EXTERNAL_URL=http://smackerel-core:${core_container_port}" \
              -e "CORE_URL=http://smackerel-core:${core_container_port}" \
              -e "DATABASE_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
              -e "POSTGRES_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
              -e "NATS_URL=nats://${auth_token}@nats:${nats_container_port}" \
              -e "SMACKEREL_AUTH_TOKEN=${auth_token}" \
              -e "OLLAMA_URL=$ollama_network_url" \
              -e "OLLAMA_TEST_MODEL=$ollama_test_model" \
              -e "OLLAMA_TEST_PULL_TIMEOUT_SECONDS=$ollama_pull_timeout" \
              -e "OLLAMA_TEST_REQUEST_TEMPERATURE=$ollama_test_request_temperature" \
              -e "OLLAMA_TEST_REQUEST_TOP_P=$ollama_test_request_top_p" \
              -e "OLLAMA_TEST_REQUEST_TOP_K=$ollama_test_request_top_k" \
              -e "OLLAMA_TEST_REQUEST_SEED=$ollama_test_request_seed" \
              -e "OLLAMA_TEST_REQUEST_NUM_PREDICT=$ollama_test_request_num_predict" \
              "$SMACKEREL_GO_TOOLING_IMAGE" \
              go test -tags e2e_ollama -v -count=1 -timeout 600s ./tests/e2e/agent/...
            e2e_ollama_status=$?
            set -e

            if [[ "$e2e_ollama_status" -eq 0 ]]; then
              echo "PASS: go-e2e-ollama"
            else
              echo "FAIL: go-e2e-ollama (exit=${e2e_ollama_status})"
              if [[ "$e2e_overall_status" -eq 0 ]]; then
                e2e_overall_status="$e2e_ollama_status"
              fi
            fi
          fi
        else
          echo "Skipping Ollama agent E2E (set SMACKEREL_TEST_OLLAMA=1 to enable tests/e2e/agent/happy_path_test.go)"
        fi

        # BUG-080-001 SCOPE-01 — graph-DISABLED e2e phase.
        #
        # WHY A SEPARATE PHASE. The graph public API's activation enabler is the
        # cursor HMAC secret (internal/api/graphapi/activation.go: a secret that
        # is SET-but-EMPTY resolves ActivationDisabled -> typed 503
        # capability_disabled). The shared SST test env always emits a NON-EMPTY
        # KNOWLEDGE_GRAPH_API_CURSOR_SECRET, so the ENABLED stack above can never
        # exercise the fail-soft DISABLED path over real HTTP. That left two
        # SCOPE-01 rows without live-container proof:
        #
        #   T080-01-DISABLED     TestE2E_GraphActivation_DisabledServesTyped503AndKeepsServing
        #   T080-02-ADVERSARIAL  TestE2E_GraphActivation_DisabledAdversarialRedGreen
        #
        # (The third SCOPE-01 e2e row, T080-07-SECURITY, needs the ENABLED core
        # and already runs in the go-e2e block above.)
        #
        # WHY SEQUENTIAL, NOT A SECOND CONCURRENT CORE. Same E2E suite lock, one
        # locked run — but the disabled core is booted SERIALLY onto a FRESH
        # project-scoped ephemeral stack instead of alongside the enabled one.
        # The pipeline subscribers in cmd/core/services.go subscribe WITHOUT
        # queue groups, so two concurrent cores sharing one NATS/Postgres would
        # double-consume and pollute the shared e2e state (G115). Serial keeps
        # exactly one core live at any moment, needs no new host port and no new
        # SST key, and keeps teardown symmetric with the existing project-scoped
        # `down --volumes --remove-orphans` path.
        #
        # WHY LAST. This phase recycles the test stack, so it runs AFTER every
        # other block that expects the enabled stack to still be up (including
        # the opt-in Ollama block above).
        e2e_graph_disabled_override="$SCRIPT_DIR/docker-compose.graph-disabled.override.yml"
        # Fixed selector: only these two tests belong to this phase. Go's -run
        # takes an unanchored regex, so this prefix matches both.
        e2e_graph_disabled_run_selector="TestE2E_GraphActivation_Disabled"

        e2e_graph_disabled_phase_applies() {
          # The assistant package selector targets ./tests/e2e/assistant, a
          # different package entirely.
          if [[ -n "$GO_E2E_PACKAGE_SELECTOR" ]]; then
            return 1
          fi
          # Full lane always proves the disabled contract.
          if [[ -z "$GO_E2E_RUN_SELECTOR" ]]; then
            return 0
          fi
          # Targeted lane: only pay for the extra stack cycle when the caller's
          # selector can actually reach the graph-activation tests.
          [[ "$GO_E2E_RUN_SELECTOR" == *Graph* ]]
        }

        if e2e_graph_disabled_phase_applies; then
          echo ""
          echo "Running graph-DISABLED e2e phase (BUG-080-001 SCOPE-01: T080-01-DISABLED + T080-02-ADVERSARIAL)..."
          e2e_graph_disabled_status=0

          # Recycle the enabled stack first — base compose only; the overlay is
          # not exported yet.
          e2e_down_test_stack "before graph-disabled e2e phase" || e2e_graph_disabled_status=$?

          if [[ "$e2e_graph_disabled_status" -eq 0 ]]; then
            # Exported so BOTH the `up` below and the matching `down` after the
            # phase layer the same overlay
            # (scripts/lib/runtime.sh::smackerel_compose). e2e_run_child
            # propagates the parent environment to the child.
            export SMACKEREL_COMPOSE_OVERRIDE_FILE="$e2e_graph_disabled_override"
            set +e
            e2e_run_child "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=30s 600 "$SCRIPT_DIR/smackerel.sh" --env test up
            e2e_graph_disabled_status=$?
            set -e
            if [[ "$e2e_graph_disabled_status" -ne 0 ]]; then
              echo "ERROR: graph-disabled test stack failed to start (exit ${e2e_graph_disabled_status})" >&2
            fi
          fi

          if [[ "$e2e_graph_disabled_status" -eq 0 ]]; then
            set +e
            e2e_run_child docker run --rm \
              --network "$compose_network" \
              -v "$SCRIPT_DIR:/workspace" \
              -v smackerel-gomod-cache:/go/pkg/mod \
              -v smackerel-gobuild-cache:/root/.cache/go-build \
              -w /workspace \
              --env-file "$env_file" \
              -e "CORE_EXTERNAL_URL=http://smackerel-core:${core_container_port}" \
              -e "DATABASE_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
              -e "POSTGRES_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
              -e "NATS_URL=nats://${auth_token}@nats:${nats_container_port}" \
              -e "SMACKEREL_AUTH_TOKEN=${auth_token}" \
              -e "QF_DECISIONS_BASE_URL=${qf_decisions_base_url}" \
              -e "SMACKEREL_TEST_ENV_FILE=/workspace/${env_file#$SCRIPT_DIR/}" \
              -e "SMACKEREL_E2E_GRAPH_DISABLED_URL=http://smackerel-core:${core_container_port}" \
              "$SMACKEREL_GO_TOOLING_IMAGE" bash /workspace/scripts/runtime/go-e2e.sh --run "$e2e_graph_disabled_run_selector"
            e2e_graph_disabled_status=$?
            set -e
          fi

          # Symmetric teardown: the overlay is still exported here, so `down`
          # resolves the same compose file set that `up` did.
          e2e_graph_disabled_teardown_status=0
          e2e_down_test_stack "after graph-disabled e2e phase" || e2e_graph_disabled_teardown_status=$?
          unset SMACKEREL_COMPOSE_OVERRIDE_FILE
          if [[ "$e2e_graph_disabled_status" -eq 0 && "$e2e_graph_disabled_teardown_status" -ne 0 ]]; then
            e2e_graph_disabled_status="$e2e_graph_disabled_teardown_status"
          fi

          if [[ "$e2e_graph_disabled_status" -eq 0 ]]; then
            echo "PASS: go-e2e-graph-disabled"
          else
            echo "FAIL: go-e2e-graph-disabled (exit=${e2e_graph_disabled_status})"
            if [[ "$e2e_overall_status" -eq 0 ]]; then
              e2e_overall_status="$e2e_graph_disabled_status"
            fi
          fi
        fi

        # --- Spec 108 SCOPE-03 — corpus-grant ENFORCE e2e phase -------------
        #
        # The stage is resolved once at process start and is deliberately not
        # hot-reloadable, and the shared test env ships
        # SMACKEREL_AUTH_CORPUS_GRANT_ENFORCEMENT=false (R-108-FL3 keeps the
        # flag default-OFF so the OBSERVE window can run). So the default lane
        # can only boot an OBSERVE core, where the gate never denies, and the
        # ENFORCE denial rows have no live-container proof. This phase boots a
        # fresh stack with the one-key overlay to supply it.
        e2e_corpus_enforce_override="$SCRIPT_DIR/docker-compose.corpus-enforce.override.yml"
        e2e_corpus_enforce_run_selector="TestE2E_Spec108_CorpusEnforce"

        e2e_corpus_enforce_phase_applies() {
          if [[ -n "$GO_E2E_PACKAGE_SELECTOR" ]]; then
            return 1
          fi
          if [[ -z "$GO_E2E_RUN_SELECTOR" ]]; then
            return 0
          fi
          [[ "$GO_E2E_RUN_SELECTOR" == *CorpusEnforce* ]]
        }

        if e2e_corpus_enforce_phase_applies; then
          echo ""
          echo "Running corpus-grant ENFORCE e2e phase (spec 108 SCOPE-03: TP-03-06, TP-03-07, TP-03-10)..."
          e2e_corpus_enforce_status=0

          # A PER-USER PRINCIPAL MUST EXIST OR THIS PHASE PROVES NOTHING.
          #
          # config/smackerel.yaml auth.signing ships an EMPTY keypair and
          # documents the effect: "Empty in dev/test (falls back to shared-token
          # mode)". The shared token is the one principal RequireScope BYPASSES,
          # so on the standard stack the corpus gate cannot refuse anybody and
          # "granted vs ungranted" collapses into two identical bypasses.
          #
          # Generate a fresh, RUN-SCOPED keypair for this disposable stack only.
          # Nothing is committed and the ratified dev/test shared-token posture
          # is untouched — the key lives for the lifetime of this phase.
          e2e_corpus_enforce_keygen="$(e2e_run_child docker run --rm \
            -v "$SCRIPT_DIR:/workspace" \
            -v smackerel-gomod-cache:/go/pkg/mod \
            -v smackerel-gobuild-cache:/root/.cache/go-build \
            -w /workspace \
            "$SMACKEREL_GO_TOOLING_IMAGE" go run ./cmd/core auth keygen)" || e2e_corpus_enforce_status=$?

          if [[ "$e2e_corpus_enforce_status" -eq 0 ]]; then
            SMACKEREL_ENFORCE_SIGNING_PRIVATE_KEY="$(printf '%s\n' "$e2e_corpus_enforce_keygen" | sed -n 's/^active_private_key: "\(.*\)"$/\1/p')"
            SMACKEREL_ENFORCE_SIGNING_KEY_ID="$(printf '%s\n' "$e2e_corpus_enforce_keygen" | sed -n 's/^active_key_id: *"\([^"]*\)".*$/\1/p')"
            # A SECOND, independent key: internal/auth/startup.go requires the
            # at-rest hashing key to differ from the signing key, and
            # internal/auth/issue.go:234 refuses to persist a token without it.
            SMACKEREL_ENFORCE_AT_REST_KEY="$(printf '%s\n' "$e2e_corpus_enforce_keygen" | sed -n 's/^active_public_key: *"\([^"]*\)".*$/\1/p')"
            # Fail loudly rather than exporting an empty value: an empty key
            # boots a core that cannot verify per-user tokens, which is
            # indistinguishable from a working denial and would make the whole
            # phase a false positive.
            if [[ -z "$SMACKEREL_ENFORCE_SIGNING_PRIVATE_KEY" || -z "$SMACKEREL_ENFORCE_SIGNING_KEY_ID" || -z "$SMACKEREL_ENFORCE_AT_REST_KEY" ]]; then
              echo "ERROR: could not parse a signing keypair out of 'auth keygen' (private set=$([[ -n "$SMACKEREL_ENFORCE_SIGNING_PRIVATE_KEY" ]] && echo yes || echo no), key id set=$([[ -n "$SMACKEREL_ENFORCE_SIGNING_KEY_ID" ]] && echo yes || echo no), at-rest set=$([[ -n "$SMACKEREL_ENFORCE_AT_REST_KEY" ]] && echo yes || echo no)); refusing to boot a core that cannot verify per-user tokens" >&2
              e2e_corpus_enforce_status=1
            elif [[ "$SMACKEREL_ENFORCE_AT_REST_KEY" == "$SMACKEREL_ENFORCE_SIGNING_PRIVATE_KEY" ]]; then
              echo "ERROR: at-rest hashing key equals the signing key; internal/auth/startup.go refuses this and the core would not boot" >&2
              e2e_corpus_enforce_status=1
            else
              export SMACKEREL_ENFORCE_SIGNING_PRIVATE_KEY SMACKEREL_ENFORCE_SIGNING_KEY_ID SMACKEREL_ENFORCE_AT_REST_KEY
            fi
          fi

          if [[ "$e2e_corpus_enforce_status" -eq 0 ]]; then
            e2e_down_test_stack "before corpus-enforce e2e phase" || e2e_corpus_enforce_status=$?
          fi

          if [[ "$e2e_corpus_enforce_status" -eq 0 ]]; then
            export SMACKEREL_COMPOSE_OVERRIDE_FILE="$e2e_corpus_enforce_override"
            set +e
            e2e_run_child "$SCRIPT_DIR/scripts/lib/run-with-timeout.sh" --kill-after=30s 600 "$SCRIPT_DIR/smackerel.sh" --env test up
            e2e_corpus_enforce_status=$?
            set -e
            if [[ "$e2e_corpus_enforce_status" -ne 0 ]]; then
              echo "ERROR: corpus-enforce test stack failed to start (exit ${e2e_corpus_enforce_status})" >&2
            fi
          fi

          if [[ "$e2e_corpus_enforce_status" -eq 0 ]]; then
            # Issue the two principals through the REAL operator path
            # (`smackerel auth enroll`), not a test-only backdoor. The core
            # verifies a bearer against a PERSISTED token row, so a locally
            # minted token is rejected as "invalid token" no matter how it is
            # signed — enrolment is what makes a per-user principal exist.
            #
            # Scope surfaces come from the closed allowlist in
            # internal/auth/scopes.go. `knowledge-graph:read` is the ungranted
            # principal's grant: a REAL grant that is simply not corpus, so a
            # refusal is attributable to the missing corpus grant rather than to
            # holding no grants at all.
            e2e_corpus_enforce_core_container="$(docker compose -p "$(smackerel_compose_project test)" ps -q smackerel-core 2>/dev/null | tail -n 1)"
            if [[ -z "$e2e_corpus_enforce_core_container" ]]; then
              echo "ERROR: could not resolve the smackerel-core container for corpus-enforce enrolment" >&2
              e2e_corpus_enforce_status=1
            else
              e2e_corpus_enforce_granted_token="$(docker exec "$e2e_corpus_enforce_core_container" /usr/local/bin/smackerel-core auth enroll --scope corpus:read spec108-enforce-granted 2>/dev/null | sed -n 's/^  \([A-Za-z0-9._-]\{20,\}\)$/\1/p' | tail -n 1)"
              e2e_corpus_enforce_ungranted_token="$(docker exec "$e2e_corpus_enforce_core_container" /usr/local/bin/smackerel-core auth enroll --scope knowledge-graph:read spec108-enforce-ungranted 2>/dev/null | sed -n 's/^  \([A-Za-z0-9._-]\{20,\}\)$/\1/p' | tail -n 1)"
              if [[ -z "$e2e_corpus_enforce_granted_token" || -z "$e2e_corpus_enforce_ungranted_token" ]]; then
                echo "ERROR: corpus-enforce enrolment produced no wire token (granted set=$([[ -n "$e2e_corpus_enforce_granted_token" ]] && echo yes || echo no), ungranted set=$([[ -n "$e2e_corpus_enforce_ungranted_token" ]] && echo yes || echo no)); without both principals the denial contract cannot be exercised" >&2
                e2e_corpus_enforce_status=1
              fi
            fi
          fi

          if [[ "$e2e_corpus_enforce_status" -eq 0 ]]; then
            set +e
            e2e_run_child docker run --rm \
              --network "$compose_network" \
              -v "$SCRIPT_DIR:/workspace" \
              -v smackerel-gomod-cache:/go/pkg/mod \
              -v smackerel-gobuild-cache:/root/.cache/go-build \
              -w /workspace \
              --env-file "$env_file" \
              -e "CORE_EXTERNAL_URL=http://smackerel-core:${core_container_port}" \
              -e "DATABASE_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
              -e "POSTGRES_URL=postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable" \
              -e "NATS_URL=nats://${auth_token}@nats:${nats_container_port}" \
              -e "SMACKEREL_AUTH_TOKEN=${auth_token}" \
              -e "QF_DECISIONS_BASE_URL=${qf_decisions_base_url}" \
              -e "SMACKEREL_TEST_ENV_FILE=/workspace/${env_file#$SCRIPT_DIR/}" \
              -e "SMACKEREL_E2E_CORPUS_ENFORCE=1" \
              -e "SMACKEREL_E2E_CORPUS_GRANTED_TOKEN=${e2e_corpus_enforce_granted_token}" \
              -e "SMACKEREL_E2E_CORPUS_UNGRANTED_TOKEN=${e2e_corpus_enforce_ungranted_token}" \
              "$SMACKEREL_GO_TOOLING_IMAGE" bash /workspace/scripts/runtime/go-e2e.sh --run "$e2e_corpus_enforce_run_selector"
            e2e_corpus_enforce_status=$?
            set -e
          fi

          e2e_corpus_enforce_teardown_status=0
          e2e_down_test_stack "after corpus-enforce e2e phase" || e2e_corpus_enforce_teardown_status=$?
          unset SMACKEREL_COMPOSE_OVERRIDE_FILE
          # The run-scoped keypair dies with the phase — it must not leak into a
          # later phase, where a stray signing key would silently change the auth
          # posture of a stack that is supposed to be in shared-token mode.
          unset SMACKEREL_ENFORCE_SIGNING_PRIVATE_KEY SMACKEREL_ENFORCE_SIGNING_KEY_ID SMACKEREL_ENFORCE_AT_REST_KEY
          unset e2e_corpus_enforce_granted_token e2e_corpus_enforce_ungranted_token
          if [[ "$e2e_corpus_enforce_status" -eq 0 && "$e2e_corpus_enforce_teardown_status" -ne 0 ]]; then
            e2e_corpus_enforce_status="$e2e_corpus_enforce_teardown_status"
          fi

          if [[ "$e2e_corpus_enforce_status" -eq 0 ]]; then
            echo "PASS: go-e2e-corpus-enforce"
          else
            echo "FAIL: go-e2e-corpus-enforce (exit=${e2e_corpus_enforce_status})"
            if [[ "$e2e_overall_status" -eq 0 ]]; then
              e2e_overall_status="$e2e_corpus_enforce_status"
            fi
          fi
        fi

        if [[ "$e2e_overall_status" -ne 0 ]]; then
          exit "$e2e_overall_status"
        fi
        ;;
      stress)
        STRESS_GO_RUN_SELECTOR=""
        while [[ $# -gt 0 ]]; do
          case "$1" in
            --go-run)
              if [[ $# -lt 2 || -z "${2:-}" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              STRESS_GO_RUN_SELECTOR="$2"
              shift 2
              ;;
            --go-run=*)
              STRESS_GO_RUN_SELECTOR="${1#*=}"
              if [[ -z "$STRESS_GO_RUN_SELECTOR" ]]; then
                echo "ERROR: --go-run requires a non-empty regex" >&2
                exit 1
              fi
              shift
              ;;
            *)
              echo "Unknown test stress option: $1" >&2
              usage
              exit 1
              ;;
          esac
        done

        require_docker
        smackerel_acquire_test_suite_lock test "stress"
        smackerel_generate_config test >/dev/null
        env_file="$(smackerel_require_env_file test)"
        smackerel_assert_host_resources test

        core_external_url="$(smackerel_require_env_value "$env_file" CORE_EXTERNAL_URL)"
        core_container_port="$(smackerel_require_env_value "$env_file" CORE_CONTAINER_PORT)"
        auth_token="$(smackerel_require_env_value "$env_file" SMACKEREL_AUTH_TOKEN)"
        pg_host_port="$(smackerel_require_env_value "$env_file" POSTGRES_HOST_PORT)"
        nats_host_port="$(smackerel_require_env_value "$env_file" NATS_CLIENT_HOST_PORT)"
        pg_container_port="$(smackerel_require_env_value "$env_file" POSTGRES_CONTAINER_PORT)"
        nats_container_port="$(smackerel_require_env_value "$env_file" NATS_CLIENT_PORT)"
        pg_user="$(smackerel_require_env_value "$env_file" POSTGRES_USER)"
        pg_pass="$(smackerel_require_env_value "$env_file" POSTGRES_PASSWORD)"
        pg_db="$(smackerel_require_env_value "$env_file" POSTGRES_DB)"
        go_stress_args=()
        if [[ -n "$STRESS_GO_RUN_SELECTOR" ]]; then
          go_stress_args+=(--run "$STRESS_GO_RUN_SELECTOR")
        fi
        database_url="postgres://${pg_user}:${pg_pass}@postgres:${pg_container_port}/${pg_db}?sslmode=disable"
        nats_url="nats://${auth_token}@nats:${nats_container_port}"
        go_stress_core_url="http://smackerel-core:${core_container_port}"
        compose_network="$(smackerel_compose_project test)_default"

        stress_down_test_stack() {
          local phase="$1"

          echo "Running project-scoped stress test stack teardown (${phase}, timeout 180s)..."  # portable-ok: word "timeout" in a log message, not the timeout(1) command
          smackerel_run_with_timeout --kill-after=30s 180 "$SCRIPT_DIR/smackerel.sh" --env test down --volumes
        }
        stress_cleanup_trap() {
          local status=$?
          local cleanup_status=0

          trap - EXIT
          stress_down_test_stack "exit cleanup" || cleanup_status=$?
          if [[ "$status" -eq 0 && "$cleanup_status" -ne 0 ]]; then
            exit "$cleanup_status"
          fi
          exit "$status"
        }
        trap stress_cleanup_trap EXIT

        stress_down_test_stack "pre-clean"
        # `--env test up` now build-freshes the disposable stack via
        # smackerel_run_up (repo-wide freshness convention), so this wrapper must
        # cover a COLD multi-stage smackerel-core build + start, not just start.
        # Widened 360 -> 900 to match the go-stress step bound and absorb a cold
        # build under concurrent host load; a warm build is a fast cache hit.
        smackerel_run_with_timeout 900 "$SCRIPT_DIR/smackerel.sh" --env test up
        smackerel_run_with_timeout 300 env STACK_MANAGED=1 bash "$SCRIPT_DIR/tests/stress/test_health_stress.sh"
        smackerel_run_with_timeout 600 env STACK_MANAGED=1 bash "$SCRIPT_DIR/tests/stress/test_search_stress.sh"
        smackerel_run_with_timeout 900 docker run --rm \
          --network "$compose_network" \
          -v "$SCRIPT_DIR:/workspace" \
          -v smackerel-gomod-cache:/go/pkg/mod \
          -v smackerel-gobuild-cache:/root/.cache/go-build \
          -w /workspace \
          --env-file "$env_file" \
          -e "CORE_EXTERNAL_URL=${go_stress_core_url}" \
          -e "SMACKEREL_AUTH_TOKEN=${auth_token}" \
          -e "DATABASE_URL=${database_url}" \
          -e "NATS_URL=${nats_url}" \
          -e "SMACKEREL_ML_READINESS_TIMEOUT_OVERRIDE=2s" \
          "$SMACKEREL_GO_TOOLING_IMAGE" bash /workspace/scripts/runtime/go-stress.sh "${go_stress_args[@]}"
        ;;
      e2e-ui)
        # Spec 077 SCOPE-1a — dispatch the PWA browser end-to-end UI lane.
        # This scope ships only the dispatcher entry + lane wrapper skeleton;
        # the Node tooling (Playwright runner) lands in SCOPE-1b and the
        # proof-of-life spec + live-stack isolation proof land in SCOPE-1c.
        # Until SCOPE-1b lands, the wrapper fails loud with a clear
        # "runner not yet wired" message (no silent success, no hidden default).
        if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
          cat <<'E2EUI_HELP'
Usage: ./smackerel.sh test e2e-ui [--print-compose-project]

Run the PWA browser end-to-end UI test harness (Playwright) against the
disposable test stack whose Compose project name is `smackerel-test-e2e-ui`.

Spec 077 SCOPE-1a ships the dispatcher + lane wrapper skeleton only; the
Node tooling runner is added by SCOPE-1b and proof-of-life specs by SCOPE-1c.
Invoking this subcommand before SCOPE-1b lands intentionally fails loud.

Options:
  --print-compose-project   Print the dedicated Compose project name and exit 0.
  --help, -h                Show this help and exit 0.
E2EUI_HELP
          exit 0
        fi
        # Spec 099 + spec 100 F-100-OPT-02/03 — resource pre-flight before the
        # Playwright UI lane. The e2e-ui lane runs the NO-ML disposable stack
        # (F-100-OPT-03 profile-gates the 2 GB ml sidecar OFF; the ollama
        # service is already the F-100-OPT-01 nginx-stub), so it gates on the
        # LOWER `ui` profile floor (PREFLIGHT_MIN_AVAILABLE_*_UI, ~2500 MB)
        # instead of the 6000 MB heavy floor — the browser UI journeys never
        # run embedding/inference (core falls back to text mode). Skip for the
        # read-only --print-compose-project informational flag.
        if [[ "${1:-}" != "--print-compose-project" ]]; then
          smackerel_generate_config test >/dev/null
          smackerel_assert_host_resources_profile test ui
        fi
        exec bash "$SCRIPT_DIR/scripts/runtime/web-e2e-ui.sh" "$@"
        ;;
      e2e-ext)
        # Spec 058 BUG-058-002 (BLOCKER-1 / BLOCKER-4) — dispatch the MV3 Chrome
        # extension bridge end-to-end harness. Self-contained: each test runs an
        # in-process recording HTTP server and loads the real built extension
        # into real headless Chromium, so this lane needs no live stack and no
        # Compose project (unlike the spec-077 e2e-ui PWA lane above).
        exec bash "$SCRIPT_DIR/scripts/runtime/extension-e2e.sh" "$@"
        ;;
      extension-supplychain)
        # Spec 058 Scope 4 — LOCAL cosign sign + verify-blob proof for the
        # chrome-bridge sideload zip (sha256 binding + offline ephemeral-key
        # sign/verify + adversarial tamper detection). Self-contained and
        # OFFLINE (no public-Rekor upload). The keyless-OIDC identity binding
        # against a real Rekor entry remains a CI-only concern.
        exec bash "$SCRIPT_DIR/scripts/runtime/extension-verify-blob.sh" "$@"
        ;;
      pre-push)
        # macOS/WSL portability guard (bubbles-cross-platform-shell): the host-run
        # operator surface (smackerel.sh + scripts/**/*.sh) MUST stay GNU/BSD-portable
        # so every command runs identically on Linux/WSL and macOS. Pure bash/awk/
        # grep/find -- no Docker, so it is a fast pre-push static gate. Fail-closed
        # with NO bypass flag; a genuinely intentional raw usage is annotated inline
        # with a portable-ok pragma, never skipped. The git pre-push hook is
        # byte-locked by the knb spec-019 canonical template, so the guard anchors
        # here (mirrors guesthost.sh test pre-push).
        echo "Running macOS/WSL portability guard (host-run operator surface: smackerel.sh + scripts/)..."
        bash "$SCRIPT_DIR/.github/bubbles/scripts/macos-portability-guard.sh" \
          "$SCRIPT_DIR/smackerel.sh" "$SCRIPT_DIR/scripts" || exit 1
        echo "macOS/WSL portability guard: OK"
        # Spec 102 SCOPE-102-01 — smackerel-ml compute-only invariant guard.
        # Asserts the Python ML sidecar (ml/**) holds no forbidden datastore
        # driver, reads no direct datastore URL, and loads the PROJECTED
        # secret-free ml.env (never app.env). Pure bash/grep/find/awk static
        # gate -- no Docker, no bundle build -- so it runs identically here and
        # in CI. Fail-closed with NO bypass flag (mirrors the isolated-ML-sidecar
        # invariant + QF spec 089 Scope C).
        echo "Running python-compute-only guard (smackerel-ml compute-only invariant)..."
        bash "$SCRIPT_DIR/scripts/lint/python-compute-only-guard.sh" || exit 1
        echo "python-compute-only guard: OK"
        ;;
      *)
        usage
        exit 1
        ;;
    esac
    ;;
  up)
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    env_file="$(smackerel_require_env_file "$TARGET_ENV")"
    smackerel_assert_host_resources "$TARGET_ENV"
    compose_wait_timeout_s="$(smackerel_env_value "$env_file" "COMPOSE_WAIT_TIMEOUT_S")"
    if [[ -z "$compose_wait_timeout_s" ]]; then
      echo "ERROR: COMPOSE_WAIT_TIMEOUT_S missing from generated config" >&2
      exit 1
    fi
    if [[ "$TARGET_ENV" == "test" ]]; then
      smackerel_with_stack_lock "$TARGET_ENV" smackerel_run_up "$TARGET_ENV" "$env_file" "$compose_wait_timeout_s"
    else
      smackerel_run_up "$TARGET_ENV" "$env_file" "$compose_wait_timeout_s"
    fi
    ;;
  down)
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    if [[ "$TARGET_ENV" == "test" ]]; then
      smackerel_with_stack_lock "$TARGET_ENV" smackerel_run_down "$TARGET_ENV" "$DOWN_VOLUMES"
    else
      smackerel_run_down "$TARGET_ENV" "$DOWN_VOLUMES"
    fi
    ;;
  status)
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    env_file="$(smackerel_require_env_file "$TARGET_ENV")"
    core_url="$(smackerel_env_value "$env_file" "CORE_EXTERNAL_URL")"
    smackerel_compose "$TARGET_ENV" ps
    curl --max-time 5 -fsS "$core_url/api/health"
    ;;
  logs)
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    if [[ $# -gt 0 ]]; then
      smackerel_compose "$TARGET_ENV" logs "$1"
    else
      smackerel_compose "$TARGET_ENV" logs
    fi
    ;;
  pre-flight)
    # Spec 099 — standalone host resource pre-flight. Exit 0 = host has >= the
    # SST-configured minimum available RAM + disk for heavy ops; exit 1 = below
    # threshold (prints current-vs-required + remediation). Read-only; mutates
    # no runtime state. Honors SMACKEREL_PREFLIGHT_OVERRIDE=1 (warn + exit 0).
    smackerel_require_env_file "$TARGET_ENV" >/dev/null
    smackerel_assert_host_resources "$TARGET_ENV"
    ;;
  clean)
    SUBCOMMAND="${1:-}"
    # spec 103 — repo-CLI unit harness entrypoint (Docker-free). Intercept BEFORE
    # require_docker / smackerel_generate_config so the cleanup-image-reclamation
    # unit harness runs with no Docker daemon and no generated env.
    if [[ "$SUBCOMMAND" == "test" ]]; then
      exec bash "$SCRIPT_DIR/scripts/commands/clean_image_reclamation_test.sh"
    fi
    require_docker
    smackerel_generate_config "$TARGET_ENV" >/dev/null
    case "$SUBCOMMAND" in
      status)
        smackerel_compose "$TARGET_ENV" ps -a
        ;;
      measure)
        docker system df
        ;;
      smart)
        if [[ "$TARGET_ENV" == "test" ]]; then
          smackerel_with_stack_lock "$TARGET_ENV" smackerel_run_down "$TARGET_ENV" false
        else
          smackerel_run_down "$TARGET_ENV" false
        fi
        # spec 103 — age-bounded, project-scoped, dev-plane-only unused-image
        # reclamation, AFTER the teardown (so `docker compose down` first releases
        # the running containers' image references, making aged orphaned versions
        # eligible while the just-built current image stays < min age). Gated by
        # the SST flag; SMACKEREL_ENV (read from the generated env) is passed to
        # the executor, whose assert_dev_plane refuses on any non-dev plane.
        # clean full/status/measure are untouched.
        clean_env_file="$(smackerel_require_env_file "$TARGET_ENV")"
        if [[ "$(smackerel_env_value "$clean_env_file" "CLEANUP_REMOVE_UNUSED_IMAGES")" == "true" ]]; then
          SMACKEREL_ENV="$(smackerel_env_value "$clean_env_file" "SMACKEREL_ENV")" \
            prune_unused_images_aged \
            "$(smackerel_env_value "$clean_env_file" "CLEANUP_UNUSED_IMAGE_MIN_AGE_HOURS")" \
            "$(smackerel_env_value "$clean_env_file" "CLEANUP_UNUSED_IMAGE_SCOPE")"
        else
          echo "Aged unused-image reclamation disabled (cleanup.remove_unused_images=false)"
        fi
        ;;
      full)
        if [[ "$TARGET_ENV" == "test" ]]; then
          smackerel_with_stack_lock "$TARGET_ENV" smackerel_run_down "$TARGET_ENV" true
        else
          smackerel_run_down "$TARGET_ENV" true
        fi
        ;;
      *)
        usage
        exit 1
        ;;
    esac
    ;;
  help)
    usage
    ;;
  local-client-build)
    bash "$SCRIPT_DIR/scripts/commands/local-client-build.sh" "$@"
    ;;
  deploy-target)
    bash "$SCRIPT_DIR/scripts/commands/deploy_target.sh" "$@"
    ;;
  deploy)
    # knb spec 019 scope 05 — zero-manual deploy orchestrator shim per
    # design.md D2 (=<15 non-blank/non-comment lines; sources shared
    # scripts/deploy/orchestrator.sh; sets KNB_PRODUCT; forwards "$@").
    # Legacy `deploy-target` arm above remains the spec-017/018 baseline
    # (C4 backward compat); orchestrator phases are NOT injected into it.
    # NOTE (spec 021 B1b): the `deploy` subcommand was ALREADY consumed by the
    # top-level COMMAND dispatch (`shift || true` after `COMMAND="${1:-help}"`).
    # Do NOT shift again here — a second shift silently eats the <target>
    # positional, so the orchestrator refuses with E019-FLAG-INVALID ("got 0
    # positional argument"). That latent double-shift kept PATH 1 from ever
    # being exercised on self-hosted.
    target="${1:?missing required: deploy <target> (e.g. self-hosted); see ./smackerel.sh --help}"
    shift
    KNB_REPO_ROOT="${KNB_REPO_ROOT:-${DEPLOY_TARGETS_ROOT:-$HOME/knb}}"
    if [[ ! -f "$KNB_REPO_ROOT/scripts/deploy/orchestrator.sh" ]]; then
      echo "missing: knb orchestrator at $KNB_REPO_ROOT/scripts/deploy/orchestrator.sh" >&2
      echo "  remediation: set \$KNB_REPO_ROOT or \$DEPLOY_TARGETS_ROOT to your knb checkout (default: \$HOME/knb)" >&2
      exit 1
    fi
    export KNB_PRODUCT="smackerel"
    export KNB_REPO_ROOT
    exec bash "$KNB_REPO_ROOT/scripts/deploy/orchestrator.sh" "$target" "$@"
    ;;
  release)
    # Thin wrapper over bubbles framework + knb adapter.
    # Sub-actions: guard | reconcile | flag-audit | backfill-plan | status
    # Real cut/promote/rollback flow lands when the framework workflow modes
    # are wired into a runtime; today this is the operator entry point.
    SUBCOMMAND="${1:-status}"
    shift || true
    BUBBLES_DIR="$SCRIPT_DIR/.github/bubbles"
    case "$SUBCOMMAND" in
      guard)
        bash "$BUBBLES_DIR/scripts/release-train-guard.sh" "$SCRIPT_DIR" "$@"
        ;;
      flag-audit)
        bash "$BUBBLES_DIR/scripts/release-train-flag-audit.sh" "$SCRIPT_DIR" "$@"
        ;;
      backfill-plan)
        bash "$BUBBLES_DIR/scripts/release-train-backfill-planner.sh" "$SCRIPT_DIR" "$@"
        ;;
      reconcile)
        # G101 release-delivery reconciliation, aggregated across every phase.
        #
        # The framework guard is per-phase by design, so hand-invoking it can
        # only ever prove the ONE phase the operator happened to name. This arm
        # discovers every phase packet on disk and runs all of them, which is
        # what makes it safe to wire into pre-push and CI as a single call.
        #
        # No --skip / --force / --ignore bypass exists: the only way past a
        # failure is to fix the drift (same posture as `release guard`).
        RECONCILE_GUARD="$BUBBLES_DIR/scripts/release-delivery-reconciliation-guard.sh"
        if [[ ! -f "$RECONCILE_GUARD" ]]; then
          echo "[release reconcile] guard not found: $RECONCILE_GUARD" >&2
          echo "  remediation: restore the bubbles install under .github/bubbles/scripts/" >&2
          exit 1
        fi

        RECONCILE_PHASES=()
        while [[ $# -gt 0 ]]; do
          case "$1" in
            --phase)
              RECONCILE_PHASES+=("${2:?--phase requires a value}")
              shift 2
              ;;
            --phase=*)
              RECONCILE_PHASES+=("${1#*=}")
              shift
              ;;
            *)
              echo "Unknown release reconcile option: $1" >&2
              echo "Usage: ./smackerel.sh release reconcile [--phase <name>]" >&2
              exit 1
              ;;
          esac
        done

        if [[ ${#RECONCILE_PHASES[@]} -eq 0 ]]; then
          for _features_md in "$SCRIPT_DIR"/docs/releases/*/features.md; do
            [[ -f "$_features_md" ]] || continue
            RECONCILE_PHASES+=("$(basename "$(dirname "$_features_md")")")
          done
        fi

        # A discovery that finds nothing is a broken repo, not a clean run.
        if [[ ${#RECONCILE_PHASES[@]} -eq 0 ]]; then
          echo "[release reconcile] no phase packets found under docs/releases/*/features.md" >&2
          exit 1
        fi

        RECONCILE_FAILED=0
        RECONCILE_SUMMARY=()
        for _phase in "${RECONCILE_PHASES[@]}"; do
          echo ""
          echo "=== release reconcile — phase: $_phase ==="
          # Aggregate rather than short-circuit: a later phase must never be
          # masked by an earlier failure, or one fix at a time is all an
          # operator ever learns about.
          if bash "$RECONCILE_GUARD" --repo-root "$SCRIPT_DIR" --phase "$_phase" --require-coverage; then
            RECONCILE_SUMMARY+=("  PASS  $_phase")
          else
            _phase_exit=$?
            RECONCILE_SUMMARY+=("  FAIL  $_phase (exit $_phase_exit)")
            RECONCILE_FAILED=1
          fi
        done

        echo ""
        echo "Release-delivery reconciliation (G101) — per-phase verdict:"
        printf '%s\n' "${RECONCILE_SUMMARY[@]}"
        if [[ $RECONCILE_FAILED -ne 0 ]]; then
          echo "[release reconcile] FAILED — release-delivery drift in at least one phase." >&2
          exit 1
        fi
        echo "[release reconcile] OK — ${#RECONCILE_PHASES[@]} phase(s) reconciled."
        ;;
      status|"")
        echo "Release trains declared in config/release-trains.yaml:"
        yq -r '.trains[] | "  \(.id) — phase: \(.phase) — slot: \(.target_slot)"' "$SCRIPT_DIR/config/release-trains.yaml" 2>/dev/null
        echo ""
        echo "Subcommands:"
        echo "  release guard           — validate release-trains.yaml + G110/G111"
        echo "  release reconcile       — G101 delivery reconciliation across every phase"
        echo "  release reconcile --phase <name>  — reconcile a single phase"
        echo "  release flag-audit      — list overdue feature flags"
        echo "  release backfill-plan   — advisory backfill suggestions for legacy specs"
        ;;
      *)
        echo "Unknown release subcommand: $SUBCOMMAND" >&2
        echo "Available: guard | reconcile | flag-audit | backfill-plan | status" >&2
        exit 1
        ;;
    esac
    ;;
  upkeep)
    # Thin wrapper for repo-side upkeep utilities.
    # The actual run-task dispatcher lives knb-side; this wrapper covers
    # repo-local config inspection and forward-pointers to the knb engine.
    SUBCOMMAND="${1:-status}"
    shift || true
    BUBBLES_DIR="$SCRIPT_DIR/.github/bubbles"
    case "$SUBCOMMAND" in
      calendar)
        bash "$BUBBLES_DIR/scripts/upkeep-calendar.sh" "$SCRIPT_DIR" "$@"
        ;;
      status|"")
        echo "Upkeep calendar declared in config/upkeep-calendar.yaml:"
        yq -r '.tasks[] | "  \(.id) — cadence: \(.cadence)"' "$SCRIPT_DIR/config/upkeep-calendar.yaml" 2>/dev/null
        echo ""
        echo "Subcommands:"
        echo "  upkeep calendar         — list due tasks based on upkeep ledger on this host"
        echo ""
        echo "Per-product upkeep hooks (backup, restore-test, bcdr-drill, …) run on the"
        echo "self-hosted host via the knb-side dispatcher. See <knb-repo>/.github/skills/"
        echo "knb-upkeep-dispatcher/SKILL.md for systemd timer install + manual invocation."
        ;;
      *)
        echo "Unknown upkeep subcommand: $SUBCOMMAND" >&2
        echo "Available: calendar | status" >&2
        exit 1
        ;;
    esac
    ;;
  *)
    usage
    exit 1
    ;;
esac