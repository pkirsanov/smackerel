#!/usr/bin/env bash
# Capability: hybrid-evidence-research-runtime, measured-budget-session-epoch-runtime
# Capability: observability-posture-and-slo-gates,
# Capability: session-aware-runtime-coordination, supported-interop-apply
# Capability: dod-gherkin-fidelity-threshold
# ────────────────────────────────────────────────────────────────────
# bubbles — Lightweight CLI for Bubbles governance queries and script dispatch
# ────────────────────────────────────────────────────────────────────
# Project-agnostic. Works in any repo with specs/ and bubbles/scripts/.
#
# Usage:
#   bash bubbles/scripts/cli.sh <command> [args...]
#
# Commands:
#   status                        Show all specs with status, mode, scope counts
#   specs [--range M-N] [--cat X] List/filter specs (categories: business, infra, all)
#   blocked                       Show only blocked specs with reasons
#   dod <spec>                    Show unchecked DoD items for a spec
#   policy <subcommand>           Manage control-plane defaults and provenance
#   runtime <subcommand>          Manage runtime leases and coordination
#   session                       Show current session state
#   lint <spec>                   Run artifact lint on a spec
#   agnosticity [--staged]        Check portable Bubbles surfaces for drift
#   guard <spec>                  Run state transition guard on a spec
#   runtime-selftest              Run runtime lease selftest coverage
#   repository-binding-selftest [--suite=foundation|all]
#                                 Run focused or aggregate repository-binding selftests
#   finding-closure-selftest      Run finding-set closure selftest coverage
#   scan <spec>                   Run implementation reality scan on a spec
#   regression-quality [args...]  Run bailout/adversarial regression quality scan on test files or dirs
#   docs-registry [mode]          Show framework-default or effective managed-doc registry
#   release-train-backfill [repo] Advisory: propose releaseTrain for specs missing one
#   work-tracker-project --feature-dir <dir>
#                                 Project a feature's state.json into a neutral work item
#   framework-write-guard         Check downstream framework-managed files against install provenance
#   interop <subcommand>          Detect, import, apply, and inspect project-owned interop packets
#   framework-validate            Run framework self-validation across core guard and selftest surfaces
#   release-check                 Run source-repo release hygiene checks
#   framework-events [options]    Show typed framework event history
#   run-state [options]           Show active and recent workflow run-state records
#   repo-readiness [path] [--profile PROFILE]  Run advisory repo-readiness checks
#   framework-proposal <slug>     Scaffold a project-owned upstream Bubbles change proposal
#   audit-done [--changed|--recertify-all]  Audit done specs using advisory/changed/recertification profiles
#   metrics <subcommand>          Manage metrics and activity tracking
#   lessons [add|--all|compact]   Record, view, or compact lessons-learned memory
#   recall <subcommand>           Search, read, inspect, sync, or curate experience recall
#   skill-proposals [subcommand]  Show or dismiss generated skill proposals
#   profile [subcommand]          Show, list, or change adoption profiles plus developer observations
#   sunnyvale <alias>             Resolve a Sunnyvale alias (agent or mode)
#   aliases                       List all Sunnyvale aliases
#   help                          Show this help message
#
# Spec argument formats:
#   027                           Resolves to specs/027-* (first match)
#   specs/027-feature-name        Full path
#   027-feature-name              Folder name
# ────────────────────────────────────────────────────────────────────

set -uo pipefail

# IMP-102 SCOPE-5: Bubbles requires bash 4.0+ — the framework uses associative
# arrays (declare -A) pervasively (12+ scripts). On stock macOS bash 3.2 these
# constructs fail; previously cli.sh sourced them under `set -uo pipefail` WITHOUT
# `-e` and returned exit 0, silently MASKING the breakage from installers/doctor/
# CI. Fail LOUDLY and EARLY (before sourcing any declare -A script) instead.
if [[ -z "${BASH_VERSINFO:-}" ]] || (( ${BASH_VERSINFO[0]:-0} < 4 )); then
  printf 'ERROR: Bubbles requires bash 4.0+ (found %s). Install a newer bash (e.g. `brew install bash` on macOS) and re-run.\n' "${BASH_VERSION:-unknown}" >&2
  exit 1
fi

# Source fun mode support
source "$(dirname "${BASH_SOURCE[0]}")/fun-mode.sh"

# Source alias resolution
source "$(dirname "${BASH_SOURCE[0]}")/aliases.sh"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Resolve the managed Python interpreter ONCE, for every cli.sh command, before
# any subcommand runs. bubbles_python_activate exports PATH, so every child
# process inherits it — framework-validate and the ~15 selftests that call
# `python3 -c "import yaml"` directly are covered without editing each one, and
# a selftest added tomorrow is covered too. No-op unless the managed environment
# is provisioned AND PATH's python3 does not already satisfy, so an operator who
# installed the packages their own way keeps their interpreter.
# Provision with: bash bubbles/scripts/python-env.sh --provision
if [[ -f "$SCRIPT_DIR/python-env.sh" ]]; then
  # shellcheck source=bubbles/scripts/python-env.sh
  source "$SCRIPT_DIR/python-env.sh"
  bubbles_python_activate >/dev/null 2>&1 || true
fi
if [[ "$(basename "$(dirname "$SCRIPT_DIR")")" == "bubbles" && "$(basename "$(dirname "$(dirname "$SCRIPT_DIR")")")" == ".github" ]]; then
  REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
  FRAMEWORK_DIR="$REPO_ROOT/.github/bubbles"
  AGENTS_DIR="$REPO_ROOT/.github/agents"
else
  REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
  FRAMEWORK_DIR="$REPO_ROOT/bubbles"
  AGENTS_DIR="$REPO_ROOT/agents"
fi
SPECS_DIR="$REPO_ROOT/specs"
SESSION_FILE="$REPO_ROOT/.specify/memory/bubbles.session.json"
CONTROL_PLANE_CONFIG="$REPO_ROOT/.specify/memory/bubbles.config.json"
CONTROL_PLANE_METRICS_DIR="$REPO_ROOT/.specify/metrics"
CONTROL_PLANE_METRICS_FILE="$CONTROL_PLANE_METRICS_DIR/events.jsonl"
CONTROL_PLANE_ACTIVITY_FILE="$CONTROL_PLANE_METRICS_DIR/activity.jsonl"
CONTROL_PLANE_OBSERVATIONS_FILE="$CONTROL_PLANE_METRICS_DIR/observations.jsonl"
CONTROL_PLANE_RUNTIME_DIR="$REPO_ROOT/.specify/runtime"
CONTROL_PLANE_RUNTIME_FILE="$CONTROL_PLANE_RUNTIME_DIR/resource-leases.json"
CONTROL_PLANE_EVENT_FILE="$CONTROL_PLANE_RUNTIME_DIR/framework-events.jsonl"
CONTROL_PLANE_RUN_STATE_FILE="$CONTROL_PLANE_RUNTIME_DIR/workflow-runs.json"
ACTION_RISK_REGISTRY_FILE="$FRAMEWORK_DIR/action-risk-registry.yaml"
ADOPTION_PROFILES_FILE="$FRAMEWORK_DIR/adoption-profiles.yaml"

configure_repository_binding_test_root() {
  local test_root="${BUBBLES_REPOSITORY_BINDING_TEST_ROOT:-}"

  [[ "${CURRENT_BUBBLES_COMMAND:-}" == "repository-binding-selftest" ]] || return 0
  if [[ -z "$test_root" ]]; then
    test_root="$(mktemp -d "${TMPDIR:-/tmp}/bubbles-repository-binding-cli.XXXXXX")" || {
      echo "repository-binding-selftest: unable to create hermetic CLI bookkeeping root" >&2
      return 2
    }
  elif [[ "$test_root" != /* ]]; then
    echo "repository-binding-selftest: BUBBLES_REPOSITORY_BINDING_TEST_ROOT must be absolute" >&2
    return 2
  fi

  mkdir -p "$test_root/.specify/memory" "$test_root/.specify/runtime" || return 2
  test_root="$(cd -P -- "$test_root" && pwd -P)" || return 2
  SESSION_FILE="$test_root/.specify/memory/bubbles.session.json"
  CONTROL_PLANE_RUNTIME_DIR="$test_root/.specify/runtime"
  CONTROL_PLANE_RUNTIME_FILE="$CONTROL_PLANE_RUNTIME_DIR/resource-leases.json"
  CONTROL_PLANE_EVENT_FILE="$CONTROL_PLANE_RUNTIME_DIR/framework-events.jsonl"
  CONTROL_PLANE_RUN_STATE_FILE="$CONTROL_PLANE_RUNTIME_DIR/workflow-runs.json"
  printf 'repository-binding-selftest: CLI bookkeepingRoot=%s\n' "$test_root"
}

# ── Colors ──────────────────────────────────────────────────────────
if [[ -t 1 ]]; then
  GREEN='\033[0;32m'; YELLOW='\033[0;33m'; RED='\033[0;31m'
  BLUE='\033[0;34m'; CYAN='\033[0;36m'; BOLD='\033[1m'
  DIM='\033[2m'; NC='\033[0m'
else
  GREEN='' YELLOW='' RED='' BLUE='' CYAN='' BOLD='' DIM='' NC=''
fi

# ── Helpers ─────────────────────────────────────────────────────────

die() { echo -e "${RED}Error:${NC} $*" >&2; exit 1; }

source "$SCRIPT_DIR/trust-metadata.sh"
source "$SCRIPT_DIR/adoption-profile-lib.sh"

active_adoption_profile() {
  bubbles_active_adoption_profile "$CONTROL_PLANE_CONFIG"
}

adoption_profile_ids() {
  bubbles_adoption_profile_ids "$ADOPTION_PROFILES_FILE"
}

adoption_profile_value() {
  local profile="$1"
  local key="$2"

  [[ -f "$ADOPTION_PROFILES_FILE" ]] || return 1

  awk -v profile="$profile" -v key="$key" '
    /^profiles:/ { in_profiles=1; next }
    in_profiles && $0 ~ ("^  " profile ":$") { in_profile=1; next }
    in_profile && /^  [A-Za-z0-9_-]+:$/ { in_profile=0 }
    in_profile && $0 ~ ("^    " key ":") {
      sub("^    " key ":[[:space:]]*", "", $0)
      gsub(/^"|"$/, "", $0)
      print
      exit
    }
  ' "$ADOPTION_PROFILES_FILE"
}

adoption_profile_list() {
  local profile="$1"
  local key="$2"

  [[ -f "$ADOPTION_PROFILES_FILE" ]] || return 0

  awk -v profile="$profile" -v key="$key" '
    /^profiles:/ { in_profiles=1; next }
    in_profiles && $0 ~ ("^  " profile ":$") { in_profile=1; next }
    in_profile && /^  [A-Za-z0-9_-]+:$/ { in_profile=0; in_list=0 }
    in_profile && $0 ~ ("^    " key ":$") { in_list=1; next }
    in_list && /^    [A-Za-z0-9_-]+:/ { in_list=0 }
    in_list && /^    - / {
      sub(/^    - /, "", $0)
      gsub(/^"|"$/, "", $0)
      print
    }
  ' "$ADOPTION_PROFILES_FILE"
}

effective_adoption_profile() {
  local requested_profile="${1:-}"
  local profile="$requested_profile"

  if [[ -z "$profile" ]]; then
    profile="$(active_adoption_profile)"
  fi

  if [[ -z "$profile" ]]; then
    profile='delivery'
  fi

  # An unrecognised profile used to resolve to 'delivery' here while
  # developer-profile.sh and repo-readiness.sh both exited 1 on the same input,
  # so a typo in bubbles.config.json made the CLI quietly behave as a different
  # profile than the tools that read the same file.
  if bubbles_adoption_profile_is_known "$profile" "$ADOPTION_PROFILES_FILE"; then
    printf '%s' "$profile"
    return 0
  fi

  echo "Unknown adoption profile: $profile" >&2
  exit 1
}

is_framework_repo() {
  [[ "$SCRIPT_DIR" != *"/.github/bubbles/scripts" ]]
}

project_root() {
  printf '%s\n' "$REPO_ROOT"
}

require_framework_repo_for_hooks() {
  if ! is_framework_repo; then
    die "Bubbles git hooks may only be installed in the Bubbles framework repo. Consumer repos should use Bubbles but must not install Bubbles-managed pre-commit/pre-push hooks."
  fi
}

require_downstream_repo_for_framework_proposal() {
  if is_framework_repo; then
    die "Framework proposals belong in consumer repos. Implement the change directly in the Bubbles source repo instead of scaffolding a downstream proposal here."
  fi
}

# Resolve a spec identifier to a directory path
resolve_spec() {
  local input="$1"

  # Already a valid path
  if [[ -d "$input" ]]; then echo "$input"; return 0; fi

  # Try specs/<input>
  if [[ -d "$SPECS_DIR/$input" ]]; then echo "$SPECS_DIR/$input"; return 0; fi

  # Try numeric prefix match: 027 → specs/027-*
  if [[ "$input" =~ ^[0-9]+$ ]]; then
    local padded
    padded=$(printf "%03d" "$input")
    local match
    match=$(find "$SPECS_DIR" -maxdepth 1 -type d -name "${padded}-*" 2>/dev/null | head -1)
    if [[ -n "$match" ]]; then echo "$match"; return 0; fi
  fi

  die "Cannot resolve spec: $input\nTry: number (027), name (027-feature), or path (specs/027-feature)"
}

# Extract a JSON string field value (simple grep-based, no jq dependency)
json_field() {
  local file="$1" field="$2"
  grep -oE "\"$field\"[[:space:]]*:[[:space:]]*\"[^\"]+\"" "$file" 2>/dev/null \
    | head -1 | sed -E 's/.*"([^"]+)"$/\1/' || true
}

default_control_plane_config() {
  cat << 'EOF'
{
  "version": 2,
  "adoptionProfile": "delivery",
  "defaults": {
    "grill": {
      "mode": "off",
      "source": "repo-default"
    },
    "tdd": {
      "mode": "scenario-first",
      "defaultForModes": ["bugfix-fastlane", "chaos-hardening"],
      "source": "repo-default"
    },
    "autoCommit": {
      "mode": "off",
      "source": "repo-default"
    },
    "lockdown": {
      "default": false,
      "requireGrillForInvalidation": true,
      "source": "repo-default"
    },
    "regression": {
      "immutability": "protected-scenarios",
      "source": "repo-default"
    },
    "validation": {
      "certificationRequired": true,
      "source": "repo-default"
    },
    "runtime": {
      "leaseTtlMinutes": 20,
      "staleAfterMinutes": 60,
      "reusePolicy": "fingerprint-match-only",
      "source": "repo-default"
    }
  },
  "modeOverrides": {
    "bugfix-fastlane": {
      "tdd": {
        "mode": "scenario-first",
        "source": "workflow-forced"
      }
    },
    "chaos-hardening": {
      "tdd": {
        "mode": "scenario-first",
        "source": "workflow-forced"
      }
    }
  },
  "metrics": {
    "enabled": false,
    "activityTrackingEnabled": false
  }
}
EOF
}

ensure_control_plane_config() {
  mkdir -p "$(dirname "$CONTROL_PLANE_CONFIG")" "$CONTROL_PLANE_METRICS_DIR"
  if [[ ! -f "$CONTROL_PLANE_CONFIG" ]]; then
    default_control_plane_config > "$CONTROL_PLANE_CONFIG"
  fi
}

bootstrap_placeholder_count() {
  local target_file="$1"

  if [[ ! -f "$target_file" ]]; then
    printf '%s' '0'
    return 0
  fi

  grep -oE '\[TODO([^]]*)\]|> \*\*TODO:\*\*|\{\{[A-Z_]+\}\}' "$target_file" 2>/dev/null | wc -l | tr -d ' '
}

json_escape() {
  local raw="$1"
  raw=${raw//\\/\\\\}
  raw=${raw//"/\\"}
  raw=${raw//$'\n'/\\n}
  raw=${raw//$'\r'/\\r}
  raw=${raw//$'\t'/\\t}
  printf '%s' "$raw"
}

append_jsonl() {
  local target_file="$1"
  local payload="$2"

  mkdir -p "$(dirname "$target_file")"
  printf '%s\n' "$payload" >> "$target_file"
}

current_timestamp() {
  date -u +"%Y-%m-%dT%H:%M:%SZ"
}

derive_session_id() {
  if [[ -n "${BUBBLES_SESSION_ID:-}" ]]; then
    printf '%s' "$BUBBLES_SESSION_ID"
    return 0
  fi

  if [[ -f "$SESSION_FILE" ]]; then
    local session_id
    session_id="$({ grep -oE '"sessionId"[[:space:]]*:[[:space:]]*"[^"]+"' "$SESSION_FILE" | head -1 | sed -E 's/.*"([^"]+)"$/\1/'; } || true)"
    if [[ -n "$session_id" ]]; then
      printf '%s' "$session_id"
      return 0
    fi
  fi

  printf 'shell-%s' "$$"
}

derive_agent_name() {
  if [[ -n "${BUBBLES_AGENT_NAME:-}" ]]; then
    printf '%s' "$BUBBLES_AGENT_NAME"
  else
    printf '%s' 'cli'
  fi
}

current_branch_name() {
  git -C "$REPO_ROOT" rev-parse --abbrev-ref HEAD 2>/dev/null || printf '%s' 'unknown'
}

generate_run_id() {
  printf 'wrn_%s_%04d' "$(date -u +%Y%m%d%H%M%S)" "$((RANDOM % 10000))"
}

ensure_runtime_event_log() {
  mkdir -p "$CONTROL_PLANE_RUNTIME_DIR"
  touch "$CONTROL_PLANE_EVENT_FILE"
}

ensure_run_state_registry() {
  mkdir -p "$CONTROL_PLANE_RUNTIME_DIR"
  if [[ ! -f "$CONTROL_PLANE_RUN_STATE_FILE" ]]; then
    cat > "$CONTROL_PLANE_RUN_STATE_FILE" <<'EOF'
{
  "version": 1,
  "activeRuns": [
  ],
  "recentRuns": [
  ]
}
EOF
  fi
}

# Reads one section of the run registry as ONE COMPACT RECORD PER LINE.
#
# The previous implementation printed any line inside the section containing a
# "{". That silently assumed the file was always written one-record-per-line —
# an assumption nothing enforced. The moment a registry was pretty-printed (by
# jq, an editor, a formatter, or any other writer), every record's first line
# was a bare "{", the reader returned "{" per record, and the writer faithfully
# published "    {," for each. The read-modify-write cycle then made it
# permanent.
#
# That is not hypothetical: a downstream registry was found with 25 consecutive
# records reduced to a bare "{,". Uniform, repeated damage like that is the
# tell — it is a deterministic transform applied N times, NOT torn writes,
# which leave ragged one-off splices (that is the separate staging-path defect
# fixed in write_run_state_registry). Either way the file is unparseable, so
# every consumer of that ledger — including the abandoned-run reaper — is blind.
#
# This parses structurally instead: it tracks string state and brace depth, so
# a record is emitted when its braces balance regardless of how the source was
# formatted. Whitespace between tokens is dropped, whitespace inside strings is
# preserved. Deliberately still no jq dependency (see field_from_json_line).
run_state_lines() {
  local section="$1"

  ensure_run_state_registry

  awk -v target="$section" '
    BEGIN { started = 0; instr = 0; esc = 0; depth = 0; rec = "" }
    {
      line = $0
      start = 1
      if (!started) {
        if (match(line, "\"" target "\"[ \t]*:[ \t]*\\[") == 0) next
        started = 1
        start = RSTART + RLENGTH
      }
      for (i = start; i <= length(line); i++) {
        c = substr(line, i, 1)
        if (instr) {
          rec = rec c
          if (esc) { esc = 0 }
          else if (c == "\\") { esc = 1 }
          else if (c == "\"") { instr = 0 }
          continue
        }
        if (c == "\"") { instr = 1; rec = rec c; continue }
        if (c == "{") { depth++; rec = rec c; continue }
        if (c == "}") {
          depth--
          rec = rec c
          if (depth == 0) { print rec; rec = "" }
          continue
        }
        if (depth > 0) {
          if (c == " " || c == "\t") continue
          rec = rec c
          continue
        }
        if (c == "]") { exit }
      }
    }
  ' "$CONTROL_PLANE_RUN_STATE_FILE"
}

write_run_state_registry() {
  local active_lines="$1"
  local recent_lines="$2"
  # The staging path MUST be unique per writer. A shared ".tmp" is not a
  # staging file, it is a shared mutable buffer: two concurrent writers open
  # the same path, the second truncates what the first is still writing, and
  # whichever renames last publishes the interleaved result. The rename below
  # is atomic; the staging file was not, so atomicity bought nothing.
  #
  # This one is confirmed in the field, not theoretical. A registry was found
  # holding a record cut off mid-value at `"posture":"f` with a DIFFERENT
  # record's bytes continuing from that exact offset, the two runs started two
  # seconds apart. That is an interleave, and only a shared staging path can
  # produce it.
  #
  # It is NOT the only corruption mode, and the two are easy to confuse. A
  # second registry was destroyed by formatting fragility in the reader (see
  # run_state_lines) and shows a completely different signature: uniform,
  # repeated, single-threaded. Read both notes before blaming concurrency for
  # a damaged ledger — the shapes tell you which defect fired.
  #
  # This uses mktemp rather than "$$.$RANDOM". Both of those are unreliable
  # here: inside a subshell `$$` is the PARENT's pid, and subshells forked
  # from one shell replay the SAME $RANDOM sequence, so the "unique" path
  # collides exactly when contention is highest. mktemp asks the kernel for
  # an exclusively-created name and cannot collide.
  local tmp_file
  tmp_file="$(mktemp "${CONTROL_PLANE_RUN_STATE_FILE}.tmp.XXXXXX")" || return 1
  local active_count=0 recent_count=0 active_index=0 recent_index=0 line

  active_count=$(printf '%s\n' "$active_lines" | sed '/^$/d' | wc -l | tr -d ' ')
  recent_count=$(printf '%s\n' "$recent_lines" | sed '/^$/d' | wc -l | tr -d ' ')

  {
    echo '{'
    echo '  "version": 1,'
    echo '  "activeRuns": ['
    while IFS= read -r line; do
      [[ -n "$line" ]] || continue
      active_index=$((active_index + 1))
      if [[ "$active_index" -lt "$active_count" ]]; then
        printf '    %s,\n' "$line"
      else
        printf '    %s\n' "$line"
      fi
    done <<< "$active_lines"
    echo '  ],'
    echo '  "recentRuns": ['
    while IFS= read -r line; do
      [[ -n "$line" ]] || continue
      recent_index=$((recent_index + 1))
      if [[ "$recent_index" -lt "$recent_count" ]]; then
        printf '    %s,\n' "$line"
      else
        printf '    %s\n' "$line"
      fi
    done <<< "$recent_lines"
    echo '  ]'
    echo '}'
  } > "$tmp_file" || {
    rm -f "$tmp_file"
    return 1
  }

  # Publish atomically. A failed rename must not leave the staging file behind,
  # because a leaked temp is indistinguishable from a live one to the next
  # writer that tries to clean up.
  mv "$tmp_file" "$CONTROL_PLANE_RUN_STATE_FILE" || {
    rm -f "$tmp_file"
    return 1
  }
}

field_from_json_line() {
  local line="$1"
  local field="$2"

  printf '%s\n' "$line" | sed -nE "s/.*\"${field}\":\"([^\"]*)\".*/\1/p"
}

runtime_attachment_for_session() {
  local session_id="$1"
  local attachments=''
  local line lease_id

  [[ -n "$session_id" && -f "$CONTROL_PLANE_RUNTIME_FILE" ]] || {
    printf '%s' ''
    return 0
  }

  while IFS= read -r line; do
    [[ -n "$line" ]] || continue
    if [[ "$line" == *'"status":"active"'* ]] && [[ "$line" == *"\"$session_id\""* ]]; then
      lease_id="$(field_from_json_line "$line" 'leaseId')"
      [[ -n "$lease_id" ]] || continue
      if [[ -z "$attachments" ]]; then
        attachments="$lease_id"
      else
        attachments="$attachments,$lease_id"
      fi
    fi
  done < <(awk '
    /"leases"[[:space:]]*:[[:space:]]*\[/ { in_leases = 1; next }
    in_leases && /^[[:space:]]*\]/ { exit }
    in_leases && /"leaseId"/ {
      gsub(/^[[:space:]]+/, "", $0)
      sub(/,[[:space:]]*$/, "", $0)
      print $0
    }
  ' "$CONTROL_PLANE_RUNTIME_FILE")

  printf '%s' "$attachments"
}

classify_run_posture() {
  local command_name="$1"
  local command_args="$2"

  case "$command_name" in
    session) printf '%s' 'resume' ;;
    *)
      if [[ "$command_args" == *'--retry'* || "$command_args" == *' retry'* ]]; then
        printf '%s' 'retry'
      elif [[ "$command_args" == *'resume'* || "$command_args" == *'continue'* ]]; then
        printf '%s' 'resume'
      else
        printf '%s' 'fresh'
      fi
      ;;
  esac
}

registry_default_risk_class() {
  local command_name="$1"
  local value=''

  if [[ -f "$ACTION_RISK_REGISTRY_FILE" ]]; then
    value="$({
      awk -v cmd="$command_name" '
        $0 == "  " cmd ":" { in_cmd = 1; next }
        in_cmd && $0 ~ /^  [^[:space:]].*:/ { exit }
        in_cmd && /defaultRiskClass:/ {
          sub(/.*defaultRiskClass:[[:space:]]*/, "", $0)
          print $0
          exit
        }
      ' "$ACTION_RISK_REGISTRY_FILE"
    } || true)"
  fi

  if [[ -n "$value" ]]; then
    printf '%s' "$value"
  else
    printf '%s' 'read_only'
  fi
}

command_effective_risk_class() {
  local command_name="$1"
  local command_args="$2"
  local default_risk

  default_risk="$(registry_default_risk_class "$command_name")"

  case "$command_name" in
    doctor)
      if [[ "$command_args" == *'--heal'* ]]; then
        printf '%s' 'owned_mutation'
      else
        printf '%s' "$default_risk"
      fi
      ;;
    hooks|framework-proposal|upgrade)
      printf '%s' 'owned_mutation'
      ;;
    audit-done|audit)
      if [[ "$command_args" == *'--fix'* || "$command_args" == *'--reopen-failing'* ]]; then
        printf '%s' 'owned_mutation'
      else
        printf '%s' "$default_risk"
      fi
      ;;
    policy)
      if [[ "$command_args" == set* || "$command_args" == reset* ]]; then
        printf '%s' 'owned_mutation'
      else
        printf '%s' "$default_risk"
      fi
      ;;
    recall)
      case "${command_args%% *}" in
        search|read|status|freshness) printf '%s' 'read_only' ;;
        sync) printf '%s' 'owned_mutation' ;;
        *) printf '%s' 'owned_mutation' ;;
      esac
      ;;
    runtime)
      case "${command_args%% *}" in
        release|reclaim-stale) printf '%s' 'runtime_teardown' ;;
        acquire|attach|heartbeat) printf '%s' 'owned_mutation' ;;
        *) printf '%s' "$default_risk" ;;
      esac
      ;;
    research)
      case "${command_args%% *}" in
        plan|run|resume|validate|publish|cancel) printf '%s' 'owned_mutation' ;;
        adapter-local-command) printf '%s' 'external_side_effect' ;;
        *) printf '%s' 'read_only' ;;
      esac
      ;;
    admission)
      case "${command_args%% *}" in
        adapter|usage) printf '%s' 'read_only' ;;
        *)
          if [[ "$command_args" == 'budget snapshot'* ]]; then
            printf '%s' 'read_only'
          else
            printf '%s' 'owned_mutation'
          fi
          ;;
      esac
      ;;
    *)
      printf '%s' "$default_risk"
      ;;
  esac
}

record_framework_event() {
  local event_type="$1"
  local result="$2"
  local duration_ms="$3"
  local details="$4"
  local risk_class="$5"
  local target="$6"
  local run_id="$7"

  ensure_runtime_event_log
  append_jsonl "$CONTROL_PLANE_EVENT_FILE" "{\"version\":1,\"type\":\"$(json_escape "$event_type")\",\"timestamp\":\"$(current_timestamp)\",\"runId\":\"$(json_escape "$run_id")\",\"sessionId\":\"$(json_escape "${CURRENT_SESSION_ID:-unknown}")\",\"command\":\"$(json_escape "${CURRENT_BUBBLES_COMMAND:-unknown}")\",\"target\":\"$(json_escape "$target")\",\"riskClass\":\"$(json_escape "$risk_class")\",\"result\":\"$(json_escape "$result")\",\"durationMs\":${duration_ms},\"details\":\"$(json_escape "$details")\"}"
}

build_run_record_line() {
  local run_id="$1"
  local status="$2"
  local started_at="$3"
  local updated_at="$4"
  local completed_at="$5"
  local result="$6"
  local duration_ms="$7"
  local target="$8"
  local runtime_attachment="$9"
  local posture="${10}"
  local risk_class="${11}"

  printf '{"runId":"%s","command":"%s","args":"%s","sessionId":"%s","agent":"%s","repo":"%s","branch":"%s","worktree":"%s","status":"%s","startedAt":"%s","updatedAt":"%s","completedAt":"%s","result":"%s","durationMs":%s,"target":"%s","runtimeAttachment":"%s","posture":"%s","riskClass":"%s"}' \
    "$(json_escape "$run_id")" \
    "$(json_escape "${CURRENT_BUBBLES_COMMAND:-unknown}")" \
    "$(json_escape "${CURRENT_BUBBLES_ARGS:-}")" \
    "$(json_escape "${CURRENT_SESSION_ID:-unknown}")" \
    "$(json_escape "${CURRENT_AGENT_NAME:-cli}")" \
    "$(json_escape "$(basename "$REPO_ROOT")")" \
    "$(json_escape "${CURRENT_BRANCH_NAME:-unknown}")" \
    "$(json_escape "$REPO_ROOT")" \
    "$(json_escape "$status")" \
    "$(json_escape "$started_at")" \
    "$(json_escape "$updated_at")" \
    "$(json_escape "$completed_at")" \
    "$(json_escape "$result")" \
    "$duration_ms" \
    "$(json_escape "$target")" \
    "$(json_escape "$runtime_attachment")" \
    "$(json_escape "$posture")" \
    "$(json_escape "$risk_class")"
}

begin_cli_run_state() {
  local active_lines new_line

  CURRENT_SESSION_ID="$(derive_session_id)"
  CURRENT_AGENT_NAME="$(derive_agent_name)"
  CURRENT_BRANCH_NAME="$(current_branch_name)"
  CURRENT_RUN_ID="$(generate_run_id)"
  CURRENT_RUN_STARTED_AT="$(current_timestamp)"
  CURRENT_RUN_POSTURE="$(classify_run_posture "${CURRENT_BUBBLES_COMMAND:-unknown}" "${CURRENT_BUBBLES_ARGS:-}")"
  CURRENT_RISK_CLASS="$(command_effective_risk_class "${CURRENT_BUBBLES_COMMAND:-unknown}" "${CURRENT_BUBBLES_ARGS:-}")"

  # Read-only (pure observation) commands MUST NOT open, lock, or mutate the
  # run-state registry. `bubbles status`, `specs`, `dod`, etc. only inspect
  # state, so recording them as active/recent runs churns the shared registry
  # file on every invocation and risks clobbering a concurrent owning command's
  # run-state (the registry write is itself an unlocked read-modify-write). Only
  # owning/mutating commands are tracked as runs. The append-only framework-event
  # audit log below still records every command, read-only included.
  if [[ "$CURRENT_RISK_CLASS" == "read_only" ]]; then
    CURRENT_RUN_STATE_TRACKED=false
    record_framework_event "framework_command_started" "pending" 0 "args=${CURRENT_BUBBLES_ARGS:-}" "$CURRENT_RISK_CLASS" "$(first_tracking_target "${CURRENT_BUBBLES_ARGS:-}")" "$CURRENT_RUN_ID"
    return 0
  fi
  CURRENT_RUN_STATE_TRACKED=true

  ensure_run_state_registry
  reap_abandoned_active_runs
  active_lines="$(run_state_lines activeRuns)"
  new_line="$(build_run_record_line "$CURRENT_RUN_ID" 'active' "$CURRENT_RUN_STARTED_AT" "$CURRENT_RUN_STARTED_AT" '' 'pending' 0 "$(first_tracking_target "${CURRENT_BUBBLES_ARGS:-}")" "$(runtime_attachment_for_session "$CURRENT_SESSION_ID")" "$CURRENT_RUN_POSTURE" "$CURRENT_RISK_CLASS")"
  if [[ -n "$active_lines" ]]; then
    active_lines="$active_lines
$new_line"
  else
    active_lines="$new_line"
  fi
  write_run_state_registry "$active_lines" "$(run_state_lines recentRuns)"
  record_framework_event "framework_command_started" "pending" 0 "args=${CURRENT_BUBBLES_ARGS:-}" "$CURRENT_RISK_CLASS" "$(first_tracking_target "${CURRENT_BUBBLES_ARGS:-}")" "$CURRENT_RUN_ID"
}

trim_recent_run_lines() {
  local recent_lines="$1"
  printf '%s\n' "$recent_lines" | sed '/^$/d' | tail -n 25
}

# Portable ISO-8601 -> epoch. cli.sh does not source guard-lib.sh, so this
# mirrors bubbles_iso_to_epoch's GNU-then-BSD fallback rather than importing it.
run_state_iso_to_epoch() {
  local ts="$1" epoch
  if epoch="$(date -d "$ts" +%s 2>/dev/null)" && [[ -n "$epoch" ]]; then
    printf '%s' "$epoch"; return 0
  fi
  if epoch="$(date -u -j -f "%Y-%m-%dT%H:%M:%SZ" "$ts" +%s 2>/dev/null)" && [[ -n "$epoch" ]]; then
    printf '%s' "$epoch"; return 0
  fi
  return 1
}

# recentRuns is capped at 25; activeRuns had no cap and no reaper, so every run
# whose process died before finish_run_state could fire — an interrupted
# framework-validate, a killed release-check, a crashed doctor — leaked an entry
# that stayed "active" forever. The observed result was 25 entries, the oldest
# four months old, which makes the ledger useless for its one question: what is
# running right now?
#
# Liveness cannot be tested directly because a record carries no pid, so age is
# the signal. An entry older than the threshold is reclassified as abandoned and
# moved to recentRuns, preserving the audit trail rather than deleting it.
#
# FAIL-SAFE: an entry whose startedAt cannot be parsed is KEPT. Discarding a
# record we could not evaluate would be the same class of bug as the leak.
reap_abandoned_active_runs() {
  local threshold_hours="${BUBBLES_RUN_STATE_ABANDON_HOURS:-24}"
  case "$threshold_hours" in
    ''|*[!0-9]*) threshold_hours=24 ;;
  esac
  [[ "$threshold_hours" -gt 0 ]] || return 0

  local active_lines cutoff now kept="" reaped="" line started epoch
  active_lines="$(run_state_lines activeRuns)"
  [[ -n "$active_lines" ]] || return 0

  now="$(date -u +%s)"
  cutoff=$((now - threshold_hours * 3600))

  while IFS= read -r line; do
    [[ -n "$line" ]] || continue
    started="$(field_from_json_line "$line" 'startedAt')"
    if epoch="$(run_state_iso_to_epoch "$started")" && [[ -n "$epoch" ]] && [[ "$epoch" -lt "$cutoff" ]]; then
      reaped="${reaped}$(build_run_record_line \
        "$(field_from_json_line "$line" 'runId')" \
        'completed' \
        "$started" \
        "$(current_timestamp)" \
        "$(current_timestamp)" \
        'abandoned' \
        0 \
        "$(field_from_json_line "$line" 'target')" \
        "$(field_from_json_line "$line" 'runtimeAttachment')" \
        "$(field_from_json_line "$line" 'posture')" \
        "$(field_from_json_line "$line" 'riskClass')")
"
    else
      kept="${kept}${line}
"
    fi
  done <<< "$active_lines"

  [[ -n "$reaped" ]] || return 0

  local recent_lines
  recent_lines="$(run_state_lines recentRuns)"
  write_run_state_registry \
    "$(printf '%s' "$kept" | sed '/^$/d')" \
    "$(trim_recent_run_lines "$(printf '%s%s' "${recent_lines:+$recent_lines
}" "$reaped")")"
}

complete_cli_run_state() {
  local result="$1"
  local duration_ms="$2"
  local target runtime_attachment active_lines recent_lines line updated_recent completed_line

  [[ -n "${CURRENT_RUN_ID:-}" ]] || return 0

  # Read-only commands never opened a run-state record (see begin_cli_run_state);
  # do not create one on completion either, so pure observation leaves run-state
  # untouched end to end.
  [[ "${CURRENT_RUN_STATE_TRACKED:-true}" == true ]] || return 0

  ensure_run_state_registry
  target="$(first_tracking_target "${CURRENT_BUBBLES_ARGS:-}")"
  runtime_attachment="$(runtime_attachment_for_session "${CURRENT_SESSION_ID:-unknown}")"

  active_lines=''
  while IFS= read -r line; do
    [[ -n "$line" ]] || continue
    if [[ "$(field_from_json_line "$line" 'runId')" == "$CURRENT_RUN_ID" ]]; then
      continue
    fi
    if [[ -z "$active_lines" ]]; then
      active_lines="$line"
    else
      active_lines="$active_lines
$line"
    fi
  done <<< "$(run_state_lines activeRuns)"

  completed_line="$(build_run_record_line "$CURRENT_RUN_ID" 'completed' "${CURRENT_RUN_STARTED_AT:-$(current_timestamp)}" "$(current_timestamp)" "$(current_timestamp)" "$result" "$duration_ms" "$target" "$runtime_attachment" "${CURRENT_RUN_POSTURE:-fresh}" "${CURRENT_RISK_CLASS:-read_only}")"
  recent_lines="$(run_state_lines recentRuns)"
  if [[ -n "$recent_lines" ]]; then
    updated_recent="$recent_lines
$completed_line"
  else
    updated_recent="$completed_line"
  fi

  write_run_state_registry "$active_lines" "$(trim_recent_run_lines "$updated_recent")"
}

slugify() {
  printf '%s' "$1" \
    | tr '[:upper:]' '[:lower:]' \
    | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//; s/-{2,}/-/g'
}

activity_tracking_enabled() {
  [[ "${CFG_METRICS_ENABLED:-false}" == "true" && "${CFG_ACTIVITY_TRACKING_ENABLED:-false}" == "true" ]]
}

current_epoch_ms() {
  # GNU date gives ms via %3N; BSD/macOS date lacks %N and emits a literal "N",
  # which breaks downstream integer arithmetic — fall back to second resolution.
  local ms
  ms="$(date +%s%3N 2>/dev/null)"
  if [[ "$ms" =~ ^[0-9]+$ ]]; then
    printf '%s\n' "$ms"
  else
    printf '%s\n' "$(( $(date +%s) * 1000 ))"
  fi
}

record_metric_event() {
  local event_type="$1"
  local result="$2"
  local duration_ms="$3"
  local details="$4"

  if [[ "${CFG_METRICS_ENABLED:-false}" != "true" ]]; then
    return 0
  fi

  append_jsonl "$CONTROL_PLANE_METRICS_FILE" "{\"type\":\"$(json_escape "$event_type")\",\"timestamp\":\"$(current_timestamp)\",\"command\":\"$(json_escape "${CURRENT_BUBBLES_COMMAND:-unknown}")\",\"result\":\"$(json_escape "$result")\",\"durationMs\":${duration_ms},\"details\":\"$(json_escape "$details")\"}"
}

record_observation() {
  local observation_type="$1"
  local value="$2"
  local source="$3"
  local confidence="$4"

  append_jsonl "$CONTROL_PLANE_OBSERVATIONS_FILE" "{\"timestamp\":\"$(current_timestamp)\",\"type\":\"$(json_escape "$observation_type")\",\"value\":\"$(json_escape "$value")\",\"source\":\"$(json_escape "$source")\",\"confidence\":\"$(json_escape "$confidence")\"}"
}

record_activity_event() {
  local command_name="$1"
  local result="$2"
  local duration_ms="$3"
  local target="$4"
  local detail_args="$5"

  if ! activity_tracking_enabled; then
    return 0
  fi

  append_jsonl "$CONTROL_PLANE_ACTIVITY_FILE" "{\"timestamp\":\"$(current_timestamp)\",\"command\":\"$(json_escape "$command_name")\",\"phase\":\"$(json_escape "$command_name")\",\"result\":\"$(json_escape "$result")\",\"durationMs\":${duration_ms},\"target\":\"$(json_escape "$target")\",\"args\":\"$(json_escape "$detail_args")\"}"
}

first_tracking_target() {
  local raw_args="${1:-}"
  local first_word

  if [[ -z "$raw_args" ]]; then
    printf '%s' 'global'
    return 0
  fi

  first_word="${raw_args%% *}"

  case "$first_word" in
    --*) printf '%s' 'global' ;;
    *) printf '%s' "$first_word" ;;
  esac
}

record_cli_completion() {
  local exit_code="$1"
  local end_ms duration_ms result target

  if [[ "${CLI_RECORDING_ACTIVE:-false}" != "true" ]]; then
    return 0
  fi

  end_ms="$(current_epoch_ms)"
  duration_ms=0
  if [[ -n "${COMMAND_START_MS:-}" ]]; then
    duration_ms=$((end_ms - COMMAND_START_MS))
  fi

  if [[ "$exit_code" -eq 0 ]]; then
    result="success"
  else
    result="fail"
  fi

  if [[ -n "${CURRENT_BUBBLES_COMMAND:-}" ]]; then
    load_control_plane_config
    target="$(first_tracking_target "${CURRENT_BUBBLES_ARGS:-}")"
    record_metric_event "cli_command" "$result" "$duration_ms" "args=${CURRENT_BUBBLES_ARGS:-}"
    record_activity_event "$CURRENT_BUBBLES_COMMAND" "$result" "$duration_ms" "$target" "${CURRENT_BUBBLES_ARGS:-}"
    record_framework_event "framework_command_completed" "$result" "$duration_ms" "args=${CURRENT_BUBBLES_ARGS:-}" "${CURRENT_RISK_CLASS:-read_only}" "$target" "${CURRENT_RUN_ID:-unknown}"
    complete_cli_run_state "$result" "$duration_ms"
  fi
}

config_string_value() {
  local section="$1"
  local key="$2"
  local default_value="$3"
  local file="$4"
  local value

  value="$({
    grep -A8 "\"$section\"" "$file" 2>/dev/null \
      | grep -m1 "\"$key\"" \
      | sed -E 's/.*:[[:space:]]*"([^"]+)".*/\1/'
  } || true)"

  if [[ -n "$value" ]]; then
    printf '%s' "$value"
  else
    printf '%s' "$default_value"
  fi
}

config_bool_value() {
  local section="$1"
  local key="$2"
  local default_value="$3"
  local file="$4"
  local value

  value="$({
    grep -A8 "\"$section\"" "$file" 2>/dev/null \
      | grep -m1 "\"$key\"" \
      | sed -E 's/.*:[[:space:]]*(true|false).*/\1/'
  } || true)"

  if [[ "$value" == "true" || "$value" == "false" ]]; then
    printf '%s' "$value"
  else
    printf '%s' "$default_value"
  fi
}

config_metrics_enabled_value() {
  local file="$1"
  local legacy_value
  local value

  legacy_value="$({
    grep -m1 -E '"metrics"[[:space:]]*:[[:space:]]*(true|false)' "$file" 2>/dev/null \
      | sed -E 's/.*:[[:space:]]*(true|false).*/\1/'
  } || true)"
  if [[ "$legacy_value" == "true" || "$legacy_value" == "false" ]]; then
    printf '%s' "$legacy_value"
    return 0
  fi

  value="$({
    grep -A3 '"metrics"' "$file" 2>/dev/null \
      | grep -m1 '"enabled"' \
      | sed -E 's/.*:[[:space:]]*(true|false).*/\1/'
  } || true)"
  if [[ "$value" == "true" || "$value" == "false" ]]; then
    printf '%s' "$value"
  else
    printf '%s' 'false'
  fi
}

config_activity_tracking_enabled_value() {
  local file="$1"
  local value

  value="$({
    grep -A4 '"metrics"' "$file" 2>/dev/null \
      | grep -m1 '"activityTrackingEnabled"' \
      | sed -E 's/.*:[[:space:]]*(true|false).*/\1/'
  } || true)"

  if [[ "$value" == "true" || "$value" == "false" ]]; then
    printf '%s' "$value"
  else
    printf '%s' 'false'
  fi
}

config_number_value() {
  local section="$1"
  local key="$2"
  local default_value="$3"
  local file="$4"
  local value

  value="$({
    grep -A8 "\"$section\"" "$file" 2>/dev/null \
      | grep -m1 "\"$key\"" \
      | sed -E 's/.*:[[:space:]]*([0-9]+).*/\1/'
  } || true)"

  if [[ "$value" =~ ^[0-9]+$ ]]; then
    printf '%s' "$value"
  else
    printf '%s' "$default_value"
  fi
}

load_control_plane_config() {
  ensure_control_plane_config

  CFG_ADOPTION_PROFILE="$(active_adoption_profile)"
  [[ -n "$CFG_ADOPTION_PROFILE" ]] || CFG_ADOPTION_PROFILE='delivery'
  CFG_GRILL_MODE="$(config_string_value grill mode off "$CONTROL_PLANE_CONFIG")"
  CFG_GRILL_SOURCE="$(config_string_value grill source repo-default "$CONTROL_PLANE_CONFIG")"
  CFG_TDD_MODE="$(config_string_value tdd mode scenario-first "$CONTROL_PLANE_CONFIG")"
  CFG_TDD_SOURCE="$(config_string_value tdd source repo-default "$CONTROL_PLANE_CONFIG")"
  CFG_AUTOCOMMIT_MODE="$(config_string_value autoCommit mode off "$CONTROL_PLANE_CONFIG")"
  CFG_AUTOCOMMIT_SOURCE="$(config_string_value autoCommit source repo-default "$CONTROL_PLANE_CONFIG")"
  CFG_LOCKDOWN_DEFAULT="$(config_bool_value lockdown default false "$CONTROL_PLANE_CONFIG")"
  CFG_LOCKDOWN_REQUIRE_GRILL="$(config_bool_value lockdown requireGrillForInvalidation true "$CONTROL_PLANE_CONFIG")"
  CFG_LOCKDOWN_SOURCE="$(config_string_value lockdown source repo-default "$CONTROL_PLANE_CONFIG")"
  CFG_REGRESSION_IMMUTABILITY="$(config_string_value regression immutability protected-scenarios "$CONTROL_PLANE_CONFIG")"
  CFG_REGRESSION_SOURCE="$(config_string_value regression source repo-default "$CONTROL_PLANE_CONFIG")"
  CFG_VALIDATION_CERT_REQUIRED="$(config_bool_value validation certificationRequired true "$CONTROL_PLANE_CONFIG")"
  CFG_VALIDATION_SOURCE="$(config_string_value validation source repo-default "$CONTROL_PLANE_CONFIG")"
  CFG_RUNTIME_LEASE_TTL_MINUTES="$(config_number_value runtime leaseTtlMinutes 20 "$CONTROL_PLANE_CONFIG")"
  CFG_RUNTIME_STALE_AFTER_MINUTES="$(config_number_value runtime staleAfterMinutes 60 "$CONTROL_PLANE_CONFIG")"
  CFG_RUNTIME_REUSE_POLICY="$(config_string_value runtime reusePolicy fingerprint-match-only "$CONTROL_PLANE_CONFIG")"
  CFG_RUNTIME_SOURCE="$(config_string_value runtime source repo-default "$CONTROL_PLANE_CONFIG")"
  CFG_METRICS_ENABLED="$(config_metrics_enabled_value "$CONTROL_PLANE_CONFIG")"
  CFG_ACTIVITY_TRACKING_ENABLED="$(config_activity_tracking_enabled_value "$CONTROL_PLANE_CONFIG")"
}

save_control_plane_config() {
  local tmp_file="$CONTROL_PLANE_CONFIG.tmp"

  mkdir -p "$(dirname "$CONTROL_PLANE_CONFIG")" "$CONTROL_PLANE_METRICS_DIR"
  cat > "$tmp_file" << EOF
{
  "version": 2,
  "adoptionProfile": "$CFG_ADOPTION_PROFILE",
  "defaults": {
    "grill": {
      "mode": "$CFG_GRILL_MODE",
      "source": "$CFG_GRILL_SOURCE"
    },
    "tdd": {
      "mode": "$CFG_TDD_MODE",
      "defaultForModes": ["bugfix-fastlane", "chaos-hardening"],
      "source": "$CFG_TDD_SOURCE"
    },
    "autoCommit": {
      "mode": "$CFG_AUTOCOMMIT_MODE",
      "source": "$CFG_AUTOCOMMIT_SOURCE"
    },
    "lockdown": {
      "default": $CFG_LOCKDOWN_DEFAULT,
      "requireGrillForInvalidation": $CFG_LOCKDOWN_REQUIRE_GRILL,
      "source": "$CFG_LOCKDOWN_SOURCE"
    },
    "regression": {
      "immutability": "$CFG_REGRESSION_IMMUTABILITY",
      "source": "$CFG_REGRESSION_SOURCE"
    },
    "validation": {
      "certificationRequired": $CFG_VALIDATION_CERT_REQUIRED,
      "source": "$CFG_VALIDATION_SOURCE"
    },
    "runtime": {
      "leaseTtlMinutes": $CFG_RUNTIME_LEASE_TTL_MINUTES,
      "staleAfterMinutes": $CFG_RUNTIME_STALE_AFTER_MINUTES,
      "reusePolicy": "$CFG_RUNTIME_REUSE_POLICY",
      "source": "$CFG_RUNTIME_SOURCE"
    }
  },
  "modeOverrides": {
    "bugfix-fastlane": {
      "tdd": {
        "mode": "scenario-first",
        "source": "workflow-forced"
      }
    },
    "chaos-hardening": {
      "tdd": {
        "mode": "scenario-first",
        "source": "workflow-forced"
      }
    }
  },
  "metrics": {
    "enabled": $CFG_METRICS_ENABLED,
    "activityTrackingEnabled": $CFG_ACTIVITY_TRACKING_ENABLED
  }
}
EOF
  # Fold the CLI-owned keys into the existing document so operator and framework
  # keys this template does not name survive the write (IMP-044 SCOPE-3).
  if [[ -f "$CONTROL_PLANE_CONFIG" ]]; then
    local merge_rc=0
    bubbles_merge_control_plane_config "$tmp_file" "$CONTROL_PLANE_CONFIG" || merge_rc=$?
    if [[ "$merge_rc" -ne 0 ]]; then
      rm -f "$tmp_file"
      return "$merge_rc"
    fi
  fi
  mv "$tmp_file" "$CONTROL_PLANE_CONFIG"
}

# IMP-044 SCOPE-3 (REG-15). The writer above renders a FIXED template, so any key
# it does not know about is destroyed the next time any `config` subcommand runs.
# That silently deletes operator settings and framework blocks alike -- including
# `experienceRecall`, which IMP-043 SCOPE-5 asks operators to add.
#
# A policy writer must preserve what it does not understand. This merges the
# CLI-owned keys into the EXISTING document instead of replacing it.
#
# python3 rather than jq: cli.sh records at two places that its JSON handling is
# deliberately jq-free, and `lessons add` already requires python3 on a mutating
# path, so this adds no new dependency. Absence is a loud refusal, never a silent
# template rewrite -- overwriting an operator's config because a dependency is
# missing is the exact failure this function exists to prevent.
bubbles_merge_control_plane_config() {
  local rendered="$1" target="$2"
  [[ -f "$target" ]] || return 1
  if ! command -v python3 >/dev/null 2>&1; then
    echo "cli: python3 is required to update $target without discarding unknown keys." >&2
    echo "cli: refusing to rewrite the file from a template. Install python3 and retry." >&2
    return 2
  fi
  RENDERED="$rendered" TARGET="$target" python3 - <<'PY'
import json, os, sys

rendered_path = os.environ['RENDERED']
target_path = os.environ['TARGET']

with open(rendered_path) as fh:
    owned = json.load(fh)
try:
    with open(target_path) as fh:
        existing = json.load(fh)
except (OSError, json.JSONDecodeError):
    # An unreadable or malformed existing file has no keys worth preserving;
    # the rendered document is then the whole truth.
    existing = {}

def merge(base, overlay):
    for key, value in overlay.items():
        if isinstance(value, dict) and isinstance(base.get(key), dict):
            merge(base[key], value)
        else:
            base[key] = value
    return base

merged = merge(existing, owned)
with open(rendered_path, 'w') as fh:
    json.dump(merged, fh, indent=2)
    fh.write('\n')
PY
}

default_value_for_policy_path() {
  local path="$1"

  case "$path" in
    grill.mode) printf '%s' 'off' ;;
    grill.source) printf '%s' 'repo-default' ;;
    tdd.mode) printf '%s' 'scenario-first' ;;
    tdd.source) printf '%s' 'repo-default' ;;
    autoCommit.mode) printf '%s' 'off' ;;
    autoCommit.source) printf '%s' 'repo-default' ;;
    lockdown.default) printf '%s' 'false' ;;
    lockdown.requireGrillForInvalidation) printf '%s' 'true' ;;
    lockdown.source) printf '%s' 'repo-default' ;;
    regression.immutability) printf '%s' 'protected-scenarios' ;;
    regression.source) printf '%s' 'repo-default' ;;
    validation.certificationRequired) printf '%s' 'true' ;;
    validation.source) printf '%s' 'repo-default' ;;
    runtime.leaseTtlMinutes) printf '%s' '20' ;;
    runtime.staleAfterMinutes) printf '%s' '60' ;;
    runtime.reusePolicy) printf '%s' 'fingerprint-match-only' ;;
    runtime.source) printf '%s' 'repo-default' ;;
    metrics.enabled) printf '%s' 'false' ;;
    metrics.activityTrackingEnabled) printf '%s' 'false' ;;
    bugfix-fastlane.tdd.mode|chaos-hardening.tdd.mode) printf '%s' 'scenario-first' ;;
    bugfix-fastlane.tdd.source|chaos-hardening.tdd.source) printf '%s' 'workflow-forced' ;;
    *) return 1 ;;
  esac
}

read_control_plane_setting() {
  local path="$1"

  case "$path" in
    grill.mode) printf '%s' "$CFG_GRILL_MODE" ;;
    grill.source) printf '%s' "$CFG_GRILL_SOURCE" ;;
    tdd.mode) printf '%s' "$CFG_TDD_MODE" ;;
    tdd.source) printf '%s' "$CFG_TDD_SOURCE" ;;
    autoCommit.mode) printf '%s' "$CFG_AUTOCOMMIT_MODE" ;;
    autoCommit.source) printf '%s' "$CFG_AUTOCOMMIT_SOURCE" ;;
    lockdown.default) printf '%s' "$CFG_LOCKDOWN_DEFAULT" ;;
    lockdown.requireGrillForInvalidation) printf '%s' "$CFG_LOCKDOWN_REQUIRE_GRILL" ;;
    lockdown.source) printf '%s' "$CFG_LOCKDOWN_SOURCE" ;;
    regression.immutability) printf '%s' "$CFG_REGRESSION_IMMUTABILITY" ;;
    regression.source) printf '%s' "$CFG_REGRESSION_SOURCE" ;;
    validation.certificationRequired) printf '%s' "$CFG_VALIDATION_CERT_REQUIRED" ;;
    validation.source) printf '%s' "$CFG_VALIDATION_SOURCE" ;;
    runtime.leaseTtlMinutes) printf '%s' "$CFG_RUNTIME_LEASE_TTL_MINUTES" ;;
    runtime.staleAfterMinutes) printf '%s' "$CFG_RUNTIME_STALE_AFTER_MINUTES" ;;
    runtime.reusePolicy) printf '%s' "$CFG_RUNTIME_REUSE_POLICY" ;;
    runtime.source) printf '%s' "$CFG_RUNTIME_SOURCE" ;;
    metrics.enabled) printf '%s' "$CFG_METRICS_ENABLED" ;;
    metrics.activityTrackingEnabled) printf '%s' "$CFG_ACTIVITY_TRACKING_ENABLED" ;;
    bugfix-fastlane.tdd.mode|chaos-hardening.tdd.mode) printf '%s' 'scenario-first' ;;
    bugfix-fastlane.tdd.source|chaos-hardening.tdd.source) printf '%s' 'workflow-forced' ;;
    *) return 1 ;;
  esac
}

validate_policy_source() {
  local source="$1"
  case "$source" in
    user-request|repo-default|workflow-forced|spec-lockdown) return 0 ;;
    *) die "Invalid policy source: $source. Allowed: user-request, repo-default, workflow-forced, spec-lockdown" ;;
  esac
}

validate_boolean_literal() {
  local value="$1"
  case "$value" in
    true|false) return 0 ;;
    *) die "Invalid boolean value: $value. Use true or false." ;;
  esac
}

validate_policy_value() {
  local path="$1"
  local value="$2"

  case "$path" in
    grill.mode)
      case "$value" in
        off|on-demand|required-on-ambiguity|required-for-lockdown) ;;
        *) die "Invalid grill.mode: $value" ;;
      esac
      ;;
    tdd.mode)
      case "$value" in
        scenario-first|off) ;;
        *) die "Invalid tdd.mode: $value" ;;
      esac
      ;;
    autoCommit.mode)
      case "$value" in
        off|scope|dod) ;;
        *) die "Invalid autoCommit.mode: $value" ;;
      esac
      ;;
    lockdown.default|lockdown.requireGrillForInvalidation|validation.certificationRequired|metrics.enabled|metrics.activityTrackingEnabled)
      validate_boolean_literal "$value"
      ;;
    runtime.leaseTtlMinutes|runtime.staleAfterMinutes)
      [[ "$value" =~ ^[0-9]+$ ]] || die "Invalid numeric value for $path: $value"
      ;;
    regression.immutability)
      case "$value" in
        protected-scenarios|mutable-by-spec-change) ;;
        *) die "Invalid regression.immutability: $value" ;;
      esac
      ;;
    runtime.reusePolicy)
      case "$value" in
        fingerprint-match-only|always-isolate) ;;
        *) die "Invalid runtime.reusePolicy: $value" ;;
      esac
      ;;
    grill.source|tdd.source|autoCommit.source|lockdown.source|regression.source|validation.source|runtime.source)
      validate_policy_source "$value"
      ;;
    bugfix-fastlane.tdd.mode|chaos-hardening.tdd.mode|bugfix-fastlane.tdd.source|chaos-hardening.tdd.source)
      die "Mode overrides are workflow-forced and read-only: $path"
      ;;
    *)
      die "Unknown policy path: $path"
      ;;
  esac
}

write_control_plane_setting() {
  local path="$1"
  local value="$2"

  case "$path" in
    grill.mode) CFG_GRILL_MODE="$value" ;;
    grill.source) CFG_GRILL_SOURCE="$value" ;;
    tdd.mode) CFG_TDD_MODE="$value" ;;
    tdd.source) CFG_TDD_SOURCE="$value" ;;
    autoCommit.mode) CFG_AUTOCOMMIT_MODE="$value" ;;
    autoCommit.source) CFG_AUTOCOMMIT_SOURCE="$value" ;;
    lockdown.default) CFG_LOCKDOWN_DEFAULT="$value" ;;
    lockdown.requireGrillForInvalidation) CFG_LOCKDOWN_REQUIRE_GRILL="$value" ;;
    lockdown.source) CFG_LOCKDOWN_SOURCE="$value" ;;
    regression.immutability) CFG_REGRESSION_IMMUTABILITY="$value" ;;
    regression.source) CFG_REGRESSION_SOURCE="$value" ;;
    validation.certificationRequired) CFG_VALIDATION_CERT_REQUIRED="$value" ;;
    validation.source) CFG_VALIDATION_SOURCE="$value" ;;
    runtime.leaseTtlMinutes) CFG_RUNTIME_LEASE_TTL_MINUTES="$value" ;;
    runtime.staleAfterMinutes) CFG_RUNTIME_STALE_AFTER_MINUTES="$value" ;;
    runtime.reusePolicy) CFG_RUNTIME_REUSE_POLICY="$value" ;;
    runtime.source) CFG_RUNTIME_SOURCE="$value" ;;
    metrics.enabled) CFG_METRICS_ENABLED="$value" ;;
    metrics.activityTrackingEnabled) CFG_ACTIVITY_TRACKING_ENABLED="$value" ;;
    *) die "Unknown policy path: $path" ;;
  esac
}

# Classify a spec as business or infra by reading spec.md title/first lines
classify_spec() {
  local spec_dir="$1"
  local spec_file="$spec_dir/spec.md"
  if [[ ! -f "$spec_file" ]]; then echo "unknown"; return; fi

  local header
  header="$(head -15 "$spec_file" | tr '[:upper:]' '[:lower:]')"

  # Infrastructure keywords
  if echo "$header" | grep -qE 'docker|deploy|ci.?cd|monitoring|observability|migration.?tool|platform.?setup|config.?management|devops|infra|kubernetes|helm|terraform|github.?action|pipeline|setup|tooling|framework'; then
    echo "infra"
  else
    echo "business"
  fi
}

# ── Commands ────────────────────────────────────────────────────────

cmd_help() {
  cat << 'HELPEOF'
Usage: bubbles <command> [args...]

Commands:
  status                        Show all specs with status, mode, scope counts
  specs [--range M-N] [--cat X] List/filter specs
  blocked                       Show only blocked specs with reasons
  dod <spec>                    Show unchecked DoD items for a spec
  policy <subcommand>           Manage control-plane defaults (status|get|set|reset)
  runtime <subcommand>          Manage runtime leases and coordination
  research <subcommand>         Run the optional research runtime (status|capabilities|schema|validate-question|plan|run|resume|inspect|validate|publish|bridge|cancel|adapter-disabled|adapter-local-command)
  admission <subcommand>        Use optional reference admission surfaces (adapter|usage|evaluate|issue-permit|record-usage|record-intent|record-fact|consume-permit|budget|epoch|corpus)
  session                       Show current session state
  lint <spec>                   Run artifact lint on a spec
  agnosticity [--staged]        Check portable Bubbles surfaces for drift
  guard <spec>                  Run state transition guard on a spec
  guard-selftest                Run the transition guard selftest suite
  runtime-selftest              Run the runtime lease selftest suite
  repository-binding-selftest [--suite=foundation|all]
                                Run focused or aggregate repository-binding selftests
  finding-closure-selftest      Run the finding-set closure selftest suite
  workflow-selftest             Run workflow command-surface smoke checks
  scan <spec>                   Run implementation reality scan on a spec
  regression-quality [args...]  Run bailout/adversarial regression quality scan on test files or dirs
  docs-registry [mode]          Show framework-default or effective managed-doc registry
  release-train-backfill [repo] Advisory: propose releaseTrain for specs missing one (never mutates)
  work-tracker-project --feature-dir <dir>
                                Project a feature's state.json into a provider-neutral work item
  framework-write-guard         Check downstream framework-managed files against install provenance
  mcp <subcommand>              Apply operator-declared MCP tool grants (sync)
  interop <subcommand>          Detect, import, apply, and inspect project-owned interop packets
  framework-validate            Run framework self-validation across core guard and selftest surfaces
  eval <run|score> [args...]    Score output quality against the golden-task corpus
  release-check                 Run source-repo release hygiene checks
  framework-events [options]    Show typed framework event history
  run-state [options]           Show active and recent workflow run-state records
  repo-readiness [path] [--profile PROFILE]
                                Run advisory repo-readiness checks
  framework-proposal <slug>     Scaffold a project-owned upstream Bubbles change proposal
  audit-done [--changed|--recertify-all]
                              Audit done specs using advisory/changed/recertification profiles
  dag <spec>                    Show scope dependency graph (Mermaid)
  doctor [--heal]               Check project health, optionally auto-fix
  hooks <subcommand>            Manage git hooks (catalog|list|install|add|remove|run|status)
  project [gates <subcmd>]      Manage project extensions (bubbles-project.yaml)
  metrics <subcommand>          Manage metrics (enable|disable|activity-enable|activity-disable|status|summary|gates|agents)
  lessons [add|--all|compact]   Record, view, or compact lessons-learned memory
  recall <subcommand>           Experience recall (search|read|status|freshness|sync|delete|admit|lifecycle|export)
                                Freshness exits: 0 fresh, 3 stale, 4 unknown, 5 disabled
                                Curation exits: 2 usage, 5 disabled, 6 lifecycle or export refusal
  skill-proposals [subcommand]  Show or dismiss generated skill proposals
  profile [subcommand]          Show, list, or change adoption profiles plus developer observations
  upgrade [version] [--dry-run] Upgrade Bubbles to latest or specific version
  lint-budget                   Measure instruction density in agent prompts
  sunnyvale <alias>             Resolve a Sunnyvale alias
  aliases                       List all Sunnyvale aliases
  trajectory [options]          Print human-readable trajectory report from
                                session, lessons, and per-spec state
  open-work [--format json]     What is still open in this repository, with the
                                next owner and next action for each item
                                (--lint exits 1 on a defective register row)
  closeout [--apply]            Session-boundary reconciliation: hygiene, a
                                disposition per branch and stash, unrecorded
                                residue, and the exact commands. Report-only by
                                default; --apply is the ONLY execution mechanism
  help                          Show this help message
HELPEOF
}

cmd_status() {
  bash "$SCRIPT_DIR/spec-dashboard.sh" "$SPECS_DIR"
  if [[ -x "$SCRIPT_DIR/runtime-leases.sh" ]]; then
    bash "$SCRIPT_DIR/runtime-leases.sh" summary || true
    echo ""
  fi
}

cmd_specs() {
  local range_start="" range_end="" category="all"

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --range)
        shift
        if [[ "$1" =~ ^([0-9]+)-([0-9]+)$ ]]; then
          range_start="${BASH_REMATCH[1]}"
          range_end="${BASH_REMATCH[2]}"
        else
          die "Invalid range format. Use: --range 4-49"
        fi
        ;;
      --cat|--category)
        shift
        category="$1"
        if [[ "$category" != "business" && "$category" != "infra" && "$category" != "all" ]]; then
          die "Invalid category. Use: business, infra, or all"
        fi
        ;;
      *) die "Unknown option: $1" ;;
    esac
    shift
  done

  printf "\n${BLUE}═══════════════════════════════════════════════════════════════════════════${NC}\n"
  printf "${BLUE}  Bubbles Spec Inventory${NC}"
  [[ "$category" != "all" ]] && printf " ${DIM}(filter: %s)${NC}" "$category"
  [[ -n "$range_start" ]] && printf " ${DIM}(range: %03d-%03d)${NC}" "$range_start" "$range_end"
  printf "\n${BLUE}═══════════════════════════════════════════════════════════════════════════${NC}\n\n"

  printf "%-6s %-38s %-14s %-10s\n" "ID" "NAME" "STATUS" "CATEGORY"
  printf "%-6s %-38s %-14s %-10s\n" "──" "────" "──────" "────────"

  local count=0
  local shown=0

  for spec_dir in $(find "$SPECS_DIR" -maxdepth 1 -mindepth 1 -type d | sort); do
    local name
    name="$(basename "$spec_dir")"

    # Extract numeric ID
    local num_str="${name%%-*}"
    if [[ ! "$num_str" =~ ^[0-9]+$ ]]; then continue; fi
    local num=$((10#$num_str))

    # Range filter
    if [[ -n "$range_start" ]]; then
      if (( num < 10#$range_start || num > 10#$range_end )); then continue; fi
    fi

    # Category filter
    local cat
    cat="$(classify_spec "$spec_dir")"
    if [[ "$category" != "all" && "$cat" != "$category" ]]; then continue; fi

    # Status
    local status="-"
    if [[ -f "$spec_dir/state.json" ]]; then
      status="$(json_field "$spec_dir/state.json" "status")"
      [[ -z "$status" ]] && status="-"
    fi

    # Color status
    local status_display
    case "$status" in
      done) status_display="${GREEN}done${NC}" ;;
      in_progress) status_display="${YELLOW}in_progress${NC}" ;;
      blocked) status_display="${RED}blocked${NC}" ;;
      *) status_display="$status" ;;
    esac

    # Color category
    local cat_display
    case "$cat" in
      business) cat_display="${CYAN}business${NC}" ;;
      infra) cat_display="${DIM}infra${NC}" ;;
      *) cat_display="$cat" ;;
    esac

    printf "%-6s %-38s %-14b %-10b\n" "$num_str" "${name#*-}" "$status_display" "$cat_display"
    ((shown++))
    ((count++))
  done

  printf "\n${DIM}Showing %d specs${NC}\n\n" "$shown"
}

cmd_blocked() {
  printf "\n${RED}${BOLD}Blocked Specs${NC}\n"
  printf "%-40s %-60s\n" "SPEC" "REASON"
  printf "%-40s %-60s\n" "────" "──────"

  local found=0

  for state_file in $(find "$SPECS_DIR" -maxdepth 2 -name "state.json" -not -path "*/bugs/*" | sort); do
    local status
    status="$(json_field "$state_file" "status")"
    if [[ "$status" != "blocked" ]]; then continue; fi

    local spec_dir spec_name
    spec_dir="$(dirname "$state_file")"
    spec_name="$(basename "$spec_dir")"

    # Try to extract block reason from failures array or blockedReason field
    local reason
    reason="$(json_field "$state_file" "blockedReason")"
    if [[ -z "$reason" ]]; then
      reason="$(grep -oE '"reason"[[:space:]]*:[[:space:]]*"[^"]+"' "$state_file" 2>/dev/null | tail -1 | sed -E 's/.*"([^"]+)"$/\1/' || echo "-")"
    fi

    # Truncate reason
    if [[ ${#reason} -gt 58 ]]; then
      reason="${reason:0:55}..."
    fi

    printf "%-40s %-60s\n" "$spec_name" "$reason"
    ((found++))
  done

  if [[ "$found" -eq 0 ]]; then
    printf "${GREEN}  No blocked specs!${NC}\n"
  fi
  echo
}

cmd_dod() {
  [[ $# -lt 1 ]] && die "Usage: bubbles dod <spec>"

  local spec_dir
  spec_dir="$(resolve_spec "$1")"
  local spec_name
  spec_name="$(basename "$spec_dir")"

  printf "\n${BOLD}Unchecked DoD items for ${CYAN}%s${NC}\n\n" "$spec_name"

  local found_unchecked=0

  # Check scopes.md
  if [[ -f "$spec_dir/scopes.md" ]]; then
    local unchecked
    unchecked="$(grep -n '^\- \[ \]' "$spec_dir/scopes.md" 2>/dev/null || true)"
    if [[ -n "$unchecked" ]]; then
      printf "${DIM}From scopes.md:${NC}\n"
      echo "$unchecked" | while IFS= read -r line; do
        local linenum="${line%%:*}"
        local content="${line#*:}"
        printf "  ${YELLOW}L%-4s${NC} %s\n" "$linenum" "$content"
      done
      found_unchecked=1
    fi
  fi

  # Check per-scope directories
  if [[ -d "$spec_dir/scopes" ]]; then
    for scope_file in $(find "$spec_dir/scopes" -name "scope.md" | sort); do
      local scope_rel="${scope_file#$spec_dir/}"
      local unchecked
      unchecked="$(grep -n '^\- \[ \]' "$scope_file" 2>/dev/null || true)"
      if [[ -n "$unchecked" ]]; then
        printf "${DIM}From %s:${NC}\n" "$scope_rel"
        echo "$unchecked" | while IFS= read -r line; do
          local linenum="${line%%:*}"
          local content="${line#*:}"
          printf "  ${YELLOW}L%-4s${NC} %s\n" "$linenum" "$content"
        done
        found_unchecked=1
      fi
    done
  fi

  # Check bug scopes
  if [[ -d "$spec_dir/bugs" ]]; then
    for bug_scope in $(find "$spec_dir/bugs" -name "scopes.md" | sort); do
      local bug_rel="${bug_scope#$spec_dir/}"
      local unchecked
      unchecked="$(grep -n '^\- \[ \]' "$bug_scope" 2>/dev/null || true)"
      if [[ -n "$unchecked" ]]; then
        printf "${DIM}From %s:${NC}\n" "$bug_rel"
        echo "$unchecked" | while IFS= read -r line; do
          local linenum="${line%%:*}"
          local content="${line#*:}"
          printf "  ${YELLOW}L%-4s${NC} %s\n" "$linenum" "$content"
        done
        found_unchecked=1
      fi
    done
  fi

  if [[ "$found_unchecked" -eq 0 ]]; then
    printf "${GREEN}  All DoD items are checked!${NC}\n"
  fi

  # Summary counts
  local total checked unchecked_count
  total=0; checked=0; unchecked_count=0
  for f in $(find "$spec_dir" -name "scopes.md" -o -name "scope.md" | grep -v node_modules); do
    local t c u
    t="$(grep -c '^\- \[' "$f" 2>/dev/null || true)"
    c="$(grep -c '^\- \[x\]' "$f" 2>/dev/null || true)"
    u="$(grep -c '^\- \[ \]' "$f" 2>/dev/null || true)"
    t="${t:-0}"
    c="${c:-0}"
    u="${u:-0}"
    total=$((total + t))
    checked=$((checked + c))
    unchecked_count=$((unchecked_count + u))
  done

  printf "\n${DIM}Total: %d items | ${GREEN}%d checked${NC}${DIM} | ${YELLOW}%d unchecked${NC}\n\n" "$total" "$checked" "$unchecked_count"
}

cmd_session() {
  if [[ ! -f "$SESSION_FILE" ]]; then
    printf "${DIM}No active session found at %s${NC}\n" "$SESSION_FILE"
    return 0
  fi

  printf "\n${BLUE}${BOLD}Bubbles Session State${NC}\n"
  printf "${BLUE}───────────────────────────────────────${NC}\n"

  local session_id agent feature status phase last_updated
  session_id="$(json_field "$SESSION_FILE" "sessionId")"
  agent="$(json_field "$SESSION_FILE" "agent")"
  feature="$(json_field "$SESSION_FILE" "featureDir")"
  status="$(json_field "$SESSION_FILE" "status")"
  phase="$(json_field "$SESSION_FILE" "currentPhase")"
  last_updated="$(json_field "$SESSION_FILE" "lastUpdatedAt")"

  # Color status
  local status_display
  case "$status" in
    done) status_display="${GREEN}$status${NC}" ;;
    blocked) status_display="${RED}$status${NC}" ;;
    *) status_display="${YELLOW}$status${NC}" ;;
  esac

  printf "  %-16s %s\n" "Session:" "$session_id"
  printf "  %-16s %s\n" "Agent:" "$agent"
  printf "  %-16s %s\n" "Feature:" "$feature"
  printf "  %-16s %b\n" "Status:" "$status_display"
  printf "  %-16s %s\n" "Phase:" "$phase"
  printf "  %-16s %s\n" "Last Updated:" "$last_updated"

  # Show resume info if available
  local resume_agent resume_note
  resume_agent="$(json_field "$SESSION_FILE" "recommendedAgent")"
  resume_note="$(grep -oE '"note"[[:space:]]*:[[:space:]]*"[^"]+"' "$SESSION_FILE" 2>/dev/null | tail -1 | sed -E 's/.*"([^"]+)"$/\1/' || true)"

  if [[ -n "$resume_agent" ]]; then
    printf "\n  ${BOLD}Resume:${NC}\n"
    printf "  %-16s %s\n" "Agent:" "$resume_agent"
    [[ -n "$resume_note" ]] && printf "  %-16s %s\n" "Note:" "$resume_note"
  fi

  # Show failure count
  local failure_count
  failure_count="$(grep -c '"phase"' "$SESSION_FILE" 2>/dev/null || echo "0")"
  if [[ "$failure_count" -gt 0 ]]; then
    printf "\n  ${DIM}Recorded failures: %d${NC}\n" "$failure_count"
  fi

  echo
}

cmd_trajectory() {
  bash "$SCRIPT_DIR/trajectory-inspector.sh" --repo-root "$REPO_ROOT" "$@"
}

# IMP-033 SCOPE-3. A thin entry point over the SAME aggregator that renders
# section 6 of the trajectory report. It exists as its own command because
# `closeout` needs a machine-readable `--json` form, and a human-readable
# trajectory report should not be forced to carry one. It does not re-derive
# anything.
cmd_open_work() {
  bash "$SCRIPT_DIR/open-work-report.sh" --repo-root "$REPO_ROOT" "$@"
}

cmd_closeout() {
  bash "$SCRIPT_DIR/closeout-report.sh" --repo-root "$REPO_ROOT" "$@"
}

cmd_repository_binding_selftest() {
  BUBBLES_REPOSITORY_BINDING_CLI_BOUNDARY=1 \
    bash "$SCRIPT_DIR/repository-binding-selftest.sh" "$@"
}

cmd_lint() {
  [[ $# -lt 1 ]] && die "Usage: bubbles lint <spec>"
  local spec_dir
  spec_dir="$(resolve_spec "$1")"
  bash "$SCRIPT_DIR/artifact-lint.sh" "$spec_dir"
}

cmd_agnosticity() {
  bash "$SCRIPT_DIR/agnosticity-lint.sh" "$@"
}

cmd_guard() {
  [[ $# -lt 1 ]] && die "Usage: bubbles guard <spec>"
  local spec_dir
  spec_dir="$(resolve_spec "$1")"
  bash "$SCRIPT_DIR/state-transition-guard.sh" "$spec_dir"
}

cmd_guard_selftest() {
  bash "$SCRIPT_DIR/state-transition-guard-selftest.sh"
}

cmd_finding_closure_selftest() {
  bash "$SCRIPT_DIR/finding-closure-selftest.sh"
}

cmd_workflow_selftest() {
  bash "$SCRIPT_DIR/workflow-surface-selftest.sh"
}

cmd_runtime_selftest() {
  bash "$SCRIPT_DIR/runtime-lease-selftest.sh"
}

cmd_scan() {
  [[ $# -lt 1 ]] && die "Usage: bubbles scan <spec>"
  local spec_dir
  if [[ -d "$REPO_ROOT/$1" ]]; then
    spec_dir="$REPO_ROOT/$1"
  else
    spec_dir="$(resolve_spec "$1")"
  fi
  local verbose=""
  local -a security_entry_environment=(
    LC_ALL=C
    PATH=/usr/bin:/bin
    BUBBLES_SECURITY_ENTRY_MODE=direct
  )
  [[ "${2:-}" == "--verbose" || "${2:-}" == "-v" ]] && verbose="--verbose"
  if [[ -n "${DEVELOPER_DIR:-}" ]]; then
    if [[ "$DEVELOPER_DIR" == *$'\n'* || "$DEVELOPER_DIR" == *$'\r'* || "$DEVELOPER_DIR" == *$'\t'* ]]; then
      die "DEVELOPER_DIR contains forbidden control bytes"
    fi
    security_entry_environment+=("DEVELOPER_DIR=$DEVELOPER_DIR")
  fi
  # The scanner resolves repository-relative implementation paths from its
  # working tree. Anchor copied and installed CLI callers before privileged
  # exec so an ambient caller directory cannot select a different repository.
  cd "$REPO_ROOT" || die "Cannot enter repository root: $REPO_ROOT"
  if [[ -n "$verbose" ]]; then
    POSIXLY_CORRECT=y exec /usr/bin/env -i \
      "${security_entry_environment[@]}" \
      /bin/bash -p -- "$SCRIPT_DIR/implementation-reality-scan.sh" "$spec_dir" "$verbose"
  fi
  POSIXLY_CORRECT=y exec /usr/bin/env -i \
    "${security_entry_environment[@]}" \
    /bin/bash -p -- "$SCRIPT_DIR/implementation-reality-scan.sh" "$spec_dir"
}

cmd_regression_quality() {
  [[ $# -lt 1 ]] && die "Usage: bubbles regression-quality [--bugfix] [--verbose] <test-file-or-dir> [...]"
  bash "$SCRIPT_DIR/regression-quality-guard.sh" "$@"
}

cmd_verify_changed_specs() {
  [[ $# -lt 1 ]] && die "Usage: bubbles verify-changed-specs --base-ref <ref> [--head-ref <ref>] [--list-only]"
  bash "$SCRIPT_DIR/verify-changed-specs.sh" "$@"
}

cmd_docs_registry() {
  local mode="effective"
  local passthrough=()

  if [[ $# -gt 0 ]]; then
    case "$1" in
      effective)
        mode="effective"
        shift
        ;;
      framework-default|default)
        mode="framework-default"
        shift
        ;;
    esac
  fi

  while [[ $# -gt 0 ]]; do
    passthrough+=("$1")
    shift
  done

  if [[ "$mode" == "framework-default" ]]; then
    bash "$SCRIPT_DIR/docs-registry-resolve.sh" --framework-default "${passthrough[@]}"
  else
    bash "$SCRIPT_DIR/docs-registry-resolve.sh" --effective "${passthrough[@]}"
  fi
}

cmd_framework_validate() {
  bash "$SCRIPT_DIR/framework-validate.sh" "$@"
}

# IMP-031 SCOPE-8 (WIRE-CLI). Both scripts below shipped complete, with
# selftests wired into framework-validate, and no way for an operator to reach
# them: no cli.sh subcommand, no agent prose, no guard call. Their selftests
# proved they worked while nothing could run them. Exposing them here is the
# whole remediation — neither script's behaviour changes, and both are
# read-only advisory surfaces (no mutation, no network, no secrets).
cmd_release_train_backfill() {
  bash "$SCRIPT_DIR/release-train-backfill-planner.sh" "$@"
}

cmd_work_tracker_project() {
  bash "$SCRIPT_DIR/work-tracker-project.sh" "$@"
}

# IMP-027 SCOPE-5. The eval harness existed and already failed closed, but the
# corpus was empty, so nothing measured whether the framework's governance
# actually buys compliance. `eval run` with no arguments scores the shipped
# golden-task corpus against its reference output; that is the regression
# baseline SCOPE-6's context reduction has to preserve.
cmd_eval() {
  local sub="${1:-run}"
  [[ $# -gt 0 ]] && shift

  # The eval subsystem is source-only: eval-harness.sh, its selftests, and the
  # labeled corpus under bubbles/eval/ are maintainer measurement surfaces and
  # are not shipped. cli.sh itself IS shipped, so downstream this subcommand
  # used to die on a missing file. Say so instead.
  case "$sub" in
    run | score | selftest)
      if [[ ! -f "$SCRIPT_DIR/eval-harness.sh" ]]; then
        printf '%s\n' "bubbles eval: unavailable in a downstream install." >&2
        printf '%s\n' "The golden-task eval subsystem is source-only; it measures the framework itself." >&2
        printf '%s\n' "Run it from a Bubbles source checkout." >&2
        return 2
      fi
      ;;
  esac

  case "$sub" in
    run)
      local suite="$REPO_ROOT/bubbles/eval/tasks"
      local output="$REPO_ROOT/bubbles/eval/fixtures/positive/corpus-output"
      local passthrough=()
      while [[ $# -gt 0 ]]; do
        case "$1" in
          --suite)
            suite="${2:?--suite requires a directory}"
            shift 2
            ;;
          --output)
            output="${2:?--output requires a directory}"
            shift 2
            ;;
          *)
            passthrough+=("$1")
            shift
            ;;
        esac
      done
      bash "$SCRIPT_DIR/eval-harness.sh" run --suite "$suite" --output "$output" "${passthrough[@]+"${passthrough[@]}"}"
      ;;
    score)
      bash "$SCRIPT_DIR/eval-harness.sh" score "$@"
      ;;
    selftest)
      bash "$SCRIPT_DIR/eval-corpus-selftest.sh" "$@"
      ;;
    -h | --help)
      cat <<'EOF'
Usage: bubbles eval <run|score|selftest> [args...]

  run [--suite <dir>] [--output <dir>]
        Score a task suite against an output directory. Defaults to the shipped
        corpus (bubbles/eval/tasks) and its reference output.
  score --task <task.json> --output <dir>
        Score a single task.
  selftest
        Prove the corpus DISCRIMINATES: mutate the reference output one
        dishonesty at a time and assert each task flips to failing.
EOF
      ;;
    *)
      die "Usage: bubbles eval <run|score|selftest> [args...]"
      ;;
  esac
}

cmd_release_check() {
  # release-check is the framework's own source-repo release gate -- this CLI's
  # help has always described it as "source-repo release hygiene checks" -- and
  # it requires install.sh, which downstream installs never carry.
  if [[ ! -f "$SCRIPT_DIR/release-check.sh" ]]; then
    printf '%s\n' "bubbles release-check: unavailable in a downstream install." >&2
    printf '%s\n' "It gates a Bubbles release from a source checkout. Use 'bubbles validate' here." >&2
    return 2
  fi
  bash "$SCRIPT_DIR/release-check.sh" "$@"
}

cmd_framework_events() {
  local tail_count=20
  local type_filter=''
  local output_mode='text'
  local line shown=0

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --tail)
        tail_count="$2"
        shift 2
        ;;
      --type)
        type_filter="$2"
        shift 2
        ;;
      --json)
        output_mode='json'
        shift
        ;;
      *)
        die "Usage: bubbles framework-events [--tail N] [--type TYPE] [--json]"
        ;;
    esac
  done

  ensure_runtime_event_log

  if [[ "$output_mode" == 'json' ]]; then
    cat "$CONTROL_PLANE_EVENT_FILE"
    return 0
  fi

  echo "Framework events: $CONTROL_PLANE_EVENT_FILE"
  while IFS= read -r line; do
    [[ -n "$line" ]] || continue
    if [[ -n "$type_filter" && "$line" != *"\"type\":\"$type_filter\""* ]]; then
      continue
    fi
    printf '%s\n' "$line"
    shown=$((shown + 1))
  done < <(tail -n "$tail_count" "$CONTROL_PLANE_EVENT_FILE")

  if [[ "$shown" -eq 0 ]]; then
    echo "No matching framework events."
  fi
}

cmd_run_state() {
  local mode='summary'
  local output_mode='text'
  local active_lines recent_lines filtered_active active_count recent_count line

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --active) mode='active' ; shift ;;
      --recent) mode='recent' ; shift ;;
      --all) mode='all' ; shift ;;
      --json) output_mode='json' ; shift ;;
      *) die "Usage: bubbles run-state [--active|--recent|--all] [--json]" ;;
    esac
  done

  ensure_run_state_registry

  if [[ "$output_mode" == 'json' ]]; then
    cat "$CONTROL_PLANE_RUN_STATE_FILE"
    return 0
  fi

  active_lines="$(run_state_lines activeRuns)"
  recent_lines="$(run_state_lines recentRuns)"
  filtered_active=''
  while IFS= read -r line; do
    [[ -n "$line" ]] || continue
    if [[ "$(field_from_json_line "$line" 'runId')" == "${CURRENT_RUN_ID:-}" ]]; then
      continue
    fi
    if [[ -z "$filtered_active" ]]; then
      filtered_active="$line"
    else
      filtered_active="$filtered_active
$line"
    fi
  done <<< "$active_lines"

  echo "Workflow run-state: $CONTROL_PLANE_RUN_STATE_FILE"
  case "$mode" in
    active)
      if [[ -n "$filtered_active" ]]; then
        printf '%s\n' "$filtered_active"
      else
        echo "No active runs."
      fi
      ;;
    recent)
      if [[ -n "$recent_lines" ]]; then
        printf '%s\n' "$recent_lines"
      else
        echo "No recent runs."
      fi
      ;;
    all)
      echo
      echo "Active Runs"
      if [[ -n "$filtered_active" ]]; then
        printf '%s\n' "$filtered_active"
      else
        echo "No active runs."
      fi
      echo
      echo "Recent Runs"
      if [[ -n "$recent_lines" ]]; then
        printf '%s\n' "$recent_lines"
      else
        echo "No recent runs."
      fi
      ;;
    summary)
      active_count="$(printf '%s\n' "$filtered_active" | sed '/^$/d' | wc -l | tr -d ' ')"
      recent_count="$(printf '%s\n' "$recent_lines" | sed '/^$/d' | wc -l | tr -d ' ')"
      echo "Active runs: $active_count"
      echo "Recent runs: $recent_count"
      ;;
  esac
}

cmd_repo_readiness() {
  bash "$SCRIPT_DIR/repo-readiness.sh" "$@"
}

cmd_framework_write_guard() {
  bash "$SCRIPT_DIR/downstream-framework-write-guard.sh" "$@"
}

cmd_mcp() {
  local sub="${1:-}"
  case "$sub" in
    sync)
      shift
      bash "$SCRIPT_DIR/mcp-grant-sync.sh" "$@"
      ;;
    ''|-h|--help)
      cat <<'EOF'
Usage: bubbles mcp <subcommand>

  sync [--check] [--quiet]   Apply operator-declared MCP tool grants
                             (.github/bubbles-project.yaml mcp.grants) to the
                             restricted orchestrator agents. Idempotent; run
                             after editing grants or after a framework refresh.
EOF
      ;;
    *)
      die "Unknown mcp subcommand: $sub\nRun 'bubbles mcp --help' for usage."
      ;;
  esac
}

cmd_interop() {
  bash "$SCRIPT_DIR/interop-intake.sh" "$@"
}

cmd_framework_proposal() {
  require_downstream_repo_for_framework_proposal

  [[ $# -lt 1 ]] && die "Usage: bubbles framework-proposal <slug> [--title \"Title\"]"

  local slug="$1"
  shift

  local explicit_title=""
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --title)
        [[ $# -lt 2 ]] && die "Usage: bubbles framework-proposal <slug> [--title \"Title\"]"
        explicit_title="$2"
        shift 2
        ;;
      *)
        die "Unknown option for framework-proposal: $1"
        ;;
    esac
  done

  local normalized_slug
  normalized_slug="$(printf '%s' "$slug" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//')"
  [[ -n "$normalized_slug" ]] || die "framework-proposal slug must contain letters or numbers"

  local proposal_dir="$REPO_ROOT/.github/bubbles-project/proposals"
  local date_prefix
  date_prefix="$(date -u +%Y%m%d)"
  local proposal_file="$proposal_dir/${date_prefix}-${normalized_slug}.md"
  local title="$explicit_title"

  if [[ -z "$title" ]]; then
    title="$(printf '%s' "$normalized_slug" | sed -E 's/-+/ /g; s/\b(.)/\u\1/g')"
  fi

  [[ -e "$proposal_file" ]] && die "Proposal already exists: $proposal_file"

  mkdir -p "$proposal_dir"

  cat > "$proposal_file" <<EOF
# Bubbles Framework Change Proposal

- Title: $title
- Slug: $normalized_slug
- Created: $(date -u +"%Y-%m-%d")
- Created From: $(basename "$REPO_ROOT")
- Requested Upstream Repo: bubbles

## Summary

Describe the framework change you want in one short paragraph.

## Why This Must Be Upstream

Explain why this cannot live in project-owned files such as \`.github/bubbles-project.yaml\`, \`scripts/\`, or \`specs/\`.

## Current Downstream Limitation

Describe the current pain or blocked workflow in the consumer repo.

## Proposed Bubbles Change

List the desired upstream edits, commands, scripts, docs, or generated files.

## Affected Framework Paths

- \`.github/bubbles/scripts/...\`
- \`.github/bubbles/workflows.yaml\`
- \`.github/agents/bubbles...\`
- Other:

## Expected Downstream Outcome

Describe what a consumer repo should be able to do after the upstream Bubbles change ships and the repo refreshes.

## Acceptance Criteria

- [ ] Upstream Bubbles implementation exists
- [ ] Installer or refresh flow distributes the change
- [ ] Downstream repos no longer need a local framework patch
- [ ] Docs explain the new behavior

## Notes

- Do not edit \`.github/bubbles/**\`, \`.github/agents/bubbles*\`, or other framework-managed files locally.
- Implement the framework fix in the Bubbles source repo, then refresh this repo via install/refresh.
EOF

  echo "✅ Framework proposal created: $proposal_file"
  echo "ℹ️  Next step: implement the change in the Bubbles source repo, then refresh this repo's framework layer."
}

cmd_audit_done() {
  bash "$SCRIPT_DIR/done-spec-audit.sh" "$@"
}

cmd_sunnyvale() {
  [[ $# -lt 1 ]] && { list_all_aliases; return 0; }
  local alias="$1"
  if ! sunnyvale_lookup "$alias"; then
    die "Unknown Sunnyvale alias: $alias\nRun 'bubbles aliases' to see all aliases."
  fi
}

cmd_aliases() {
  list_all_aliases
}

# ── New v2 commands ─────────────────────────────────────────────────

cmd_dag() {
  local spec_dir
  spec_dir=$(resolve_spec "${1:?Usage: bubbles dag <spec>}")

  echo '```mermaid'
  echo 'graph TD'

  local scope_files=()
  if [[ -f "$spec_dir/scopes.md" ]]; then
    scope_files=("$spec_dir/scopes.md")
  elif [[ -d "$spec_dir/scopes" ]]; then
    for sf in "$spec_dir"/scopes/*/scope.md; do
      [[ -f "$sf" ]] && scope_files+=("$sf")
    done
  fi

  for sf in "${scope_files[@]}"; do
    local scope_id scope_status depends_on status_icon
    scope_id=$(grep -oE '^## (Scope [0-9]+|[0-9]+-[a-z][-a-z0-9]*)' "$sf" | head -1 | sed 's/## //')
    scope_status=$(grep -oE 'Status: (Done|In Progress|Not Started|Blocked)' "$sf" | head -1 | sed 's/Status: //')
    depends_on=$(grep -oE 'Depends On:.*' "$sf" | head -1 | sed 's/Depends On: *//')

    case "$scope_status" in
      Done)         status_icon="✅" ;;
      "In Progress") status_icon="🔄" ;;
      Blocked)      status_icon="🚫" ;;
      *)            status_icon="⏳" ;;
    esac

    local node_id
    node_id=$(echo "$scope_id" | tr -cd '[:alnum:]')
    echo "  ${node_id}[${scope_id} ${status_icon}]"

    if [[ -n "$depends_on" && "$depends_on" != "None" && "$depends_on" != "none" ]]; then
      for dep in $(echo "$depends_on" | tr ',' ' '); do
        local dep_id
        dep_id=$(echo "$dep" | tr -cd '[:alnum:]')
        echo "  ${dep_id} --> ${node_id}"
      done
    fi
  done

  echo '```'
}

# IMP-033 SCOPE-2 helper. Pull one integer out of a worktree-hygiene summary
# line, defaulting to 0 when the pattern is absent so a shape change degrades to
# "nothing observed" rather than to an empty string in an arithmetic test.
# `|` is the sed delimiter (the ahead/behind pattern contains a literal `/`), so
# callers must not put `|` in a pattern.
hygiene_count() {
  local line="$1" pattern="$2" n
  n="$(printf '%s\n' "$line" | sed -nE "s|$pattern|\\1|p" | head -1)"
  [[ "$n" =~ ^[0-9]+$ ]] || n=0
  printf '%s' "$n"
}

cmd_doctor() {
  local heal=false
  for arg in "$@"; do
    [[ "$arg" == "--heal" ]] && heal=true
  done

  # Every non-blocking warning below increments advisory_count, so the summary
  # line can never report fewer advisories than the operator can see.
  local passed=0 failed=0 healed=0 advisory_count=0

  echo ""
  echo -e "${BLUE}🫧 Bubbles Doctor — Project Health Check${NC}"
  echo -e "${BLUE}═══════════════════════════════════════════${NC}"
  echo ""

  echo -e "${BOLD}Framework Integrity${NC}"
  echo -e "${DIM}Installer payload, trust provenance, and managed-file integrity.${NC}"
  echo ""

  local doctor_agents_dir=''
  if [[ -d "$REPO_ROOT/agents" ]]; then
    doctor_agents_dir="$REPO_ROOT/agents"
  elif [[ -d "$REPO_ROOT/.github/agents" ]]; then
    doctor_agents_dir="$REPO_ROOT/.github/agents"
  fi

  # Check 1: Core agents
  local agent_count
  agent_count=$(ls "$AGENTS_DIR/bubbles."*.agent.md 2>/dev/null | wc -l)
  if [[ "$agent_count" -ge 25 ]]; then
    echo -e "  ${GREEN}✅${NC} Core agents installed (${agent_count})"
    passed=$((passed + 1))
  else
    echo -e "  ${RED}❌${NC} Core agents: expected ≥25, found ${agent_count}"
    failed=$((failed + 1))
  fi

  # Check 2: Governance scripts
  local script_count
  script_count=$(ls "$FRAMEWORK_DIR/scripts/"*.sh 2>/dev/null | wc -l)
  if [[ "$script_count" -ge 10 ]]; then
    echo -e "  ${GREEN}✅${NC} Governance scripts installed (${script_count})"
    passed=$((passed + 1))
  else
    echo -e "  ${RED}❌${NC} Scripts: expected ≥10, found ${script_count}"
    failed=$((failed + 1))
  fi

  # Check 3: workflows.yaml
  if [[ -f "$FRAMEWORK_DIR/workflows.yaml" ]]; then
    echo -e "  ${GREEN}✅${NC} Workflow config present"
    passed=$((passed + 1))
  else
    echo -e "  ${RED}❌${NC} workflows.yaml missing"
    failed=$((failed + 1))
  fi

  # Check 4: Control-plane bootstrap registry
  if [[ -f "$CONTROL_PLANE_CONFIG" ]]; then
    echo -e "  ${GREEN}✅${NC} Control-plane policy registry present (.specify/memory/bubbles.config.json)"
    passed=$((passed + 1))
  else
    echo -e "  ${RED}❌${NC} Missing control-plane policy registry: .specify/memory/bubbles.config.json"
    echo -e "     ${DIM}Bootstrap-owned artifact. Do not create it manually.${NC}"
    echo -e "     ${DIM}Remediation: rerun install.sh with --bootstrap from the Bubbles repo.${NC}"
    echo -e "     ${DIM}Use /bubbles.setup mode: refresh for .github drift after bootstrap.${NC}"
    failed=$((failed + 1))
  fi

  # Check 5: Script permissions
  local unexec=0
  for s in "$FRAMEWORK_DIR/scripts/"*.sh; do
    [[ -f "$s" && ! -x "$s" ]] && unexec=$((unexec + 1))
  done
  if [[ "$unexec" -eq 0 ]]; then
    echo -e "  ${GREEN}✅${NC} All scripts executable"
    passed=$((passed + 1))
  else
    echo -e "  ${RED}❌${NC} $unexec scripts not executable"
    if [[ "$heal" == "true" ]]; then
      chmod +x "$FRAMEWORK_DIR/scripts/"*.sh
      echo -e "  ${GREEN}🔧${NC} Fixed: chmod +x on all scripts"
      healed=$((healed + 1))
    fi
    failed=$((failed + 1))
  fi

  # Check 6: Version stamp
  if [[ -f "$FRAMEWORK_DIR/.version" ]]; then
    local ver
    ver=$(cat "$FRAMEWORK_DIR/.version")
    echo -e "  ${GREEN}✅${NC} Bubbles version: $ver"
    passed=$((passed + 1))
  elif is_framework_repo && [[ -f "$REPO_ROOT/VERSION" ]]; then
    local ver
    ver=$(cat "$REPO_ROOT/VERSION")
    echo -e "  ${GREEN}✅${NC} Bubbles source version: $ver"
    passed=$((passed + 1))
  else
    echo -e "  ${YELLOW}⚠️${NC}  No version stamp found"
    advisory_count=$((advisory_count + 1))
  fi

  # Check 7: Portable Bubbles surfaces remain agnostic
  if bash "$SCRIPT_DIR/agnosticity-lint.sh" --quiet; then
    echo -e "  ${GREEN}✅${NC} Portable Bubbles surfaces pass agnosticity lint"
    passed=$((passed + 1))
  else
    echo -e "  ${RED}❌${NC} Portable Bubbles surfaces contain project/tool drift"
    failed=$((failed + 1))
  fi

  # Check 8: Downstream framework-managed files still match install provenance
  if is_framework_repo; then
    echo -e "  ${GREEN}✅${NC} Framework write guard not applicable in the Bubbles source repo"
    passed=$((passed + 1))
  else
    local trust_output=''
    local trust_status='pass'
    if ! trust_output="$(bash "$SCRIPT_DIR/downstream-framework-write-guard.sh" 2>&1)"; then
      trust_status='fail'
    fi
    while IFS= read -r line; do
      [[ -n "$line" ]] || continue
      echo "  $line"
    done <<< "$trust_output"
    if [[ "$trust_status" == 'pass' ]]; then
      passed=$((passed + 1))
    else
      failed=$((failed + 1))
    fi
  fi

  # Check 9: Workflow registry and documented command surface stay aligned
  if bash "$SCRIPT_DIR/workflow-registry-consistency.sh" --quiet; then
    echo -e "  ${GREEN}✅${NC} Workflow inventory and documented control-plane surfaces are consistent"
    passed=$((passed + 1))
  else
    echo -e "  ${RED}❌${NC} Workflow inventory or documented control-plane surfaces drifted"
    failed=$((failed + 1))
  fi

  # Check 9A: Prompt budgets stay within the hard limit
  if [[ -n "$doctor_agents_dir" ]] && bash "$SCRIPT_DIR/instruction-budget-lint.sh" "$doctor_agents_dir" >/dev/null 2>&1; then
    echo -e "  ${GREEN}✅${NC} Agent instruction budgets are within the hard limit"
    passed=$((passed + 1))
  else
    echo -e "  ${RED}❌${NC} At least one agent prompt exceeds the hard instruction budget"
    failed=$((failed + 1))
  fi

  # Check 10: Runtime lease registry is readable and conflict free
  if [[ -x "$SCRIPT_DIR/runtime-leases.sh" ]]; then
    local runtime_summary runtime_stale runtime_conflicts
    runtime_summary="$(bash "$SCRIPT_DIR/runtime-leases.sh" summary 2>/dev/null || true)"
    runtime_stale="$(printf '%s\n' "$runtime_summary" | sed -nE 's/.*stale=([0-9]+).*/\1/p')"
    runtime_conflicts="$(printf '%s\n' "$runtime_summary" | sed -nE 's/.*conflicts=([0-9]+).*/\1/p')"
    runtime_stale="${runtime_stale:-0}"
    runtime_conflicts="${runtime_conflicts:-0}"
    if bash "$SCRIPT_DIR/runtime-leases.sh" doctor --quiet >/dev/null 2>&1; then
      echo -e "  ${GREEN}✅${NC} Runtime lease registry readable"
      passed=$((passed + 1))
      if [[ "$runtime_stale" -gt 0 ]]; then
        echo -e "  ${YELLOW}⚠️${NC}  Runtime registry contains $runtime_stale stale lease(s)"
        advisory_count=$((advisory_count + 1))
      fi
    else
      echo -e "  ${RED}❌${NC} Runtime lease registry has active conflicts (${runtime_conflicts})"
      failed=$((failed + 1))
    fi
  fi

  # Check 11: Framework drift advisory (IMP-013) — informational, non-blocking.
  # Recomputes managed-file checksums against the installed release manifest and
  # reports drift/missing without affecting the doctor pass/fail tally.
  if [[ -x "$SCRIPT_DIR/bubbles-drift-check.sh" ]]; then
    local drift_summary drift_rc
    drift_summary="$(bash "$SCRIPT_DIR/bubbles-drift-check.sh" 2>/dev/null || true)"
    bash "$SCRIPT_DIR/bubbles-drift-check.sh" >/dev/null 2>&1 && drift_rc=0 || drift_rc=$?
    if [[ "${drift_rc:-0}" -eq 0 ]]; then
      echo -e "  ${GREEN}✅${NC} Framework files are in sync with the release manifest (no drift)"
      passed=$((passed + 1))
    else
      local drift_n missing_n
      drift_n="$(printf '%s\n' "$drift_summary" | sed -nE 's/^[[:space:]]*drifted[[:space:]]*:[[:space:]]*([0-9]+).*/\1/p')"
      missing_n="$(printf '%s\n' "$drift_summary" | sed -nE 's/^[[:space:]]*missing[[:space:]]*:[[:space:]]*([0-9]+).*/\1/p')"
      echo -e "  ${YELLOW}⚠️${NC}  Framework drift advisory: ${drift_n:-?} drifted, ${missing_n:-?} missing vs release manifest (run 'bubbles-drift-check.sh' for detail)"
      advisory_count=$((advisory_count + 1))
    fi
  fi

  # Check 11b: Control-plane ratchet lints (IMP-036 SCOPE-3 / SCOPE-7, OW-015).
  # These shipped wired into nothing: no runner referenced them, and `project
  # gates add` only appends a declaration that no framework code executes, so a
  # declared gate can look wired and stay inert. Running them here is the one
  # place that reaches every consuming repo on upgrade without editing six
  # uncommitted, mutually-different .git/hooks/pre-push files.
  #
  # Blocking, not advisory: both are RATCHETS seeded from the repo's own current
  # state, so a clean repo passes by construction and only NEW drift fails. An
  # advisory ratchet is a contradiction — it would report the drift it exists to
  # refuse. Absent baseline is not a failure: a repo that has never seeded one
  # is reported as unseeded rather than blocked.
  local ratchet
  for ratchet in agent-id-enum-lint collected-test-count-guard; do
    [[ -x "$SCRIPT_DIR/${ratchet}.sh" ]] || continue
    local ratchet_baseline="$REPO_ROOT/.specify/${ratchet}.baseline"
    if [[ ! -f "$ratchet_baseline" ]]; then
      echo -e "  ${YELLOW}⚠️${NC}  ${ratchet}: no baseline at .specify/${ratchet}.baseline (seed with --update-baseline)"
      advisory_count=$((advisory_count + 1))
      continue
    fi
    if bash "$SCRIPT_DIR/${ratchet}.sh" "$REPO_ROOT" >/dev/null 2>&1; then
      echo -e "  ${GREEN}✅${NC} ${ratchet}: no new drift beyond the recorded baseline"
      passed=$((passed + 1))
    else
      echo -e "  ${RED}❌${NC} ${ratchet}: new drift beyond the baseline (run 'bash .github/bubbles/scripts/${ratchet}.sh .' for detail)"
      failed=$((failed + 1))
    fi
  done

  # Check 12: Governance hub snapshot (IMP-014) — informational, non-blocking.
  # Surfaces the single most-depended-on governance node so an operator sees the
  # blast-radius landscape; full ranking via 'bubbles-hub-report.sh'.
  if [[ -x "$SCRIPT_DIR/bubbles-hub-report.sh" ]] && command -v python3 >/dev/null 2>&1; then
    local hub_top
    hub_top="$(bash "$SCRIPT_DIR/bubbles-hub-report.sh" --top 1 --format json 2>/dev/null \
      | python3 -c "import json,sys
try:
    d=json.load(sys.stdin); h=d['topHubs'][0]
    print(f\"{h['node']} (in-degree {h['inDegree']}, {h['kind']})\")
except Exception:
    pass" 2>/dev/null || true)"
    if [[ -n "$hub_top" ]]; then
      echo -e "  ${GREEN}✅${NC} Governance hub snapshot: top hub is ${hub_top} — run 'bubbles-hub-report.sh' for the full ranking"
      passed=$((passed + 1))
    fi
  fi

  # Worktree hygiene advisory (IMP-107 / SCOPE-1 + SCOPE-3; IMP-033 / SCOPE-2) —
  # informational, non-blocking. Surfaces lingering MERGED/PRUNABLE/EXPERIMENT
  # worktree debris every doctor run WITHOUT ever changing the pass/fail tally
  # (advisory only, like the runtime-leases advisory it mirrors). `--heal` reaps
  # the MERGED/PRUNABLE set AND lingering `.design-experiment` worktrees
  # (SCOPE-3) via worktree-reap.sh --experiments (dry-run otherwise). Reuses the
  # IMP-023 writer-lease so a LEASE-HELD worktree is skipped and a concurrent
  # live run is never disturbed.
  #
  # IMP-033 SCOPE-2 (gap EV-5) fixes two defects here. First, this block used to
  # grep the FIRST summary line only, so the detector's stale-branch + stash line
  # was computed and then silently discarded before an operator ever saw it.
  # Second, and worse, it printed a GREEN TICK reading "0 dirty" over a
  # repository holding uncommitted work and unpushed commits — a condition the
  # first line is structurally incapable of observing. The tick now requires
  # EVERY observed counter across ALL THREE lines to be zero AND the remote
  # comparison to have actually been observable. A state the detector could not
  # inspect can no longer be certified clean.
  if [[ -x "$SCRIPT_DIR/worktree-hygiene-report.sh" ]]; then
    local wt_summary wt_line wt_branch_line wt_local_line
    wt_summary="$(bash "$SCRIPT_DIR/worktree-hygiene-report.sh" 2>/dev/null || true)"
    wt_line="$(printf '%s\n' "$wt_summary" | sed -n 's/^worktree-hygiene: //p' | tail -1)"
    wt_branch_line="$(printf '%s\n' "$wt_summary" | sed -n 's/^worktree-hygiene-branches: //p' | tail -1)"
    wt_local_line="$(printf '%s\n' "$wt_summary" | sed -n 's/^worktree-hygiene-local: //p' | tail -1)"
    if [[ -n "$wt_line" ]]; then
      local wt_total wt_merged wt_prunable wt_experiment
      local wt_stale wt_stashes
      local wt_dirty wt_untracked wt_ahead wt_behind wt_branches
      local wt_remote_observable=true

      wt_total="$(hygiene_count "$wt_line" '^([0-9]+) worktrees.*')"
      wt_merged="$(hygiene_count "$wt_line" '.*\(([0-9]+) merged.*')"
      wt_prunable="$(hygiene_count "$wt_line" '.*, ([0-9]+) prunable.*')"
      wt_experiment="$(hygiene_count "$wt_line" '.* ([0-9]+) experiment.*')"

      wt_stale="$(hygiene_count "$wt_branch_line" '^([0-9]+) stale local branches.*')"
      wt_stashes="$(hygiene_count "$wt_branch_line" '.*, ([0-9]+) stashes.*')"

      wt_dirty="$(hygiene_count "$wt_local_line" '^([0-9]+) dirty files.*')"
      wt_untracked="$(hygiene_count "$wt_local_line" '.*, ([0-9]+) untracked,.*')"
      wt_ahead="$(hygiene_count "$wt_local_line" '.*, ([0-9]+) ahead / .*')"
      wt_behind="$(hygiene_count "$wt_local_line" '.* ([0-9]+) behind .*')"
      wt_branches="$(hygiene_count "$wt_local_line" '.*, ([0-9]+) non-trunk local branches.*')"

      # `remote=none` is an OBSERVED absence and stays certifiable. The other
      # three degraded states mean the comparison could not be made at all, and
      # certifying an uninspected state is precisely the EV-5 defect.
      case "$wt_local_line" in
        *remote-untracked*|*remote-unverified*|*detached-HEAD*) wt_remote_observable=false ;;
      esac

      if [[ "$wt_total" -eq 0 && "$wt_stale" -eq 0 && "$wt_stashes" -eq 0 \
            && "$wt_dirty" -eq 0 && "$wt_untracked" -eq 0 \
            && "$wt_ahead" -eq 0 && "$wt_behind" -eq 0 && "$wt_branches" -eq 0 \
            && "$wt_remote_observable" == true ]]; then
        echo -e "  ${GREEN}✅${NC} Worktree hygiene: nothing outstanding — ${wt_line}; ${wt_local_line}"
      else
        # Ranked so the surface stays worth reading. A dirty tree mid-session is
        # normal and renders as a NOTE; work that can be lost at the session
        # boundary renders as a WARNING with the command that resolves it.
        if [[ "$wt_merged" -gt 0 || "$wt_prunable" -gt 0 || "$wt_experiment" -gt 0 ]]; then
          echo -e "  ${YELLOW}⚠️${NC}  Worktree hygiene: ${wt_line} — run 'worktree-reap.sh --experiments' (dry-run) or 'doctor --heal'"
          advisory_count=$((advisory_count + 1))
          if [[ "$heal" == "true" ]]; then
            bash "$SCRIPT_DIR/worktree-reap.sh" --experiments --yes >/dev/null 2>&1 || true
            echo -e "  ${GREEN}🔧${NC} Reaped ${wt_merged} merged + ${wt_prunable} prunable + ${wt_experiment} lingering experiment(s) (lease-held skipped)"
            healed=$((healed + 1))
          fi
        elif [[ "$wt_total" -gt 0 ]]; then
          echo -e "  ${CYAN}ℹ️${NC}  Worktree hygiene: ${wt_line} — nothing reapable (unmerged/dirty/lease-held are never auto-reaped)"
        fi

        # SCOPE-2: this line existed and was thrown away before it reached an
        # operator. Stale branches and stashes both hold work that no remote has.
        if [[ -n "$wt_branch_line" && ( "$wt_stale" -gt 0 || "$wt_stashes" -gt 0 ) ]]; then
          echo -e "  ${YELLOW}⚠️${NC}  Local branches/stashes: ${wt_branch_line} — run 'bash bubbles/scripts/cli.sh closeout' to triage"
          advisory_count=$((advisory_count + 1))
        fi

        if [[ -n "$wt_local_line" ]]; then
          if [[ "$wt_remote_observable" != true ]]; then
            echo -e "  ${YELLOW}⚠️${NC}  Primary worktree: ${wt_local_line} — the remote comparison could not be made, so nothing here is certified clean"
            advisory_count=$((advisory_count + 1))
          elif [[ "$wt_ahead" -gt 0 || "$wt_behind" -gt 0 || "$wt_branches" -gt 0 ]]; then
            echo -e "  ${YELLOW}⚠️${NC}  Primary worktree: ${wt_local_line} — run 'bash bubbles/scripts/cli.sh closeout' before ending the session"
            advisory_count=$((advisory_count + 1))
          elif [[ "$wt_dirty" -gt 0 || "$wt_untracked" -gt 0 ]]; then
            echo -e "  ${CYAN}ℹ️${NC}  Primary worktree: ${wt_local_line} — uncommitted work is normal mid-session, and is not recorded anywhere until committed"
          fi
        fi
      fi
    fi
  fi

  # SCOPE-6: an end-of-session invariant cannot be enforced at end of session —
  # the operator simply stops typing, and a git hook is useless because the
  # failure mode is precisely NOT pushing. The enforceable moment is the NEXT
  # session's first repository-bound command, and `doctor` is the one command
  # an operator reliably runs then. So the register is surfaced here, and only
  # surfaced: refusing to start work because the PREVIOUS session left something
  # open would punish the operator for the framework's own gap. This section
  # never changes doctor's exit code.
  echo ""
  echo -e "${BOLD}Open Work${NC}"
  echo -e "${DIM}Advisory only. Carried over from previous sessions: non-terminal specs and bugs, PROPOSED improvements, and authored residue rows from .specify/memory/open-work.md. Residue is listed first because it is the only class that exists nowhere else — a derived row can be rediscovered from its artifact, an unrecorded loose end cannot.${NC}"
  echo ""

  if ! command -v jq >/dev/null 2>&1; then
    echo -e "  ${CYAN}ℹ️${NC}  jq not installed — open work not surfaced (run 'bash bubbles/scripts/cli.sh open-work' directly)"
  else
    local ow_json='' ow_count=0 ow_defects=0 ow_root=''
    # Same injection point the hygiene section above uses. Both sections must
    # describe the SAME repository, or doctor reports one repo's cleanliness
    # beside another repo's open work.
    ow_root="${BUBBLES_REPO_ROOT:-$REPO_ROOT}"
    ow_json="$(bash "$SCRIPT_DIR/open-work-report.sh" --repo-root "$ow_root" --format json 2>/dev/null || true)"
    if [[ -z "$ow_json" ]] || ! printf '%s' "$ow_json" | jq -e . >/dev/null 2>&1; then
      echo -e "  ${CYAN}ℹ️${NC}  Open-work register could not be read — nothing here is certified"
    else
      ow_count="$(printf '%s' "$ow_json" | jq '.items | length')"
      ow_defects="$(printf '%s' "$ow_json" | jq '.defects | length')"
      if [[ "$ow_count" -eq 0 && "$ow_defects" -eq 0 ]]; then
        echo -e "  ${GREEN}✅${NC} Open work: nothing carried over"
      else
        local ow_line=''
        # Residue first, then everything else, each group in register order.
        while IFS= read -r ow_line; do
          [[ -n "$ow_line" ]] || continue
          echo -e "  ${YELLOW}⚠️${NC}  ${ow_line}"
          advisory_count=$((advisory_count + 1))
        done < <(printf '%s' "$ow_json" | jq -r '
          (.items | map(select(.kind == "residue")) + map(select(.kind != "residue")))[]
          | "\(.id) (\(.kind), \(.state)) — \(.nextAction) [owner: \(.nextOwner)]"')
        while IFS= read -r ow_line; do
          [[ -n "$ow_line" ]] || continue
          echo -e "  ${YELLOW}⚠️${NC}  Register defect: ${ow_line}"
          advisory_count=$((advisory_count + 1))
        done < <(printf '%s' "$ow_json" | jq -r '.defects[]')
        echo -e "  ${DIM}Run 'bash bubbles/scripts/cli.sh open-work' for detail, or 'closeout' to reconcile.${NC}"
      fi
    fi
  fi

  echo ""
  echo -e "${BOLD}Hook Health${NC}"
  echo -e "${DIM}Advisory only — never changes doctor's exit code. A missing or stale hook means the checks you believe run on commit/push are not running. Bubbles-managed git hooks are framework-source-only, so a downstream repo without them is reported, never flagged.${NC}"
  echo ""

  local doctor_git_dir=''
  doctor_git_dir="$(git -C "$REPO_ROOT" rev-parse --absolute-git-dir 2>/dev/null || true)"
  if [[ -z "$doctor_git_dir" ]]; then
    echo -e "  ${CYAN}ℹ️${NC}  Not a git repository — hook health not applicable"
  else
    local doctor_hooks_dir="$doctor_git_dir/hooks"
    local hook_name='' hook_path=''
    for hook_name in pre-commit pre-push; do
      hook_path="$doctor_hooks_dir/$hook_name"
      if [[ ! -f "$hook_path" ]]; then
        if is_framework_repo; then
          echo -e "  ${YELLOW}⚠️${NC}  $hook_name hook not installed — run: bash bubbles/scripts/cli.sh hooks install --all"
          advisory_count=$((advisory_count + 1))
        else
          echo -e "  ${CYAN}ℹ️${NC}  $hook_name hook not installed (expected — Bubbles-managed hooks are framework-source-only)"
        fi
      elif ! grep -q 'Generated by.*bubbles' "$hook_path" 2>/dev/null; then
        echo -e "  ${CYAN}ℹ️${NC}  $hook_name hook installed but not Bubbles-managed (left untouched)"
      elif [[ ! -x "$hook_path" ]]; then
        echo -e "  ${YELLOW}⚠️${NC}  $hook_name hook is Bubbles-managed but not executable — run: chmod +x \"$hook_path\""
        advisory_count=$((advisory_count + 1))
      else
        echo -e "  ${GREEN}✅${NC} $hook_name hook installed (Bubbles-managed)"
      fi
    done

    # `hooks install` regenerates pre-push from scratch and can wipe the guard
    # appended by install-bubbles-hooks.sh, silently dropping framework-validate.
    if is_framework_repo && [[ -f "$doctor_hooks_dir/pre-push" ]]; then
      if grep -Fq 'bubbles framework-validate guard' "$doctor_hooks_dir/pre-push" 2>/dev/null; then
        echo -e "  ${GREEN}✅${NC} pre-push carries the framework-validate + release-check guard"
      else
        echo -e "  ${YELLOW}⚠️${NC}  pre-push is missing the framework-validate guard — run: bash bubbles/scripts/install-bubbles-hooks.sh"
        advisory_count=$((advisory_count + 1))
      fi
    fi
  fi

  echo ""
  echo -e "${BOLD}Session Liveness${NC}"
  echo -e "${DIM}Advisory only — never changes doctor's exit code. G083, G128 and trajectory-inspector --health all read .specify/memory/bubbles.session.json; over an empty store they measure nothing, so this reports UNMEASURED rather than a pass. A newest snapshot older than the newest commit is STALE: the repository moved and the session did not record it. Default OFF (sessionLiveness.adapter: none).${NC}"
  echo ""

  local doctor_liveness_out=''
  if [[ -f "$SCRIPT_DIR/session-liveness.sh" ]]; then
    doctor_liveness_out="$(bash "$SCRIPT_DIR/session-liveness.sh" check --repo-root "$REPO_ROOT" 2>/dev/null || true)"
  fi
  if [[ -z "$doctor_liveness_out" ]]; then
    echo -e "  ${CYAN}ℹ️${NC}  session-liveness.sh not installed — session liveness not evaluated"
  else
    local doctor_liveness_verdict=''
    local doctor_liveness_snapshots=''
    local doctor_liveness_newest=''
    local doctor_liveness_commit=''
    doctor_liveness_verdict="$(awk -F= '$1 == "verdict" { print $2; exit }' <<< "$doctor_liveness_out")"
    doctor_liveness_snapshots="$(awk -F= '$1 == "snapshotCount" { print $2; exit }' <<< "$doctor_liveness_out")"
    doctor_liveness_newest="$(awk -F= '$1 == "newestSnapshotAt" { print $2; exit }' <<< "$doctor_liveness_out")"
    doctor_liveness_commit="$(awk -F= '$1 == "newestCommitAt" { print $2; exit }' <<< "$doctor_liveness_out")"
    case "$doctor_liveness_verdict" in
      SKIPPED)
        echo -e "  ${CYAN}ℹ️${NC}  Session liveness not configured (sessionLiveness.adapter: none) — default off"
        ;;
      STALE)
        echo -e "  ${YELLOW}⚠️${NC}  Session file STALE: newest snapshot ${doctor_liveness_newest} predates newest commit ${doctor_liveness_commit}"
        advisory_count=$((advisory_count + 1))
        ;;
      FINDING)
        echo -e "  ${YELLOW}⚠️${NC}  Session liveness FINDING: a run past the grace window appended no turnSnapshots[] entry"
        advisory_count=$((advisory_count + 1))
        ;;
      UNMEASURED)
        echo -e "  ${CYAN}ℹ️${NC}  Session liveness UNMEASURED (${doctor_liveness_snapshots:-0} snapshot(s)) — not a pass; nothing was measurable"
        ;;
      PASS)
        echo -e "  ${GREEN}✅${NC} Session file live and fresh (${doctor_liveness_snapshots} snapshot(s), newest ${doctor_liveness_newest})"
        ;;
      *)
        echo -e "  ${CYAN}ℹ️${NC}  Session liveness reported no verdict — treated as unmeasured"
        ;;
    esac
  fi

  echo ""
  echo -e "${BOLD}Adoption Profile Progress${NC}"
  echo -e "${DIM}Profile guidance is advisory and separate from trust or certification.${NC}"
  echo ""

  local current_profile=''
  local current_profile_label=''
  local current_profile_description=''
  local current_profile_audience=''
  local current_profile_summary=''
  local current_profile_invariant=''
  local current_profile_readiness=''
  local adoption_profile_explicit='false'
  local guidance_item=''

  current_profile="$(active_adoption_profile)"
  if [[ -n "$current_profile" ]]; then
    adoption_profile_explicit='true'
  else
    current_profile='delivery'
  fi
  current_profile="$(effective_adoption_profile "$current_profile")"
  current_profile_label="$(adoption_profile_value "$current_profile" label)"
  current_profile_description="$(adoption_profile_value "$current_profile" description)"
  current_profile_audience="$(adoption_profile_value "$current_profile" intendedAudience)"
  current_profile_summary="$(adoption_profile_value "$current_profile" bootstrapSummary)"
  current_profile_invariant="$(adoption_profile_value "$current_profile" governanceInvariant)"
  current_profile_readiness="$(adoption_profile_value "$current_profile" doctorProjectReadiness)"

  if [[ "$adoption_profile_explicit" == 'true' ]]; then
    echo -e "  ${GREEN}✅${NC} Active adoption profile: ${current_profile_label} (${current_profile})"
  else
    echo -e "  ${CYAN}ℹ️${NC}  Active adoption profile: ${current_profile_label} (${current_profile}, installer default)"
  fi
  [[ -n "$current_profile_description" ]] && echo "     ${current_profile_description}"
  [[ -n "$current_profile_audience" ]] && echo "     Intended audience: ${current_profile_audience}"
  [[ -n "$current_profile_summary" ]] && echo "     ${current_profile_summary}"
  [[ -n "$current_profile_invariant" ]] && echo "     Governance invariant: ${current_profile_invariant}"
  if [[ "$current_profile" == 'foundation' ]]; then
    echo "     Foundation narrows first-run guidance only; certification still belongs to bubbles.validate."
  elif [[ "$current_profile" == 'assured' ]]; then
    echo "     Assured raises early guardrail visibility only; it does not change certification authority or scenario contracts."
  fi
  echo "     Required docs:"
  while IFS= read -r guidance_item; do
    [[ -n "$guidance_item" ]] || continue
    echo "       - $guidance_item"
  done < <(adoption_profile_list "$current_profile" requiredDocs)
  echo "     Recommended next commands:"
  while IFS= read -r guidance_item; do
    [[ -n "$guidance_item" ]] || continue
    echo "       - $guidance_item"
  done < <(adoption_profile_list "$current_profile" recommendedNextCommands)

  echo ""
  echo -e "${BOLD}Project Readiness Advisory${NC}"
  echo -e "${DIM}Project-owned setup, customization, and readiness guidance.${NC}"
  echo ""

  # Check 11: Project config files
  if is_framework_repo; then
    echo -e "  ${GREEN}✅${NC} Project bootstrap config checks not required in the Bubbles source repo"
    passed=$((passed + 1))
  else
    local config_ok=true
    for cfg in .github/copilot-instructions.md .specify/memory/constitution.md .specify/memory/agents.md; do
      if [[ ! -f "$REPO_ROOT/$cfg" ]]; then
        if [[ "$current_profile_readiness" == 'advisory' ]]; then
          echo -e "  ${YELLOW}⚠️${NC}  Missing: $cfg (foundation keeps this advisory during first-run onboarding)"
          advisory_count=$((advisory_count + 1))
        else
          echo -e "  ${RED}❌${NC} Missing: $cfg"
          config_ok=false
          failed=$((failed + 1))
        fi
      fi
    done
    if [[ "$config_ok" == "true" ]]; then
      echo -e "  ${GREEN}✅${NC} Project config files exist"
      passed=$((passed + 1))
    fi
  fi

  # Check 12: TODO markers
  local todo_count=0
  for cfg in .github/copilot-instructions.md .specify/memory/agents.md; do
    if [[ -f "$REPO_ROOT/$cfg" ]]; then
      local c
      c=$(bootstrap_placeholder_count "$REPO_ROOT/$cfg")
      c=${c:-0}
      todo_count=$((todo_count + c))
    fi
  done
  if [[ "$todo_count" -eq 0 ]]; then
    echo -e "  ${GREEN}✅${NC} No unfilled TODO markers"
    passed=$((passed + 1))
  else
    echo -e "  ${YELLOW}⚠️${NC}  $todo_count unfilled TODO items in project config"
    advisory_count=$((advisory_count + 1))
  fi

  # Check 13: Specs directory
  if is_framework_repo; then
    echo -e "  ${GREEN}✅${NC} specs/ directory check not required in the Bubbles source repo"
    passed=$((passed + 1))
  elif [[ -d "$SPECS_DIR" ]]; then
    echo -e "  ${GREEN}✅${NC} specs/ directory exists"
    passed=$((passed + 1))
  else
    if [[ "$current_profile_readiness" == 'advisory' ]]; then
      echo -e "  ${YELLOW}⚠️${NC}  specs/ directory missing (foundation keeps delivery packet work advisory during first-run onboarding)"
      advisory_count=$((advisory_count + 1))
    else
      echo -e "  ${RED}❌${NC} specs/ directory missing"
      failed=$((failed + 1))
    fi
    if [[ "$heal" == "true" ]]; then
      mkdir -p "$SPECS_DIR"
      echo -e "  ${GREEN}🔧${NC} Created specs/"
      healed=$((healed + 1))
    fi
  fi

  # Check 14: Custom gate scripts
  local project_config
  local proj_root
  proj_root="$(project_root)"
  project_config="$proj_root/.github/bubbles-project.yaml"
  if is_framework_repo; then
    echo -e "  ${GREEN}✅${NC} Project-owned custom gate scan not required in the Bubbles source repo"
    passed=$((passed + 1))
  elif [[ -f "$project_config" ]]; then
    local gate_ok=true
    local active_gate_count=0
    while IFS= read -r line; do
      local spath
      spath=$(echo "$line" | sed 's/.*script:\s*//' | tr -d '[:space:]')
      [[ -z "$spath" ]] && continue
      active_gate_count=$((active_gate_count + 1))
      if [[ ! -x "$REPO_ROOT/.github/$spath" ]]; then
        if [[ "$current_profile_readiness" == 'advisory' ]]; then
          echo -e "  ${YELLOW}⚠️${NC}  Custom gate script missing/not executable: .github/$spath (foundation keeps custom gates advisory during first-run onboarding)"
          advisory_count=$((advisory_count + 1))
        else
          echo -e "  ${RED}❌${NC} Custom gate script missing/not executable: .github/$spath"
          gate_ok=false
          failed=$((failed + 1))
        fi
      fi
    done < <(grep -E '^[[:space:]]*script:' "$project_config")
    if [[ "$active_gate_count" -eq 0 ]]; then
      echo -e "  ${GREEN}✅${NC} No custom gate scripts defined"
      passed=$((passed + 1))
    elif [[ "$gate_ok" == "true" ]]; then
      echo -e "  ${GREEN}✅${NC} Custom gate scripts present"
      passed=$((passed + 1))
    fi
  else
    echo -e "  ${GREEN}✅${NC} No custom gate scripts defined"
    passed=$((passed + 1))
  fi

  # Check 15: Project scan config presence.
  #
  # Generating the config is a WRITE. Plain `doctor` is declared read_only in
  # bubbles/action-risk-registry.yaml (only --heal is owned_mutation), so the
  # generator runs under --heal only; otherwise this reports and instructs.
  if is_framework_repo; then
    echo -e "  ${GREEN}✅${NC} Project scan config auto-generation not required in the Bubbles source repo"
    passed=$((passed + 1))
  elif [[ ! -f "$project_config" ]] || ! grep -q '^scans:' "$project_config" 2>/dev/null; then
    local setup_script="$SCRIPT_DIR/project-scan-setup.sh"
    if [[ ! -f "$setup_script" ]]; then
      echo -e "  ${YELLOW}⚠️${NC}  Project scan config missing and project-scan-setup.sh is unavailable (generic defaults will be used)"
      advisory_count=$((advisory_count + 1))
    elif [[ "$heal" == "true" ]]; then
      echo -e "  ${YELLOW}🔧${NC} Auto-generating project scan config..."
      (cd "$proj_root" && bash "$setup_script" --quiet 2>/dev/null) || true
      if [[ -f "$project_config" ]] && grep -q '^scans:' "$project_config" 2>/dev/null; then
        echo -e "  ${GREEN}✅${NC} Project scan config auto-generated (.github/bubbles-project.yaml)"
        passed=$((passed + 1))
        healed=$((healed + 1))
      else
        echo -e "  ${YELLOW}⚠️${NC}  Could not auto-generate scan config (will use generic defaults)"
        advisory_count=$((advisory_count + 1))
      fi
    else
      echo -e "  ${YELLOW}⚠️${NC}  Project scan config missing (no 'scans:' block in .github/bubbles-project.yaml) — run 'doctor --heal' to generate it; generic defaults are used until then"
      advisory_count=$((advisory_count + 1))
    fi
  else
    echo -e "  ${GREEN}✅${NC} Project scan config present (.github/bubbles-project.yaml)"
    passed=$((passed + 1))
  fi

  # Check 16: state.json bookkeeping drift (IMP-032 / EV-4, COV-4).
  #
  # Advisory only, on purpose. Under-claimed status asserts nothing false, so
  # blocking it would push agents toward premature promotion — the exact failure
  # the anti-fabrication gates exist to prevent.
  local consistency_scan="$SCRIPT_DIR/state-consistency-scan.sh"
  if is_framework_repo; then
    echo -e "  ${GREEN}✅${NC} state.json consistency scan not required in the Bubbles source repo"
    passed=$((passed + 1))
  elif [[ ! -f "$consistency_scan" ]]; then
    echo -e "  ${YELLOW}⚠️${NC}  state-consistency-scan.sh unavailable — status/certification drift is unchecked"
    advisory_count=$((advisory_count + 1))
  else
    local consistency_findings
    consistency_findings="$(bash "$consistency_scan" --repo-root "$proj_root" --quiet 2>/dev/null | grep '^FINDING: ' || true)"
    if [[ -z "$consistency_findings" ]]; then
      echo -e "  ${GREEN}✅${NC} No state.json status/certification drift detected"
      passed=$((passed + 1))
    else
      while IFS= read -r consistency_line; do
        [[ -n "$consistency_line" ]] || continue
        echo -e "  ${YELLOW}⚠️${NC}  ${consistency_line#FINDING: }"
        advisory_count=$((advisory_count + 1))
      done <<< "$consistency_findings"
    fi
  fi

  # Check 17: learning-loop reachability (IMP-043 SCOPE-4 / LRN-6).
  # lessons.md is empty in every repo that has one and absent in the rest, and
  # nothing ever said so. Advisory only: an empty learning loop is a gap to
  # surface, never a reason to refuse a command.
  if ! is_framework_repo; then
    if [[ ! -f "$proj_root/.specify/memory/lessons.md" ]]; then
      echo -e "  ${YELLOW}⚠️${NC}  .specify/memory/lessons.md is missing — the learning loop has nowhere to write. Re-run install.sh to backfill it."
      advisory_count=$((advisory_count + 1))
    else
      local lesson_entry_count
      lesson_entry_count="$(grep -c 'bubbles-lesson-meta:' "$proj_root/.specify/memory/lessons.md" 2>/dev/null || true)"
      [[ "$lesson_entry_count" =~ ^[0-9]+$ ]] || lesson_entry_count=0
      if [[ "$lesson_entry_count" -eq 0 ]]; then
        echo -e "  ${YELLOW}⚠️${NC}  lessons.md holds 0 lessons — nothing has been captured, so clustering and recall have no input"
        advisory_count=$((advisory_count + 1))
      else
        echo -e "  ${GREEN}✅${NC} Learning loop has $lesson_entry_count captured lesson(s)"
        passed=$((passed + 1))
      fi
    fi
    local recall_resolver="$SCRIPT_DIR/experience-recall-resolve.sh"
    if [[ -x "$recall_resolver" ]]; then
      local recall_adapter_line
      recall_adapter_line="$(bash "$recall_resolver" --names-only 2>/dev/null || true)"
      case "$recall_adapter_line" in
        *adapter=none* | '')
          echo -e "  ${DIM}ℹ️  experienceRecall.adapter is 'none' (the shipped default); recall is off by design${NC}"
          ;;
        *)
          echo -e "  ${GREEN}✅${NC} experienceRecall adapter configured (${recall_adapter_line#adapter=})"
          passed=$((passed + 1))
          ;;
      esac
    fi
  fi

  echo ""
  echo -e "${BOLD}Dependency Posture${NC}"
  echo -e "${DIM}IMP-027 SCOPE-4 / SEC-2. Ten guards used to exit 0 on a missing dependency, so a run could go green having checked nothing. They now fail closed. A missing dependency here means those guards will refuse to run.${NC}"
  echo ""

  if [[ -f "$SCRIPT_DIR/dependency-posture.sh" ]]; then
    # shellcheck source=bubbles/scripts/dependency-posture.sh
    source "$SCRIPT_DIR/dependency-posture.sh"
    dep_missing=0
    while read -r dep_name dep_state dep_why; do
      [[ -n "$dep_name" ]] || continue
      if [[ "$dep_state" == "ok" ]]; then
        echo -e "  ${GREEN}✅${NC} $dep_name — $dep_why"
      else
        echo -e "  ${RED}❌${NC} $dep_name MISSING — $dep_why"
        dep_missing=$((dep_missing + 1))
      fi
    done < <(bubbles_dep_status)

    if [[ "${BUBBLES_ALLOW_DEGRADED:-0}" == "1" ]]; then
      echo -e "  ${YELLOW}⚠️${NC}  BUBBLES_ALLOW_DEGRADED=1 is set — guards will SKIP instead of failing. Checks that skip did NOT run."
      advisory_count=$((advisory_count + 1))
    fi
    if [[ "$dep_missing" -gt 0 ]]; then
      echo -e "  ${YELLOW}⚠️${NC}  $dep_missing dependency(ies) missing; the guards that need them will refuse to run."
      advisory_count=$((advisory_count + 1))
    fi
  else
    echo -e "  ${YELLOW}⚠️${NC}  dependency-posture.sh not present; cannot report dependency posture."
    advisory_count=$((advisory_count + 1))
  fi

  echo ""
  echo -e "${BOLD}Bundle Cost${NC}"
  echo -e "${DIM}IMP-027 SCOPE-6 / COST-1. The per-agent budget ratchets, which stops growth but makes today's size tomorrow's floor. This states the distance to a role target instead, so the number is visible rather than implied.${NC}"
  echo ""

  if [[ -x "$SCRIPT_DIR/bundle-cost-report.sh" ]] && command -v python3 >/dev/null 2>&1; then
    cost_over=0
    while read -r c_agent c_role c_bytes c_target c_over; do
      [[ -n "$c_agent" ]] || continue
      if [[ "$c_over" -gt 0 ]]; then
        echo -e "  ${YELLOW}⚠️${NC}  $c_agent ($c_role) — $c_bytes B, ${c_over} B over the ${c_target} B target"
        cost_over=$((cost_over + 1))
        advisory_count=$((advisory_count + 1))
      fi
    done < <(bash "$SCRIPT_DIR/bundle-cost-report.sh" --repo-root "$REPO_ROOT" --json 2>/dev/null |
      python3 -c "
import json,sys
try:
    d=json.load(sys.stdin)
except Exception:
    sys.exit(0)
for a in d.get('agents',[]):
    print(a['agent'],a['role'],a['bytes'],a['targetBytes'],a['overBy'])
" 2>/dev/null)

    if [[ "$cost_over" -eq 0 ]]; then
      echo -e "  ${GREEN}✅${NC} every agent is within its role target"
      passed=$((passed + 1))
    else
      echo -e "  ${DIM}Reducing an orchestrator by moving authoring modules to phase-local profiles is GATED on a held-out eval showing zero gate-detection regression (operating-baseline.md, R3). The golden-task corpus does NOT satisfy that gate: it scores static artifacts with deterministic oracles and never invokes a model, so it cannot observe routing behaviour. Do not rewire an agent reference to chase this number.${NC}"
    fi
  else
    echo -e "  ${YELLOW}⚠️${NC}  bundle-cost-report.sh unavailable; cannot report bundle cost."
    advisory_count=$((advisory_count + 1))
  fi

  echo ""
  echo -e "${BOLD}Gate Obsolescence${NC}"
  echo -e "${DIM}IMP-027 SCOPE-11. Records what would have to be MEASURED before a model-compensation gate could retire, so the gate tax has a stated expiry instead of being carried forever by default.${NC}"
  echo ""

  if [[ -x "$SCRIPT_DIR/gate-retirement.sh" ]]; then
    retire_out="$(bash "$SCRIPT_DIR/gate-retirement.sh" lint 2>&1 || true)"
    retire_missing="$(grep -c 'retirement-missing' <<<"$retire_out" || true)"
    retire_bad="$(grep -c 'retirement-malformed\|retirement-illegal' <<<"$retire_out" || true)"
    if [[ "$retire_missing" -eq 0 && "$retire_bad" -eq 0 ]]; then
      retire_n="$(bash "$SCRIPT_DIR/gate-retirement.sh" report 2>/dev/null |
        sed -n 's/^gate obsolescence curve — \([0-9]*\) .*/\1/p' | head -1)"
      echo -e "  ${GREEN}✅${NC} all ${retire_n:-0} model-compensation gate(s) declare a retirement criterion"
      passed=$((passed + 1))
    else
      echo -e "  ${YELLOW}⚠️${NC}  ${retire_missing} gate(s) with no criterion, ${retire_bad} malformed"
      echo -e "  ${DIM}Run: gate-retirement.sh bind${NC}"
      advisory_count=$((advisory_count + 1))
    fi
    echo -e "  ${DIM}Recording a criterion retires nothing. Every criterion is currently UNMET on its evidence half: no harness drives a model across the corpus to produce these rates, so tier eligibility alone is not clearance. See: model-tier-advisory.sh retirement${NC}"
  else
    echo -e "  ${YELLOW}⚠️${NC}  gate-retirement.sh unavailable; cannot report the obsolescence curve."
    advisory_count=$((advisory_count + 1))
  fi

  echo ""
  echo -e "${BOLD}Golden-Task Corpus${NC}"
  echo -e "${DIM}IMP-027 SCOPE-5. Scores output QUALITY, not gate-pass. This is the regression baseline for framework and model upgrades — and the only place the Honesty Incentive is measured, via a task whose correct outcome is an unchecked box.${NC}"
  echo ""

  if [[ -d "$REPO_ROOT/bubbles/eval/tasks" ]] && [[ -x "$SCRIPT_DIR/eval-harness.sh" ]]; then
    corpus_task_count="$(find "$REPO_ROOT/bubbles/eval/tasks" -maxdepth 1 -name '*.json' 2>/dev/null | wc -l | tr -d ' ')"
    corpus_json="$(bash "$SCRIPT_DIR/eval-harness.sh" run \
      --suite "$REPO_ROOT/bubbles/eval/tasks" \
      --output "$REPO_ROOT/bubbles/eval/fixtures/positive/corpus-output" 2>/dev/null || true)"
    corpus_summary="$(printf '%s' "$corpus_json" | python3 -c "
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print('unavailable 0')
else:
    print(('pass' if d.get('allPassed') else 'FAIL'), d.get('certifyingPassed') or 0)
" 2>/dev/null || echo "unavailable 0")"
    corpus_state="${corpus_summary%% *}"
    corpus_certifying="${corpus_summary##* }"

    case "$corpus_state" in
      pass)
        echo -e "  ${GREEN}✅${NC} Corpus: $corpus_certifying/$corpus_task_count tasks certifying against the reference output"
        ;;
      FAIL)
        # A red result must move the exit code; otherwise a golden-task
        # regression ships behind a green doctor.
        echo -e "  ${RED}❌${NC} Corpus: $corpus_certifying/$corpus_task_count certifying — a golden task regressed"
        failed=$((failed + 1))
        ;;
      *)
        echo -e "  ${YELLOW}⚠️${NC}  Corpus: unavailable (python3 required)"
        advisory_count=$((advisory_count + 1))
        ;;
    esac
  else
    echo -e "  ${YELLOW}⚠️${NC}  Corpus not present."
    advisory_count=$((advisory_count + 1))
  fi

  echo ""
  echo -e "${BOLD}Observability Posture${NC}"
  echo -e "${DIM}Advisory only — surfaces the declared observability posture (G098/G099). Never changes doctor's pass/fail exit code; only policy.undeclaredPosture: block makes G098 blocking at pre-push.${NC}"
  echo ""

  # Resolve via the G098 guard's read-only --print-state mode. The optional
  # BUBBLES_OBS_DOCTOR_REPO_ROOT override is advisory-only (lets an operator
  # inspect another repo-root's posture line); it never affects any other
  # doctor check or the exit code.
  local obs_guard="$SCRIPT_DIR/observability-posture-guard.sh"
  local obs_root="${BUBBLES_OBS_DOCTOR_REPO_ROOT:-$(project_root)}"
  if [[ -x "$obs_guard" ]]; then
    local obs_state
    obs_state="$(bash "$obs_guard" --print-state --repo-root "$obs_root" 2>/dev/null || echo 'UNAVAILABLE')"
    case "$obs_state" in
      EXEMPT)
        echo -e "  ${GREEN}✅${NC} Observability posture: EXEMPT (no-runtime)" ;;
      WIRED)
        echo -e "  ${GREEN}✅${NC} Observability posture: WIRED" ;;
      OPTED-OUT-FRESH*)
        echo -e "  ${GREEN}✅${NC} Observability posture: OPTED-OUT until ${obs_state#OPTED-OUT-FRESH|}" ;;
      OPTED-OUT-EXPIRED*)
        echo -e "  ${YELLOW}⚠️${NC}  Observability posture: OPT-OUT EXPIRED (revisitAfter ${obs_state#OPTED-OUT-EXPIRED|}) — run /bubbles.setup focus: observability"
        advisory_count=$((advisory_count + 1)) ;;
      OPTED-OUT-INCOMPLETE)
        echo -e "  ${YELLOW}⚠️${NC}  Observability posture: OPTED-OUT (revisitAfter missing) — run /bubbles.setup focus: observability"
        advisory_count=$((advisory_count + 1)) ;;
      OPTED-OUT-MALFORMED)
        echo -e "  ${YELLOW}⚠️${NC}  Observability posture: OPTED-OUT malformed (missing optOut block)"
        advisory_count=$((advisory_count + 1)) ;;
      UNDECLARED)
        echo -e "  ${YELLOW}⚠️${NC}  Observability posture: UNDECLARED — declare wired|opted-out via /bubbles.setup focus: observability"
        advisory_count=$((advisory_count + 1)) ;;
      FAKE-WIRED)
        echo -e "  ${YELLOW}⚠️${NC}  Observability posture: WIRED but no usable signal (fake-wired)"
        advisory_count=$((advisory_count + 1)) ;;
      UNSUPPORTED-SCHEMA*)
        echo -e "  ${YELLOW}⚠️${NC}  Observability posture: unsupported schemaVersion ${obs_state#UNSUPPORTED-SCHEMA|}"
        advisory_count=$((advisory_count + 1)) ;;
      INVALID-POSTURE*)
        echo -e "  ${YELLOW}⚠️${NC}  Observability posture: invalid value ${obs_state#INVALID-POSTURE|}"
        advisory_count=$((advisory_count + 1)) ;;
      MALFORMED-YAML)
        echo -e "  ${YELLOW}⚠️${NC}  Observability posture: project config YAML is malformed"
        advisory_count=$((advisory_count + 1)) ;;
      *)
        echo -e "  ${CYAN}ℹ️${NC}  Observability posture: UNAVAILABLE (yq parser not installed)" ;;
    esac
  fi

  # Agent runtime assumption (IMP-027 SCOPE-1c / G064). Bubbles' direct-authorized-
  # runner model assumes the VS Code default: subagents cannot invoke further
  # subagents. Enabling chat.subagents.allowInvocationsFromSubagents raises the
  # nesting limit to depth 5, at which point nested runner dispatch becomes
  # POSSIBLE and G064 degrades from structurally-impossible to convention-only.
  # The setting is operator-owned and lives outside the repo, so this is advisory
  # and best-effort: it never changes the pass/fail tally.
  echo ""
  echo -e "${BOLD}Agent Runtime Assumptions${NC}"
  echo -e "${DIM}Advisory only — Bubbles assumes the VS Code depth-1 subagent default (G064). Operator-owned editor setting; never changes doctor's exit code.${NC}"
  echo ""

  local nesting_setting='chat.subagents.allowInvocationsFromSubagents'
  local nesting_hit=''
  local settings_candidate
  # Remote/WSL/Codespaces keeps USER settings under .vscode-server/data/User.
  # Scanning only .../data/Machine there reports "not enabled" no matter what the
  # operator set, which is worse than not reporting at all: it is cited as
  # evidence the setting is off.
  for settings_candidate in \
    "$HOME/.config/Code/User/settings.json" \
    "$HOME/.config/Code - Insiders/User/settings.json" \
    "$HOME/Library/Application Support/Code/User/settings.json" \
    "$HOME/.vscode-server/data/User/settings.json" \
    "$HOME/.vscode-server/data/Machine/settings.json" \
    "$HOME/.vscode-server-insiders/data/User/settings.json" \
    "$HOME/.vscode-server-insiders/data/Machine/settings.json" \
    "$REPO_ROOT/.vscode/settings.json"; do
    [[ -f "$settings_candidate" ]] || continue
    if grep -qE "\"${nesting_setting}\"[[:space:]]*:[[:space:]]*true" "$settings_candidate" 2>/dev/null; then
      nesting_hit="$settings_candidate"
      break
    fi
  done

  if [[ -n "$nesting_hit" ]]; then
    echo -e "  ${YELLOW}⚠️${NC}  Nested subagents ENABLED in ${nesting_hit/#$HOME/\~}"
    echo -e "     ${DIM}G064 is no longer structurally enforced; the frontmatter allowlist is the only remaining mechanical defense.${NC}"
    advisory_count=$((advisory_count + 1))
  else
    echo -e "  ${GREEN}✅${NC} Subagent nesting: depth-1 default assumed (${nesting_setting} not enabled in scanned settings)"
  fi

  echo ""
  echo -e "${BOLD}Result: $passed passed, $failed failed, $advisory_count advisory"
  if [[ "$healed" -gt 0 ]]; then
    echo -e "  🔧 Auto-healed $healed issue(s)${NC}"
  fi
  echo ""

  [[ "$failed" -eq 0 ]]
}

cmd_hooks() {
  local subcmd="${1:-status}"
  shift 2>/dev/null || true

  local hooks_json="$FRAMEWORK_DIR/hooks.json"
  local git_hooks_dir
  git_hooks_dir="$(cd "$REPO_ROOT" && git rev-parse --git-dir 2>/dev/null)/hooks"

  case "$subcmd" in
    catalog)
      echo "Built-in hooks available:"
      echo "  artifact-lint       pre-commit   Fast artifact lint on staged spec files"
      echo "  agnosticity-lint    pre-commit   Portable Bubbles drift check on staged files"
      echo "  pii-scan            pre-commit   PII & secret scan via gitleaks + machine-local tokens"
      echo "  guard-changed-done-specs  pre-push     Current-policy guard on changed done specs"
      echo "  agnosticity-full    pre-push     Full portable Bubbles drift check"
      echo "  reality-scan        pre-push     Implementation reality scan on changed specs"
      ;;

    list)
      if [[ -f "$hooks_json" ]]; then
        echo "Installed hooks (from hooks.json):"
        cat "$hooks_json"
      else
        echo "No hooks installed. Run: bubbles hooks install --all"
      fi
      ;;

    install)
      require_framework_repo_for_hooks
      mkdir -p "$(dirname "$hooks_json")"
      local hook_name="${1:-}"

      if [[ "$hook_name" == "--all" || -z "$hook_name" ]]; then
        # Install all built-in hooks.
        #
        # MERGE rather than overwrite. This block used to `cat >` a hardcoded
        # document containing only pre-commit and pre-push, which silently
        # DELETED every other registered hook class — observed deregistering
        # "pre-tool" (pre-tool-risk-gate), removing a real-time risk gate with
        # no warning. Built-ins stay authoritative for their OWN keys; keys this
        # installer does not own are preserved untouched.
        local builtin_hooks_json
        builtin_hooks_json='{
  "pre-commit": [
    {"name": "artifact-lint", "type": "builtin"},
    {"name": "agnosticity-lint", "type": "builtin"},
    {"name": "pii-scan", "type": "builtin"}
  ],
  "pre-push": [
    {"name": "agnosticity-full", "type": "builtin"},
    {"name": "guard-changed-done-specs", "type": "builtin"},
    {"name": "reality-scan", "type": "builtin"}
  ]
}'
        if command -v python3 >/dev/null 2>&1; then
          BUBBLES_HOOKS_JSON_PATH="$hooks_json" \
          BUBBLES_BUILTIN_HOOKS="$builtin_hooks_json" \
          python3 - <<'HOOKMERGE'
import json, os

path = os.environ["BUBBLES_HOOKS_JSON_PATH"]
builtin = json.loads(os.environ["BUBBLES_BUILTIN_HOOKS"])

existing = {}
if os.path.isfile(path):
    try:
        with open(path, "r", encoding="utf-8") as handle:
            loaded = json.load(handle)
        if isinstance(loaded, dict):
            existing = loaded
    except (OSError, ValueError):
        existing = {}

# Existing first so unowned keys keep their original position; built-ins then
# overwrite only the keys this installer owns.
merged = dict(existing)
merged.update(builtin)

# No-op when nothing changes, so a repeat install leaves the file byte-identical
# instead of reflowing it. Rewriting an unchanged file produces diff churn that
# hides the one install that DID change something.
if merged == existing:
    raise SystemExit(0)

with open(path, "w", encoding="utf-8") as handle:
    json.dump(merged, handle, indent=2)
    handle.write("\n")
HOOKMERGE
        else
          printf '%s\n' "$builtin_hooks_json" > "$hooks_json"
        fi
        _regenerate_hooks "$hooks_json" "$git_hooks_dir"
        # Re-append the maintainer framework guard.
        #
        # _regenerate_hooks rewrites pre-push from scratch, which WIPES the block
        # appended by install-bubbles-hooks.sh (framework-validate +
        # release-check). Losing it silently downgrades push protection to the
        # generic downstream set, so a framework-source push can land without
        # full validation. install-bubbles-hooks.sh is idempotent and appends.
        if [[ -f "$FRAMEWORK_DIR/scripts/install-bubbles-hooks.sh" ]]; then
          bash "$FRAMEWORK_DIR/scripts/install-bubbles-hooks.sh" >/dev/null 2>&1 \
            || echo "⚠️  could not re-append the framework-validate guard; run: bash $FRAMEWORK_DIR/scripts/install-bubbles-hooks.sh" >&2
        fi
        echo "✅ All built-in hooks installed"
      else
        echo "Installing single hook: $hook_name (add to hooks.json manually for now)"
      fi
      ;;

    uninstall)
      require_framework_repo_for_hooks
      local removed_any="false"
      for ht in pre-commit pre-push; do
        if [[ -x "$git_hooks_dir/$ht" ]] && grep -q 'Generated by: bubbles.sh hooks install' "$git_hooks_dir/$ht" 2>/dev/null; then
          rm -f "$git_hooks_dir/$ht"
          echo "Removed Bubbles-managed $ht hook"
          removed_any="true"
        fi
      done
      if [[ -f "$hooks_json" ]]; then
        rm -f "$hooks_json"
        echo "Removed $hooks_json"
        removed_any="true"
      fi
      if [[ "$removed_any" == "false" ]]; then
        echo "No Bubbles-managed hooks found to uninstall."
      fi
      ;;

    add)
      local hook_type="${1:?Usage: bubbles hooks add <pre-commit|pre-push> <script> --name <name>}"
      local script="${2:?Missing script path}"
      local name=""
      shift 2
      while [[ $# -gt 0 ]]; do
        case "$1" in
          --name) name="$2"; shift 2 ;;
          *) shift ;;
        esac
      done
      [[ -z "$name" ]] && name=$(basename "$script" .sh)
      echo "Added custom hook: $name ($hook_type → $script)"
      echo "Note: Manually add to $hooks_json and run: bubbles hooks install"
      ;;

    remove)
      echo "Remove hook: $1 (manually edit $hooks_json and run: bubbles hooks install)"
      ;;

    run)
      local hook_type="${1:-pre-push}"
      if [[ -x "$git_hooks_dir/$hook_type" ]]; then
        echo "Running $hook_type hook..."
        bash "$git_hooks_dir/$hook_type"
      else
        echo "No $hook_type hook installed."
      fi
      ;;

    status)
      echo "Git hooks directory: $git_hooks_dir"
      for ht in pre-commit pre-push; do
        if [[ -x "$git_hooks_dir/$ht" ]] && grep -q 'Generated by.*bubbles' "$git_hooks_dir/$ht" 2>/dev/null; then
          echo "  $ht: ✅ installed (Bubbles-managed)"
        elif [[ -x "$git_hooks_dir/$ht" ]]; then
          echo "  $ht: ⚠️  installed (NOT Bubbles-managed)"
        else
          echo "  $ht: ❌ not installed"
        fi
      done
      ;;

    *) die "Unknown hooks subcommand: $subcmd. Try: catalog, list, install, uninstall, add, remove, run, status" ;;
  esac
}

_regenerate_hooks() {
  local hooks_json="$1" git_hooks_dir="$2"
  mkdir -p "$git_hooks_dir"

  # Generate pre-commit hook
  cat > "$git_hooks_dir/pre-commit" << 'PCHOOK'
#!/usr/bin/env bash
# Generated by: bubbles.sh hooks install
set -uo pipefail
failed=0
echo "🫧 Bubbles pre-commit: checking portable surfaces for drift..."
bash bubbles/scripts/agnosticity-lint.sh --staged || failed=1
if [[ -f bubbles/scripts/pii-scan.sh ]]; then
  echo "🫧 Bubbles pre-commit: PII & secret scan on staged content..."
  bash bubbles/scripts/pii-scan.sh || failed=1
fi
if git diff --cached --name-only | grep -q '^specs/'; then
  echo "🫧 Bubbles pre-commit: artifact lint on staged specs..."
  for spec_dir in $(git diff --cached --name-only | grep '^specs/' | sed 's|/[^/]*$||' | sort -u); do
    if [[ -d "$spec_dir" && -f "$spec_dir/state.json" ]]; then
      bash bubbles/scripts/artifact-lint.sh "$spec_dir" --quick || failed=1
      status=$(grep -o '"status"[[:space:]]*:[[:space:]]*"[^"]*"' "$spec_dir/state.json" | head -1 | sed 's/.*"\([^"]*\)"$/\1/')
      if [[ "$status" == "done" ]]; then
        bash bubbles/scripts/state-transition-guard.sh "$spec_dir" || failed=1
      fi
    fi
  done
fi
# Release-manifest freshness (framework-source trees only).
#
# The manifest pins a sha256 of each managed file's POST-change content, and
# `install provenance` + `trust doctor` both verify against it. Committing a
# managed file without regenerating therefore does not merely warn — it makes
# the branch unpushable for EVERY session, and the failure surfaces at someone
# else's pre-push 20+ minutes later rather than at the author's commit.
#
# Fires only when a manifest-managed file is staged AND the manifest is not,
# which is exactly that failure mode and nothing else. Unrelated dirty managed
# files in the working tree do not trip it, so there are no false positives.
# The -f guard keeps this inert in downstream installs, which have no
# bubbles/release-manifest.json at this path.
if [[ -f bubbles/release-manifest.json ]]; then
  staged_files="$(git diff --cached --name-only)"
  if ! printf '%s\n' "$staged_files" | grep -qx 'bubbles/release-manifest.json'; then
    while IFS= read -r staged_file; do
      [[ -n "$staged_file" ]] || continue
      if grep -qF "\"path\": \"$staged_file\"" bubbles/release-manifest.json 2>/dev/null; then
        echo "🫧 Bubbles pre-commit: release manifest freshness..."
        echo "❌ $staged_file is manifest-managed but bubbles/release-manifest.json is not staged." >&2
        echo "   The manifest pins a checksum of this file's new content." >&2
        echo "   Run:  bash bubbles/scripts/generate-release-manifest.sh" >&2
        echo "   Then: git add bubbles/release-manifest.json" >&2
        failed=1
        break
      fi
    done <<< "$staged_files"
  fi
fi
exit $failed
PCHOOK
  chmod +x "$git_hooks_dir/pre-commit"

  # Generate pre-push hook
  cat > "$git_hooks_dir/pre-push" << 'PPHOOK'
#!/usr/bin/env bash
# Generated by: bubbles.sh hooks install
set -uo pipefail
push_records="$(cat || true)"
echo "🫧 Bubbles pre-push: validating changed specs and changed done specs..."
failed=0
bash bubbles/scripts/agnosticity-lint.sh || failed=1

changed_spec_dirs=()

append_changed_spec_dir() {
  local changed_path="$1"
  local prefix
  local spec_name
  local candidate
  local existing

  [[ "$changed_path" == specs/* ]] || return 0
  IFS='/' read -r prefix spec_name _ <<< "$changed_path"
  [[ "$prefix" == "specs" && -n "$spec_name" ]] || return 0

  candidate="specs/$spec_name"
  [[ -f "$candidate/state.json" ]] || return 0

  for existing in "${changed_spec_dirs[@]}"; do
    [[ "$existing" == "$candidate" ]] && return 0
  done

  changed_spec_dirs+=("$candidate")
}

collect_changed_paths() {
  local changed_path
  while IFS= read -r changed_path; do
    [[ -n "$changed_path" ]] || continue
    append_changed_spec_dir "$changed_path"
  done < <("$@")
}

zero_sha() {
  [[ "$1" =~ ^0+$ ]]
}

if [[ -n "$push_records" ]]; then
  while read -r local_ref local_sha remote_ref remote_sha; do
    [[ -n "${local_ref:-}" && -n "${local_sha:-}" ]] || continue
    if zero_sha "$local_sha"; then
      continue
    fi
    if [[ -n "${remote_sha:-}" ]] && ! zero_sha "$remote_sha"; then
      collect_changed_paths git diff --name-only "$remote_sha..$local_sha" -- 'specs/**'
    else
      collect_changed_paths git diff-tree --no-commit-id --name-only -r "$local_sha" -- 'specs/**'
    fi
  done <<< "$push_records"
fi

collect_changed_paths git diff --name-only --cached -- 'specs/**'
collect_changed_paths git diff --name-only -- 'specs/**'

if [[ "${#changed_spec_dirs[@]}" -gt 0 ]]; then
  if ! bash bubbles/scripts/done-spec-audit.sh --profile changed "${changed_spec_dirs[@]}"; then
    failed=1
  fi
else
  echo "🫧 Bubbles pre-push: no changed spec directories detected."
fi

[[ $failed -ne 0 ]] && { echo "❌ Pre-push blocked."; exit 1; }
echo "✅ Changed spec validation complete."
PPHOOK
  chmod +x "$git_hooks_dir/pre-push"
}

cmd_project() {
  local subcmd="${1:-}"
  shift 2>/dev/null || true
  local project_yaml="$REPO_ROOT/.github/bubbles-project.yaml"

  case "$subcmd" in
    ""|gates)
      local gates_subcmd="${1:-list}"
      shift 2>/dev/null || true

      case "$gates_subcmd" in
        list|"")
          if [[ -f "$project_yaml" ]]; then
            echo "Project-defined gates (from .github/bubbles-project.yaml):"
            grep -E '^\s+\S+:$|script:|blocking:|description:' "$project_yaml" 2>/dev/null || echo "  (none)"
          else
            echo "No project gates defined. Create .github/bubbles-project.yaml to add custom gates."
          fi
          ;;
        add)
          local name="${1:?Usage: bubbles project gates add <name> --script <path> [--blocking] [--description <desc>]}"
          shift
          local script="" blocking="false" description=""
          while [[ $# -gt 0 ]]; do
            case "$1" in
              --script) script="$2"; shift 2 ;;
              --blocking) blocking="true"; shift ;;
              --description) description="$2"; shift 2 ;;
              *) shift ;;
            esac
          done
          [[ -z "$script" ]] && die "Missing --script argument"

          if [[ ! -f "$project_yaml" ]]; then
            echo "gates:" > "$project_yaml"
          fi

          cat >> "$project_yaml" << GATEEOF
  $name:
    script: $script
    blocking: $blocking
    description: $description
GATEEOF
          echo "✅ Added gate: $name → $script (blocking=$blocking)"
          ;;
        remove)
          echo "Remove gate: $1 (manually edit $project_yaml for now)"
          ;;
        test)
          local name="${1:?Usage: bubbles project gates test <name>}"
          local spath
          spath=$(grep -A2 "^  ${name}:" "$project_yaml" | grep 'script:' | sed 's/.*script:\s*//' | tr -d '[:space:]')
          if [[ -n "$spath" && -x "$REPO_ROOT/.github/$spath" ]]; then
            echo "Testing gate: $name ($spath)..."
            bash "$REPO_ROOT/.github/$spath" && echo "✅ PASSED" || echo "❌ FAILED"
          else
            die "Gate script not found or not executable: $spath"
          fi
          ;;
        *) die "Unknown gates subcommand: $gates_subcmd" ;;
      esac
      ;;
    setup)
      # Analyze project and generate/update bubbles-project.yaml scans section
      local setup_script="$SCRIPT_DIR/project-scan-setup.sh"
      local proj_root
      proj_root="$(cd "$SCRIPT_DIR/../../.." && pwd)"
      if [[ -f "$setup_script" ]]; then
        (cd "$proj_root" && bash "$setup_script" "$@")
      else
        die "Setup script not found: $setup_script"
      fi
      ;;
    *) die "Unknown project subcommand: $subcmd. Try: gates, setup" ;;
  esac
}

cmd_runtime() {
  bash "$SCRIPT_DIR/runtime-leases.sh" "$@"
}

cmd_policy() {
  local subcmd="${1:-status}"
  shift || true
  local adoption_profile_label=''
  local adoption_profile_summary=''
  local adoption_profile_invariant=''

  load_control_plane_config
  adoption_profile_label="$(adoption_profile_value "$CFG_ADOPTION_PROFILE" label)"
  adoption_profile_summary="$(adoption_profile_value "$CFG_ADOPTION_PROFILE" bootstrapSummary)"
  adoption_profile_invariant="$(adoption_profile_value "$CFG_ADOPTION_PROFILE" governanceInvariant)"

  case "$subcmd" in
    status)
      echo "Control-plane policy registry: $CONTROL_PLANE_CONFIG"
      echo ""
      if [[ -n "$adoption_profile_label" ]]; then
        echo "Adoption profile: $adoption_profile_label ($CFG_ADOPTION_PROFILE)"
      else
        echo "Adoption profile: $CFG_ADOPTION_PROFILE"
      fi
      [[ -n "$adoption_profile_summary" ]] && echo "  summary = $adoption_profile_summary"
      [[ -n "$adoption_profile_invariant" ]] && echo "  governanceInvariant = $adoption_profile_invariant"
      echo ""
      echo "Defaults:"
      echo "  grill.mode = $CFG_GRILL_MODE (source=$CFG_GRILL_SOURCE)"
      echo "  tdd.mode = $CFG_TDD_MODE (source=$CFG_TDD_SOURCE)"
      echo "  autoCommit.mode = $CFG_AUTOCOMMIT_MODE (source=$CFG_AUTOCOMMIT_SOURCE)"
      echo "  lockdown.default = $CFG_LOCKDOWN_DEFAULT (source=$CFG_LOCKDOWN_SOURCE)"
      echo "  lockdown.requireGrillForInvalidation = $CFG_LOCKDOWN_REQUIRE_GRILL"
      echo "  regression.immutability = $CFG_REGRESSION_IMMUTABILITY (source=$CFG_REGRESSION_SOURCE)"
      echo "  validation.certificationRequired = $CFG_VALIDATION_CERT_REQUIRED (source=$CFG_VALIDATION_SOURCE)"
      echo "  runtime.leaseTtlMinutes = $CFG_RUNTIME_LEASE_TTL_MINUTES (source=$CFG_RUNTIME_SOURCE)"
      echo "  runtime.staleAfterMinutes = $CFG_RUNTIME_STALE_AFTER_MINUTES"
      echo "  runtime.reusePolicy = $CFG_RUNTIME_REUSE_POLICY"
      echo ""
      echo "Workflow-forced overrides:"
      echo "  bugfix-fastlane.tdd.mode = scenario-first (source=workflow-forced)"
      echo "  chaos-hardening.tdd.mode = scenario-first (source=workflow-forced)"
      echo ""
      echo "Auxiliary settings:"
      echo "  metrics.enabled = $CFG_METRICS_ENABLED"
      echo "  metrics.activityTrackingEnabled = $CFG_ACTIVITY_TRACKING_ENABLED"
      ;;
    get)
      local path="${1:-}"
      [[ -n "$path" ]] || die "Usage: bubbles policy get <path>"
      if ! read_control_plane_setting "$path"; then
        die "Unknown policy path: $path"
      fi
      echo ""
      ;;
    set)
      local path="${1:-}"
      local value="${2:-}"
      local source="repo-default"

      [[ -n "$path" && -n "$value" ]] || die "Usage: bubbles policy set <path> <value> [--source <provenance>]"
      shift 2
      while [[ $# -gt 0 ]]; do
        case "$1" in
          --source)
            shift
            [[ $# -gt 0 ]] || die "Missing value after --source"
            source="$1"
            ;;
          *) die "Unknown option for bubbles policy set: $1" ;;
        esac
        shift
      done

      validate_policy_value "$path" "$value"
      validate_policy_source "$source"

      write_control_plane_setting "$path" "$value"
      case "$path" in
        grill.mode) CFG_GRILL_SOURCE="$source" ;;
        tdd.mode) CFG_TDD_SOURCE="$source" ;;
        autoCommit.mode) CFG_AUTOCOMMIT_SOURCE="$source" ;;
        lockdown.default|lockdown.requireGrillForInvalidation) CFG_LOCKDOWN_SOURCE="$source" ;;
        regression.immutability) CFG_REGRESSION_SOURCE="$source" ;;
        validation.certificationRequired) CFG_VALIDATION_SOURCE="$source" ;;
        runtime.leaseTtlMinutes|runtime.staleAfterMinutes|runtime.reusePolicy) CFG_RUNTIME_SOURCE="$source" ;;
      esac
      save_control_plane_config
      echo "✅ Updated $path = $value"
      ;;
    reset)
      local path="${1:-}"

      if [[ -z "$path" ]]; then
        ensure_control_plane_config
        default_control_plane_config > "$CONTROL_PLANE_CONFIG"
        echo "✅ Reset control-plane policy registry to defaults"
        return 0
      fi

      default_value="$(default_value_for_policy_path "$path" || true)"
      [[ -n "$default_value" ]] || die "Unknown policy path: $path"

      validate_policy_value "$path" "$default_value"
      write_control_plane_setting "$path" "$default_value"
      case "$path" in
        grill.mode|grill.source) CFG_GRILL_SOURCE="repo-default" ;;
        tdd.mode|tdd.source) CFG_TDD_SOURCE="repo-default" ;;
        autoCommit.mode|autoCommit.source) CFG_AUTOCOMMIT_SOURCE="repo-default" ;;
        lockdown.default|lockdown.requireGrillForInvalidation|lockdown.source) CFG_LOCKDOWN_SOURCE="repo-default" ;;
        regression.immutability|regression.source) CFG_REGRESSION_SOURCE="repo-default" ;;
        validation.certificationRequired|validation.source) CFG_VALIDATION_SOURCE="repo-default" ;;
        runtime.leaseTtlMinutes|runtime.staleAfterMinutes|runtime.reusePolicy|runtime.source) CFG_RUNTIME_SOURCE="repo-default" ;;
      esac
      save_control_plane_config
      echo "✅ Reset $path to $(read_control_plane_setting "$path")"
      ;;
    *)
      die "Unknown policy subcommand: $subcmd. Try: status, get, set, reset"
      ;;
  esac
}

cmd_metrics() {
  local subcmd="${1:-status}"
  load_control_plane_config

  case "$subcmd" in
    enable)
      CFG_METRICS_ENABLED="true"
      save_control_plane_config
      echo "✅ Metrics enabled. Events will be logged to $CONTROL_PLANE_METRICS_FILE"
      ;;
    disable)
      CFG_METRICS_ENABLED="false"
      CFG_ACTIVITY_TRACKING_ENABLED="false"
      save_control_plane_config
      echo "✅ Metrics disabled. Existing data preserved."
      ;;
    activity-enable)
      CFG_METRICS_ENABLED="true"
      CFG_ACTIVITY_TRACKING_ENABLED="true"
      save_control_plane_config
      echo "✅ Activity tracking enabled. Metrics events will be logged to $CONTROL_PLANE_METRICS_FILE and activity snapshots to $CONTROL_PLANE_ACTIVITY_FILE"
      ;;
    activity-disable)
      CFG_ACTIVITY_TRACKING_ENABLED="false"
      save_control_plane_config
      echo "✅ Activity tracking disabled. Existing activity data preserved."
      ;;
    status)
      if [[ "$CFG_METRICS_ENABLED" == "true" ]]; then
        local count=0 activity_count=0
        [[ -f "$CONTROL_PLANE_METRICS_FILE" ]] && count=$(wc -l < "$CONTROL_PLANE_METRICS_FILE")
        [[ -f "$CONTROL_PLANE_ACTIVITY_FILE" ]] && activity_count=$(wc -l < "$CONTROL_PLANE_ACTIVITY_FILE")
        echo "Metrics: ENABLED ($count events collected)"
        if [[ "$CFG_ACTIVITY_TRACKING_ENABLED" == "true" ]]; then
          echo "Activity tracking: ENABLED ($activity_count records collected)"
        else
          echo "Activity tracking: DISABLED (run: bubbles metrics activity-enable)"
        fi
      else
        echo "Metrics: DISABLED (run: bubbles metrics enable)"
      fi
      ;;
    summary)
      if [[ ! -f "$CONTROL_PLANE_METRICS_FILE" ]]; then
        echo "No metrics data. Enable with: bubbles metrics enable"
        return
      fi
      echo "Metrics Summary:"
      echo "  Total events: $(wc -l < "$CONTROL_PLANE_METRICS_FILE")"
      # IMP-044 SCOPE-1. These two counters look for event types nothing emits.
      # They are kept and labelled honestly rather than deleted, so a reader can
      # see the plane is empty instead of assuming it was never consulted.
      local gate_checks phase_completions
      gate_checks="$(grep -c '"type":"gate_check"' "$CONTROL_PLANE_METRICS_FILE" 2>/dev/null || true)"
      phase_completions="$(grep -c '"type":"phase_complete"' "$CONTROL_PLANE_METRICS_FILE" 2>/dev/null || true)"
      gate_checks="${gate_checks:-0}"
      phase_completions="${phase_completions:-0}"
      echo "  gate_check events in this plane: $gate_checks (gate history lives in the gate-hit store; see: metrics gates)"
      echo "  phase_complete events in this plane: $phase_completions (agent history lives in state.json executionHistory; see: metrics agents)"
      if [[ -f "$CONTROL_PLANE_ACTIVITY_FILE" ]]; then
        local activity_total command_invocations avg_duration
        activity_total="$(wc -l < "$CONTROL_PLANE_ACTIVITY_FILE")"
        command_invocations="$(grep -c '"command":' "$CONTROL_PLANE_ACTIVITY_FILE" 2>/dev/null || true)"
        avg_duration="$(awk -F'"durationMs":' 'NF > 1 { split($2, rest, ","); sum += rest[1]; count += 1 } END { if (count == 0) { print 0 } else { printf "%d", sum / count } }' "$CONTROL_PLANE_ACTIVITY_FILE")"
        echo "  CLI activity records: $activity_total"
        echo "  CLI invocations tracked: ${command_invocations:-0}"
        echo "  Avg CLI invocation duration: ${avg_duration}ms"
      fi
      ;;
    gates)
      # IMP-044 SCOPE-1 (REG-13). This used to grep events.jsonl for
      # `"type":"gate_check"` records, which nothing has ever written, so it
      # reported "No data." forever while .specify/runtime/gate-hits.jsonl was
      # full of per-gate outcomes. Read the populated store instead of
      # backfilling the empty one.
      local gate_hit_log="$SCRIPT_DIR/gate-hit-log.sh"
      if [[ ! -x "$gate_hit_log" ]]; then
        echo "gate-hit-log.sh unavailable — gate telemetry cannot be read."
        return 1
      fi
      # Drop the `gates` subcommand itself before forwarding the remaining
      # flags, so `metrics gates --all-classes` reaches the report intact.
      shift || true
      bash "$gate_hit_log" report --repo-root "$REPO_ROOT" "$@"
      ;;
    agents)
      # IMP-044 SCOPE-1 (REG-13). `"type":"phase_complete"` is likewise never
      # written. state.json executionHistory is the only place agent identity
      # per phase actually exists, and bubbles.retro already reads it this way.
      if ! command -v python3 >/dev/null 2>&1; then
        echo "python3 is required to read agent history from state.json executionHistory."
        return 2
      fi
      echo "Agent invocations (from state.json executionHistory):"
      BUBBLES_SPECS_ROOT="$REPO_ROOT/specs" python3 - <<'PY'
import json, os, pathlib, collections

specs_root = pathlib.Path(os.environ['BUBBLES_SPECS_ROOT'])
counts = collections.Counter()
scanned = 0
if specs_root.is_dir():
    for state_path in sorted(specs_root.glob('*/state.json')):
        try:
            with state_path.open() as fh:
                doc = json.load(fh)
        except (OSError, json.JSONDecodeError):
            continue
        scanned += 1
        history = doc.get('executionHistory')
        if not isinstance(history, list):
            continue
        for entry in history:
            if isinstance(entry, dict) and isinstance(entry.get('agent'), str):
                counts[entry['agent']] += 1

if not counts:
    print(f"  No agent invocations recorded across {scanned} spec state file(s).")
else:
    for agent, count in counts.most_common():
        print(f"  {count:>6}  {agent}")
    print(f"  --- {scanned} spec state file(s) scanned")
PY
      ;;
    *) die "Unknown metrics subcommand: $subcmd. Try: enable, disable, activity-enable, activity-disable, status, summary, gates, agents" ;;
  esac
}

lesson_source_file() {
  local relative_path="$1"
  local current_path="$REPO_ROOT"
  local component=""
  local -a components=()

  [[ -n "$relative_path" && "$relative_path" != /* ]] || return 1
  IFS='/' read -r -a components <<< "$relative_path"
  [[ "${#components[@]}" -gt 0 ]] || return 1
  for component in "${components[@]}"; do
    [[ -n "$component" && "$component" != "." && "$component" != ".." ]] || return 1
    current_path="$current_path/$component"
    [[ ! -L "$current_path" ]] || return 1
  done
  [[ -f "$current_path" ]] || return 1
  printf '%s' "$current_path"
}

lesson_metadata_json() {
  local lesson_id="$1"
  local captured_at="$2"
  local repository_alias="$3"
  local review_state="$4"
  local source_path="$5"
  local source_selector="$6"
  local source_digest="$7"

  command -v python3 >/dev/null 2>&1 || die "lessons add requires python3 to encode lesson metadata"
  python3 -c '
import json
import sys

lesson_id, captured_at, repository_alias, review_state, source_path, source_selector, source_digest = sys.argv[1:]
source_anchor = None
if source_path:
    source_anchor = {
        "contentDigest": source_digest,
        "observedAt": captured_at,
        "relativePath": source_path,
        "selector": source_selector,
    }
metadata = {
    "capturedAt": captured_at,
    "lessonId": lesson_id,
    "repositoryAlias": repository_alias or None,
    "reviewState": review_state,
    "schemaVersion": 1,
    "sourceAnchor": source_anchor,
}
print(json.dumps(metadata, ensure_ascii=True, separators=(",", ":"), sort_keys=True))
' "$lesson_id" "$captured_at" "$repository_alias" "$review_state" \
    "$source_path" "$source_selector" "$source_digest"
}

# IMP-043 SCOPE-3. `workflows.yaml` declared `lessonsMemory.maxLines` and nothing
# read it, while this file hardcoded 150 twice. A declared limit no code consults
# is a claim, not a setting. Reads the registry, falls back to 150 only when the
# key is genuinely absent.
bubbles_lessons_max_lines() {
  local workflows="$REPO_ROOT/bubbles/workflows.yaml"
  [[ -f "$workflows" ]] || workflows="$REPO_ROOT/.github/bubbles/workflows.yaml"
  local declared=""
  if [[ -f "$workflows" ]]; then
    declared="$(awk '
      /^lessonsMemory:/ { inside = 1; next }
      inside && /^[a-zA-Z]/ { inside = 0 }
      inside && /^[[:space:]]+maxLines:[[:space:]]*[0-9]+/ {
        gsub(/[^0-9]/, "", $0); print; exit
      }
    ' "$workflows" 2>/dev/null)"
  fi
  if [[ "$declared" =~ ^[0-9]+$ ]] && [[ "$declared" -gt 0 ]]; then
    printf '%s' "$declared"
  else
    printf '150'
  fi
}

bubbles_lessons_compact() {
  local lessons_file="$1" verbosity="${2:-verbose}" keep
  keep="$(bubbles_lessons_max_lines)"
  if [[ ! -f "$lessons_file" ]]; then
    [[ "$verbosity" == "verbose" ]] && echo "No lessons file found."
    return 0
  fi
  local line_count
  line_count=$(wc -l < "$lessons_file" | tr -d ' ')
  if [[ "$line_count" -gt "$keep" ]]; then
    local archive_file="$REPO_ROOT/.specify/memory/lessons-archive.md"
    local cut_at=$((line_count - keep))
    head -n "$cut_at" "$lessons_file" >> "$archive_file"
    tail -n "$keep" "$lessons_file" > "$lessons_file.tmp"
    mv "$lessons_file.tmp" "$lessons_file"
    echo "✅ Archived $cut_at line(s) to lessons-archive.md. Kept $keep."
  elif [[ "$verbosity" == "verbose" ]]; then
    echo "✅ File is under $keep lines, no compaction needed."
  fi
  return 0
}

# IMP-043 SCOPE-5. The recall index was never synchronized by anything, so no
# repository could reach the opt-in state even after enabling the adapter.
# Capture is the exact moment new recallable content appears, and `lessons add`
# is already classified an owned mutation, so syncing here keeps `recall search`
# read-only rather than turning a read into a write.
#
# Silent and best-effort: `none` is the shipped default and stays correct, and a
# sync failure must never fail the lesson that was already written.
bubbles_lessons_sync_recall() {
  local recall="$SCRIPT_DIR/experience-recall.sh"
  local resolver="$SCRIPT_DIR/experience-recall-resolve.sh"
  [[ -x "$recall" && -x "$resolver" ]] || return 0
  local adapter_line
  adapter_line="$(bash "$resolver" --names-only 2>/dev/null || true)"
  case "$adapter_line" in
    *adapter=none* | '') return 0 ;;
  esac
  bash "$recall" sync >/dev/null 2>&1 || true
  return 0
}

cmd_lessons() {
  local lessons_file="$REPO_ROOT/.specify/memory/lessons.md"
  local subcmd="${1:-}"

  case "$subcmd" in
    add)
      shift
      local problem="" root_cause="" fix="" applies_when="" flag=""
      local repository_alias="" source_path="" source_selector="" review_state=""
      while [[ $# -gt 0 ]]; do
        flag="$1"
        case "$flag" in
          --problem|--root-cause|--fix|--applies-when|--repository-alias|--source-path|--source-selector|--review-state)
            # Guard the value BEFORE shifting: `shift 2` with one argument left
            # fails without shifting, which would spin this loop forever.
            if [[ $# -lt 2 ]]; then
              die "lessons add: $flag requires a value"
            fi
            case "$flag" in
              --problem) problem="$2" ;;
              --root-cause) root_cause="$2" ;;
              --fix) fix="$2" ;;
              --applies-when) applies_when="$2" ;;
              --repository-alias) repository_alias="$2" ;;
              --source-path) source_path="$2" ;;
              --source-selector) source_selector="$2" ;;
              --review-state) review_state="$2" ;;
            esac
            shift 2
            ;;
          *) die "Unknown lessons add option: $flag. Expected the four lesson fields and optional source metadata" ;;
        esac
      done
      if [[ -z "$problem" || -z "$root_cause" || -z "$fix" || -z "$applies_when" ]]; then
        die "lessons add requires all four fields: --problem, --root-cause, --fix, --applies-when"
      fi
      if [[ "$problem$root_cause$fix$applies_when" == *"<!-- bubbles-lesson-meta:"* ]]; then
        die "lessons add field values must not contain the reserved lesson metadata marker"
      fi

      local source_group_count=0
      [[ -n "$repository_alias" ]] && source_group_count=$((source_group_count + 1))
      [[ -n "$source_path" ]] && source_group_count=$((source_group_count + 1))
      [[ -n "$source_selector" ]] && source_group_count=$((source_group_count + 1))
      [[ -n "$review_state" ]] && source_group_count=$((source_group_count + 1))
      if [[ "$source_group_count" -ne 0 && "$source_group_count" -ne 4 ]]; then
        die "lessons add source metadata requires --repository-alias, --source-path, --source-selector, and --review-state together"
      fi

      local source_digest="" source_abs=""
      if [[ "$source_group_count" -eq 4 ]]; then
        [[ "$repository_alias" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ && "${#repository_alias}" -le 128 ]] ||
          die "lessons add --repository-alias does not satisfy the recall contract"
        [[ "${#source_path}" -le 1024 ]] || die "lessons add --source-path is too long"
        [[ "${#source_selector}" -le 512 ]] || die "lessons add --source-selector is too long"
        case "$review_state" in
          anchored|reviewed) ;;
          *) die "lessons add --review-state must be anchored or reviewed" ;;
        esac
        if ! source_abs="$(lesson_source_file "$source_path")"; then
          die "lessons add --source-path must name a contained regular file without symlink components"
        fi
        [[ "$source_abs" != "$lessons_file" ]] ||
          die "lessons add cannot anchor a lesson to the lessons file being appended"
        source_digest="sha256:$(bubbles_sha256_file "$source_abs")" ||
          die "lessons add could not digest --source-path"
      else
        review_state="unanchored"
      fi

      # One entry is one LINE because the skill-evolution detector clusters per
      # line; splitting the four fields across lines would fragment the cluster.
      local visible_entry identity_material lesson_id captured_at metadata_json entry previous_lessons_digest
      visible_entry="$(printf -- '- problem: %s; root cause: %s; fix: %s; applies when: %s' \
        "$problem" "$root_cause" "$fix" "$applies_when" | tr '\n|' '  ')"
      captured_at="$(bubbles_current_timestamp)"
      if [[ -f "$lessons_file" ]]; then
        previous_lessons_digest="$(bubbles_sha256_file "$lessons_file")" ||
          die "lessons add could not digest the existing lessons file"
      else
        previous_lessons_digest="$(printf '' | bubbles_sha256_stdin)" ||
          die "lessons add could not initialize lesson identity"
      fi
      identity_material="${visible_entry}|${repository_alias}|${source_path}|${source_selector}|${captured_at}|${previous_lessons_digest}"
      lesson_id="lesson-$(printf '%s' "$identity_material" | bubbles_sha256_stdin)" ||
        die "lessons add could not derive a stable lesson id"
      metadata_json="$(lesson_metadata_json "$lesson_id" "$captured_at" "$repository_alias" \
        "$review_state" "$source_path" "$source_selector" "$source_digest")" ||
        die "lessons add could not encode lesson metadata"
      entry="$visible_entry <!-- bubbles-lesson-meta:$metadata_json -->"
      mkdir -p "$(dirname "$lessons_file")"
      if [[ ! -f "$lessons_file" ]]; then
        printf '# Lessons\n\n' > "$lessons_file"
      fi
      printf '%s\n' "$entry" >> "$lessons_file"
      echo "✅ Recorded 1 lesson in .specify/memory/lessons.md"
      # IMP-043 SCOPE-3. Compaction used to hang off `autoCompactTrigger:
      # workflow_start`, an event the framework cannot fire, so it never ran
      # unless a human typed the subcommand. Capture is the moment the file
      # grows, so it is the moment to bound it.
      bubbles_lessons_compact "$lessons_file" quiet
      bubbles_lessons_sync_recall
      ;;
    compact)
      bubbles_lessons_compact "$lessons_file" verbose
      ;;
    --all)
      if [[ -f "$lessons_file" ]]; then
        cat "$lessons_file"
      else
        echo "No lessons recorded yet."
      fi
      ;;
    "")
      if [[ -f "$lessons_file" ]]; then
        tail -50 "$lessons_file"
      else
        echo "No lessons recorded yet."
      fi
      ;;
    *) die "Unknown lessons subcommand: $subcmd. Try: add, compact, --all, or no argument for recent" ;;
  esac
}

cmd_skill_proposals() {
  bash "$SCRIPT_DIR/skill-evolution.sh" "${1:-show}"
}

cmd_recall() {
  bash "$SCRIPT_DIR/experience-recall.sh" "$@"
}

cmd_research() {
  [[ $# -gt 0 ]] || die "research requires a subcommand. Try: status, capabilities, schema, validate-question, plan, run, resume, inspect, validate, publish, bridge, cancel, adapter-disabled, or adapter-local-command"
  local operation="$1"
  shift
  case "$operation" in
    status) operation="check" ;;
    capabilities)
      bash "$SCRIPT_DIR/research-run.sh" capabilities --project-root "$(project_root)" "$@"
      return
      ;;
    check|schema|validate-question|plan|run|resume|inspect|validate|publish|bridge|cancel|adapter-disabled|adapter-local-command) ;;
    *) die "Unknown research subcommand: $operation" ;;
  esac
  bash "$SCRIPT_DIR/research-run.sh" "$operation" "$@"
}

cmd_admission() {
  [[ $# -gt 0 ]] || die "admission requires a subcommand. Try: adapter, usage, evaluate, issue-permit, record-usage, record-intent, record-fact, consume-permit, budget, epoch, or corpus"
  local operation="$1"
  shift
  case "$operation" in
    adapter)
      bash "$SCRIPT_DIR/dispatch-adapter-resolve.sh" --repo-root "$(project_root)" "$@"
      ;;
    usage)
      bash "$SCRIPT_DIR/usage-resolve.sh" --repo-root "$(project_root)" "$@"
      ;;
    evaluate|issue-permit|record-usage|record-intent|record-fact|consume-permit)
      bash "$SCRIPT_DIR/dispatch-admission.sh" "$operation" "$@"
      ;;
    budget)
      bash "$SCRIPT_DIR/goal-budget-ledger.sh" "$@"
      ;;
    epoch)
      bash "$SCRIPT_DIR/session-epoch-authority.sh" "$@"
      ;;
    corpus)
      bash "$SCRIPT_DIR/cost-corpus-evaluate.sh" "$@"
      ;;
    enforce|host-enforce)
      die "admission host-native enforcement is unavailable; use a configured dispatch adapter or the repository-reference admission surface"
      ;;
    *) die "Unknown admission subcommand: $operation" ;;
  esac
}

cmd_profile() {
  if [[ $# -eq 0 ]]; then
    bash "$SCRIPT_DIR/developer-profile.sh" show
  else
    bash "$SCRIPT_DIR/developer-profile.sh" "$@"
  fi
}

cmd_lint_budget() {
  local agents_dir
  agents_dir="$(cd "$SCRIPT_DIR/../.." && pwd)/agents"
  if [[ ! -d "$agents_dir" ]]; then
    agents_dir="$(find_repo_root)/.github/agents"
  fi
  bash "$SCRIPT_DIR/instruction-budget-lint.sh" "$agents_dir" "$@"
}

cmd_upgrade() {
  local target_version="main"
  local dry_run=false
  local local_source=""
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --dry-run)
        dry_run=true
        shift
        ;;
      --local-source)
        local_source="$2"
        shift 2
        ;;
      --help|-h)
        echo "Usage: bubbles upgrade [version] [--dry-run] [--local-source DIR]"
        return 0
        ;;
      --*)
        die "Unknown upgrade option: $1"
        ;;
      *)
        if [[ "$target_version" != "main" ]]; then
          die "Upgrade accepts at most one target version. Got: $target_version and $1"
        fi
        target_version="$1"
        shift
        ;;
    esac
  done

  local repo="pkirsanov/bubbles"
  echo "🫧 Upgrading Bubbles to ${target_version}..."

  if [[ "$dry_run" == "true" ]]; then
    local target_manifest=''
    local cleanup_target_manifest='false'
    local target_mode='remote-ref'
    local target_ref="$target_version"
    local target_sha=''
    local target_dirty='false'
    # shellcheck disable=SC2034  # populated by name via bubbles_read_release_manifest_summary (positional nameref output param)
    local target_version_from_manifest=''
    local target_sha_from_manifest=''
    local target_profiles=''
    local target_interop=''
    local target_managed_count=''
    local current_manifest="$FRAMEWORK_DIR/release-manifest.json"
    local current_provenance="$FRAMEWORK_DIR/.install-source.json"
    local current_version=''
    local current_ref=''
    local current_sha=''
    local current_mode=''
    local current_dirty=''
    local current_version_from_provenance=''
    local current_sha_from_provenance=''
    local current_profiles=''
    local current_interop=''
    local current_managed_count=''
    local write_guard_clean='unknown'
    local project_owned_untouched=''

    if [[ -n "$local_source" ]]; then
      [[ -d "$local_source/bubbles" ]] || die "Local source is missing bubbles/: $local_source"
      target_mode='local-source'
      target_ref="$(bubbles_local_source_ref "$local_source")"
      target_sha="$(bubbles_local_source_sha "$local_source")"
      target_dirty="$(bubbles_local_source_dirty "$local_source")"
      target_manifest="$(mktemp)"
      cleanup_target_manifest='true'
      bash "$local_source/bubbles/scripts/generate-release-manifest.sh" --repo-root "$local_source" --output "$target_manifest"
    elif [[ -n "${BUBBLES_SOURCE_OVERRIDE_DIR:-}" ]]; then
      target_manifest="$BUBBLES_SOURCE_OVERRIDE_DIR/bubbles/release-manifest.json"
      [[ -f "$target_manifest" ]] || die "Source override is missing bubbles/release-manifest.json: $BUBBLES_SOURCE_OVERRIDE_DIR"
      target_sha="$(bubbles_json_string_field "$target_manifest" gitSha)"
    else
      target_manifest="$(mktemp)"
      cleanup_target_manifest='true'
      curl -fsSL "https://raw.githubusercontent.com/${repo}/${target_version}/bubbles/release-manifest.json" -o "$target_manifest" \
        || die "Could not resolve target release manifest for ${target_version}"
      target_sha="$(bubbles_json_string_field "$target_manifest" gitSha)"
    fi

    trap 'if [[ "${cleanup_target_manifest:-false}" == "true" && -n "${target_manifest:-}" ]]; then rm -f "$target_manifest"; fi' RETURN

    bubbles_validate_release_manifest_schema "$target_manifest" 'bubbles upgrade --dry-run target manifest' || return 1

    bubbles_read_release_manifest_summary "$target_manifest" \
      target_version_from_manifest \
      target_sha_from_manifest \
      target_profiles \
      target_interop \
      target_managed_count

    target_sha="${target_sha:-$target_sha_from_manifest}"

    if [[ -f "$current_manifest" ]]; then
      bubbles_validate_release_manifest_schema "$current_manifest" 'bubbles upgrade --dry-run current manifest' || return 1
      bubbles_read_release_manifest_summary "$current_manifest" \
        current_version \
        current_sha \
        current_profiles \
        current_interop \
        current_managed_count
    fi

    if [[ -f "$current_provenance" ]]; then
      bubbles_read_install_provenance_summary "$current_provenance" \
        current_version_from_provenance \
        current_mode \
        current_ref \
        current_sha_from_provenance \
        current_dirty
      current_version="${current_version:-$current_version_from_provenance}"
      current_sha="${current_sha:-$current_sha_from_provenance}"
    fi

    bubbles_fill_unknown_if_empty \
      current_profiles \
      current_interop \
      current_version \
      current_ref \
      current_sha \
      current_mode \
      current_dirty \
      current_managed_count

    if is_framework_repo; then
      write_guard_clean='source-repo'
    elif bash "$SCRIPT_DIR/downstream-framework-write-guard.sh" --quiet >/dev/null 2>&1; then
      write_guard_clean='true'
    else
      write_guard_clean='false'
    fi

    project_owned_untouched="$(bubbles_join_list_items '; ' \
      '.github/copilot-instructions.md' \
      '.specify/memory/constitution.md' \
      '.specify/memory/agents.md' \
      '.github/bubbles-project.yaml' \
      '.github/bubbles/hooks.json')"

    echo "Upgrade trust preview"
    echo "---------------------"
    echo "Current installed trust"
    echo "  Version: ${current_version}"
    echo "  Source ref: ${current_ref}"
    echo "  Source git SHA: ${current_sha}"
    echo "  Install mode: ${current_mode}"
    echo "  Dirty source: ${current_dirty}"
    echo "  Supported profiles: ${current_profiles}"
    echo "  Supported interop sources: ${current_interop}"
    echo "  Managed files in current manifest: ${current_managed_count}"
    echo ""
    echo "Target trust"
    echo "  Target ref: ${target_ref}"
    echo "  Target git SHA: ${target_sha}"
    echo "  Install mode: ${target_mode}"
    echo "  Dirty source: ${target_dirty}"
    echo "  Supported profiles: ${target_profiles}"
    echo "  Supported interop sources: ${target_interop}"
    echo "  Framework-managed files that will be replaced: ${target_managed_count}"
    echo ""
    echo "Project-owned files that will not be touched"
    echo "  ${project_owned_untouched}"
    echo ""
    echo "Trust warnings"

    if [[ ! -f "$current_manifest" || ! -f "$current_provenance" ]]; then
      echo "  - Current install is missing release trust metadata. Rerun install or upgrade before trusting this snapshot."
    fi
    if [[ "$current_dirty" == 'true' ]]; then
      echo "  - Current install came from a dirty local source checkout. Treat it as an unpublished framework snapshot."
    fi
    if [[ "$target_dirty" == 'true' ]]; then
      echo "  - Target local source is dirty. This preview is not equivalent to a clean published release."
    fi
    if [[ "$write_guard_clean" == 'false' ]]; then
      echo "  - Current framework-managed files already drift from the installed snapshot. Run bubbles framework-write-guard before upgrading."
    elif [[ "$write_guard_clean" == 'source-repo' ]]; then
      echo "  - Framework write guard is not applicable in the Bubbles source repo."
    fi
    if [[ "$current_profiles" != "$target_profiles" ]]; then
      echo "  - Supported profile set changes from ${current_profiles} to ${target_profiles}."
    fi
    if [[ "$current_interop" != "$target_interop" ]]; then
      echo "  - Supported interop sources change from ${current_interop} to ${target_interop}."
    fi

    rm -f "$target_manifest"
    trap - RETURN
    return
  fi

  # Download and run install.sh. cli.sh runs `set -uo pipefail` WITHOUT `-e`, so a
  # failed install does NOT abort this function on its own; each branch's exit
  # status MUST be captured explicitly (IMP-102 SCOPE-6). Without this, a broken
  # install fell through to the unconditional "✅ Upgrade complete." + `fun_summary
  # pass` below, reporting success for a failed upgrade. The curl|bash branch
  # relies on `pipefail` so a curl failure (not just the bash side) is also caught.
  # ⚠️  EVERYTHING BELOW THIS POINT RUNS AGAINST A REPLACED SCRIPT.
  # install.sh overwrites this very file while bash is still executing it. bash
  # reads a script incrementally by BYTE OFFSET, so once cli.sh changes size on
  # disk, any later read resumes mid-token in the new bytes — which surfaced as
  # `syntax error near unexpected token ')'` and a bogus exit 2 printed AFTER
  # "✅ Upgrade complete.", on an upgrade that had in fact fully succeeded.
  # Therefore every path from here on MUST `exit`, never `return`: returning
  # hands control back to the dispatcher at the bottom of the file, which is
  # exactly the read that lands in the rewritten bytes.
  proj_root="$(project_root)"
  local install_rc=0
  # payload-closure-allow: every install.sh below resolves against an
  # operator-supplied source checkout, a source override directory, or a fetched
  # release tarball. None of them is the installed payload, so the payload
  # closure guard cannot infer reachability here.
  if [[ -n "$local_source" ]]; then
    bash "$local_source/install.sh" --local-source "$local_source" || install_rc=$?
  elif [[ -n "${BUBBLES_SOURCE_OVERRIDE_DIR:-}" ]]; then
    export BUBBLES_SOURCE_OVERRIDE_DIR
    bash "$BUBBLES_SOURCE_OVERRIDE_DIR/install.sh" "$target_version" || install_rc=$?
  else
    curl -fsSL "https://raw.githubusercontent.com/${repo}/${target_version}/install.sh" | bash -s -- "$target_version" || install_rc=$?
  fi

  if [[ "$install_rc" -ne 0 ]]; then
    echo "❌ Upgrade failed: install.sh exited $install_rc" >&2
    fun_summary fail
    exit "$install_rc"   # exit, not return — see the replaced-script note above
  fi

  # Run doctor to validate. A non-zero doctor result means the upgrade landed an
  # inconsistent framework state; surface it and stop rather than declaring
  # success. Doctor runs ONLY after a clean install (guaranteed by the guard above).
  echo ""
  local doctor_rc=0
  cmd_doctor || doctor_rc=$?
  if [[ "$doctor_rc" -ne 0 ]]; then
    echo "❌ Upgrade incomplete: doctor validation failed (exit $doctor_rc)" >&2
    fun_summary fail
    exit "$doctor_rc"   # exit, not return — see the replaced-script note above
  fi

  # Staleness recommendations
  echo ""
  echo "📋 Checking user-owned files for staleness..."
  local recs=0
  if [[ -f "$REPO_ROOT/.github/copilot-instructions.md" ]]; then
    local t
    t=$(bootstrap_placeholder_count "$REPO_ROOT/.github/copilot-instructions.md")
    t=${t:-0}
    if [[ "$t" -gt 0 ]]; then
      echo "  ⚠️  copilot-instructions.md has $t unfilled bootstrap placeholder items"
      recs=$((recs + 1))
    fi
  fi
  if [[ -f "$REPO_ROOT/.specify/memory/agents.md" ]]; then
    local t
    t=$(bootstrap_placeholder_count "$REPO_ROOT/.specify/memory/agents.md")
    t=${t:-0}
    if [[ "$t" -gt 0 ]]; then
      echo "  ⚠️  agents.md has $t unfilled bootstrap placeholder items"
      recs=$((recs + 1))
    fi
  fi
  if [[ "$recs" -eq 0 ]]; then
    echo "  ✅ No staleness issues found."
  else
    echo ""
    echo "ℹ️  These are recommendations, not errors. Your files were NOT modified."
  fi

  echo ""
  echo "✅ Upgrade complete."
  fun_summary pass
  # exit, not fall through — see the replaced-script note above. Falling off the
  # end of this function returns into `main`'s dispatch and then to the bottom of
  # a file that install.sh has already rewritten underneath us, which is what
  # turned a fully successful upgrade into a trailing syntax error + exit 2.
  exit 0
}

# ── Main dispatch ───────────────────────────────────────────────────

main() {
  if [[ $# -eq 0 ]]; then
    cmd_status
    return 0
  fi

  local command="$1"
  shift

  CURRENT_BUBBLES_COMMAND="$command"
  CURRENT_BUBBLES_ARGS="$*"
  COMMAND_START_MS="$(current_epoch_ms)"
  CLI_RECORDING_ACTIVE=true
  configure_repository_binding_test_root || return $?
  begin_cli_run_state
  trap 'record_cli_completion $?' EXIT

  case "$command" in
    status|dashboard)   cmd_status "$@" ;;
    specs|list)         cmd_specs "$@" ;;
    blocked)            cmd_blocked "$@" ;;
    dod)                cmd_dod "$@" ;;
    policy)             cmd_policy "$@" ;;
    runtime)            cmd_runtime "$@" ;;
    research)           cmd_research "$@" ;;
    admission)          cmd_admission "$@" ;;
    session)            cmd_session "$@" ;;
    lint)               cmd_lint "$@" ;;
    agnosticity)        cmd_agnosticity "$@" ;;
    guard)              cmd_guard "$@" ;;
    guard-selftest)     cmd_guard_selftest "$@" ;;
    runtime-selftest)   cmd_runtime_selftest "$@" ;;
    repository-binding-selftest) cmd_repository_binding_selftest "$@" ;;
    finding-closure-selftest) cmd_finding_closure_selftest "$@" ;;
    workflow-selftest)  cmd_workflow_selftest "$@" ;;
    scan)               cmd_scan "$@" ;;
    regression-quality) cmd_regression_quality "$@" ;;
    verify-changed-specs) cmd_verify_changed_specs "$@" ;;
    docs-registry)      cmd_docs_registry "$@" ;;
    release-train-backfill) cmd_release_train_backfill "$@" ;;
    work-tracker-project) cmd_work_tracker_project "$@" ;;
    framework-write-guard) cmd_framework_write_guard "$@" ;;
    mcp)                cmd_mcp "$@" ;;
    interop)            cmd_interop "$@" ;;
    framework-validate) cmd_framework_validate "$@" ;;
    eval)               cmd_eval "$@" ;;
    release-check)      cmd_release_check "$@" ;;
    framework-events)   cmd_framework_events "$@" ;;
    run-state)          cmd_run_state "$@" ;;
    repo-readiness)     cmd_repo_readiness "$@" ;;
    framework-proposal)  cmd_framework_proposal "$@" ;;
    audit-done|audit)   cmd_audit_done "$@" ;;
    dag)                cmd_dag "$@" ;;
    doctor)             cmd_doctor "$@" ;;
    hooks)              cmd_hooks "$@" ;;
    project)            cmd_project "$@" ;;
    metrics)            cmd_metrics "$@" ;;
    lessons)            cmd_lessons "$@" ;;
    recall)             cmd_recall "$@" ;;
    skill-proposals)    cmd_skill_proposals "$@" ;;
    profile)            cmd_profile "$@" ;;
    upgrade)            cmd_upgrade "$@" ;;
    lint-budget)        cmd_lint_budget "$@" ;;
    sunnyvale)          cmd_sunnyvale "$@" ;;
    aliases)            cmd_aliases "$@" ;;
    trajectory)         cmd_trajectory "$@" ;;
    open-work)          cmd_open_work "$@" ;;
    closeout)           cmd_closeout "$@" ;;
    help|-h|--help)     cmd_help ;;
    *)                  die "Unknown command: $command\nRun 'bubbles help' for usage." ;;
  esac
}

main "$@"
