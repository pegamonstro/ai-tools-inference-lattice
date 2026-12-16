#!/usr/bin/env bash
# apply-opencode-config.sh — install the committed Lattice OpenCode config.
#
# Dry-run by default: prints what would change and writes nothing. `--apply`
# writes $HOME/.config/opencode/opencode.json (or $XDG_CONFIG_HOME/opencode/)
# after a timestamped backup of any existing file. `--rollback` restores the
# newest backup (or an explicit one).
#
# This script only manages the config file. It never installs or uninstalls
# OpenCode, never edits shell startup files, and never touches the network.
#
# Usage:
#   scripts/apply-opencode-config.sh                 # dry-run (default)
#   scripts/apply-opencode-config.sh --dry-run
#   scripts/apply-opencode-config.sh --apply         # write + backup
#   scripts/apply-opencode-config.sh --rollback      # restore newest backup
#   scripts/apply-opencode-config.sh --rollback FILE # restore a specific backup
#
# Environment overrides (tests use these):
#   HOME                        target user home (required unless *_CONFIG_FILE)
#   XDG_CONFIG_HOME             defaults to $HOME/.config
#   OPENCODE_CONFIG_DIR         defaults to $XDG_CONFIG_HOME/opencode
#   OPENCODE_CONFIG_FILE        full path; defaults to $OPENCODE_CONFIG_DIR/opencode.json
#   OPENCODE_TEMPLATE           defaults to <repo>/deploy/opencode/opencode.json.template
#
# Exit codes: 0 success; 1 validation/IO/state error; 2 usage error.

set -euo pipefail

SELF_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SELF_DIR/.." && pwd)

TEMPLATE="${OPENCODE_TEMPLATE:-$REPO_ROOT/deploy/opencode/opencode.json.template}"

# Target precedence: explicit file, explicit dir, XDG, then ~/.config. Resolve
# without forcing HOME when an explicit path was supplied (handy for fixtures).
if [ -n "${OPENCODE_CONFIG_FILE:-}" ]; then
  CONFIG_FILE="$OPENCODE_CONFIG_FILE"
  CONFIG_DIR="${OPENCODE_CONFIG_DIR:-$(dirname -- "$CONFIG_FILE")}"
elif [ -n "${OPENCODE_CONFIG_DIR:-}" ]; then
  CONFIG_DIR="$OPENCODE_CONFIG_DIR"
  CONFIG_FILE="$CONFIG_DIR/opencode.json"
else
  : "${HOME:?HOME must be set (or set OPENCODE_CONFIG_FILE/OPENCODE_CONFIG_DIR)}"
  CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
  CONFIG_DIR="$CONFIG_HOME/opencode"
  CONFIG_FILE="$CONFIG_DIR/opencode.json"
fi

# The single supported Lattice entry point (tailnet/VPN). Never a gateway host.
EXPECTED_BASE_URL="http://100.80.26.89:8080/v1"
EXPECTED_DEFAULT_MODEL="lattice/gemma4:26b"
EXPECTED_ALLOWLIST="gemma4:12b gemma4:26b gemma4:31b qwen3.8:27b"

MODE="dry-run"
ROLLBACK_FILE=""

usage() {
  cat <<'EOF'
usage: apply-opencode-config.sh [--dry-run | --apply | --rollback [FILE]] [--help]

  --dry-run     show the diff and target paths; write nothing (default)
  --apply       back up any existing config, then install the template
  --rollback    restore the newest timestamped backup (or FILE if given)
  --help        show this help

Config target: $OPENCODE_CONFIG_FILE, else
  $XDG_CONFIG_HOME/opencode/opencode.json, else ~/.config/opencode/opencode.json.
EOF
}

die() { echo "error: $*" >&2; exit 1; }

timestamp_utc() { date -u +%Y%m%dT%H%M%SZ; }

# A backup path that does not already exist. Normally just
# opencode.json.bak.<UTC-stamp>; a collision gets a pid/counter suffix so a
# test or a fast double-apply can never overwrite an earlier backup.
new_backup_path() {
  base="${CONFIG_FILE}.bak.$(timestamp_utc)"
  candidate="$base"
  n=1
  while [ -e "$candidate" ]; do
    candidate="${base}.$$-${n}"
    n=$((n + 1))
  done
  printf '%s' "$candidate"
}

new_aux_path() {
  base="${CONFIG_FILE}.$1.$(timestamp_utc)"
  candidate="$base"
  n=1
  while [ -e "$candidate" ]; do
    candidate="${base}.$$-${n}"
    n=$((n + 1))
  done
  printf '%s' "$candidate"
}

validate_template() {
  [ -f "$TEMPLATE" ] || die "template not found: $TEMPLATE"
  python3 - "$TEMPLATE" "$EXPECTED_BASE_URL" "$EXPECTED_DEFAULT_MODEL" "$EXPECTED_ALLOWLIST" <<'PY'
import json
import sys

path, expected_base, expected_default, expected_allowlist = sys.argv[1:5]
expected_models = expected_allowlist.split()

try:
    with open(path, "r", encoding="utf-8") as fh:
        raw = fh.read()
    cfg = json.loads(raw)
except Exception as exc:  # noqa: BLE001 - any parse/IO error is a validation failure
    sys.stderr.write("error: %s is not valid JSON: %s\n" % (path, exc))
    sys.exit(1)

provider = (cfg.get("provider") or {}).get("lattice") or {}
options = provider.get("options") or {}
base = options.get("baseURL")
if base != expected_base:
    sys.stderr.write(
        "error: provider.lattice.options.baseURL must be %r, got %r\n"
        % (expected_base, base)
    )
    sys.exit(1)

models = provider.get("models") or {}
got = sorted(models)
want = sorted(expected_models)
if got != want:
    sys.stderr.write(
        "error: model allowlist mismatch: got %r, want %r\n" % (got, want)
    )
    sys.exit(1)

cloud = [name for name in got if name.endswith(":cloud")]
if cloud:
    sys.stderr.write(
        "error: cloud-tagged models are not allowlisted: %r\n" % (cloud,)
    )
    sys.exit(1)

if cfg.get("model") != expected_default:
    sys.stderr.write(
        "error: model must be %r, got %r\n" % (expected_default, cfg.get("model"))
    )
    sys.exit(1)

small = cfg.get("small_model")
if small is not None and small not in {"lattice/" + name for name in expected_models}:
    sys.stderr.write("error: small_model is not an allowlisted model: %r\n" % (small,))
    sys.exit(1)

# No second entry point: the only non-schema URL in the file must be the
# frontend. This is what keeps a stale direct-gateway host from creeping back.
import re

urls = re.findall(r"https?://[^\s\"']+", raw)
non_schema = [u for u in urls if not u.startswith("https://opencode.ai/")]
if non_schema != [expected_base]:
    sys.stderr.write(
        "error: the only non-schema URL must be %r, got %r\n"
        % (expected_base, non_schema)
    )
    sys.exit(1)

sys.exit(0)
PY
}

do_dry_run() {
  validate_template
  echo "apply-opencode-config: dry-run (no files written)"
  echo "template: $TEMPLATE"
  echo "target:   $CONFIG_FILE"
  if [ -f "$CONFIG_FILE" ]; then
    echo "backup:   would create $(new_backup_path)"
    if cmp -s "$TEMPLATE" "$CONFIG_FILE"; then
      echo "change:   none (target already matches the template)"
    else
      echo "change:   update"
      diff -u "$CONFIG_FILE" "$TEMPLATE" || true
    fi
  else
    echo "backup:   none ($CONFIG_FILE does not exist yet)"
    echo "change:   create"
    diff -u /dev/null "$TEMPLATE" || true
  fi
  echo "apply-opencode-config: dry-run complete; pass --apply to write"
}

do_apply() {
  validate_template
  if [ -f "$CONFIG_FILE" ] && cmp -s "$TEMPLATE" "$CONFIG_FILE"; then
    echo "apply-opencode-config: already up to date: $CONFIG_FILE"
    exit 0
  fi

  mkdir -p "$(dirname -- "$CONFIG_FILE")"

  backup=""
  if [ -f "$CONFIG_FILE" ]; then
    backup=$(new_backup_path)
    cp -p "$CONFIG_FILE" "$backup"
    echo "apply-opencode-config: backup: $backup"
  else
    echo "apply-opencode-config: no existing config; nothing to back up"
  fi

  tmp="${CONFIG_FILE}.tmp.$$"
  cp "$TEMPLATE" "$tmp"
  chmod 0644 "$tmp"
  mv "$tmp" "$CONFIG_FILE"
  echo "apply-opencode-config: applied: $CONFIG_FILE"
}

do_rollback() {
  if [ -n "$ROLLBACK_FILE" ]; then
    backup="$ROLLBACK_FILE"
  else
    backup=""
    if compgen -G "${CONFIG_FILE}.bak.*" >/dev/null 2>&1; then
      backup=$(ls -1t -- "${CONFIG_FILE}".bak.* 2>/dev/null | head -n 1 || true)
    fi
  fi

  if [ -z "$backup" ]; then
    die "no backup found for $CONFIG_FILE (looked for ${CONFIG_FILE}.bak.*)"
  fi
  [ -f "$backup" ] || die "backup not found: $backup"

  if [ -f "$CONFIG_FILE" ]; then
    pre=$(new_aux_path "pre-rollback")
    cp -p "$CONFIG_FILE" "$pre"
    echo "apply-opencode-config: current config saved as $pre"
  fi
  cp -p "$backup" "$CONFIG_FILE"
  echo "apply-opencode-config: rolled back: $CONFIG_FILE <- $backup"
}

while [ $# -gt 0 ]; do
  case "$1" in
    --apply)
      MODE="apply"
      ;;
    --dry-run)
      MODE="dry-run"
      ;;
    --rollback)
      MODE="rollback"
      shift
      if [ $# -gt 0 ] && [ "${1#-}" = "$1" ]; then
        ROLLBACK_FILE="$1"
      else
        continue
      fi
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "error: unknown argument: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
  shift
done

case "$MODE" in
  dry-run) do_dry_run ;;
  apply) do_apply ;;
  rollback) do_rollback ;;
  *) die "internal: unknown mode $MODE" ;;
esac
