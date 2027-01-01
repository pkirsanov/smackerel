#!/usr/bin/env bash
# Physical (symlink-free) temporary paths. macOS reaches its temp directory
# through /var -> /private/var, and the framework's path checks refuse symlinked
# components. BSD `mktemp` with no template also ignores TMPDIR, so exporting
# TMPDIR alone is not enough. Sourced by framework-validate.sh so that every
# check it spawns inherits both.

TMPDIR="$(cd "${TMPDIR:-/tmp}" && pwd -P)"
export TMPDIR
# Checks must not leave bytecode in the tree they are verifying.
export PYTHONDONTWRITEBYTECODE=1

mktemp() {
  local created parent
  if [[ $# -eq 0 ]]; then
    created="$(command mktemp "$TMPDIR/tmp.XXXXXXXX")" || return
  elif [[ $# -eq 1 && "$1" == "-d" ]]; then
    created="$(command mktemp -d "$TMPDIR/tmp.XXXXXXXX")" || return
  else
    created="$(command mktemp "$@")" || return
  fi
  parent="$(cd "$(dirname "$created")" && pwd -P)" || return
  printf '%s/%s\n' "$parent" "${created##*/}"
}
export -f mktemp
