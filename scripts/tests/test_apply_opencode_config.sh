#!/usr/bin/env bash
# test_apply_opencode_config.sh — fixtures for scripts/apply-opencode-config.sh.
#
# Everything runs against throwaway HOME directories under a mktemp root. The
# real ~/.config/opencode/opencode.json is never read or written.
#
# Usage: scripts/tests/test_apply_opencode_config.sh

set -euo pipefail

SELF_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SELF_DIR/../.." && pwd)
APPLY="$REPO_ROOT/scripts/apply-opencode-config.sh"
TEMPLATE="$REPO_ROOT/deploy/opencode/opencode.json.template"
README="$REPO_ROOT/deploy/opencode/README.md"

EXPECTED_BASE_URL="http://100.80.26.89:8080/v1"
EXPECTED_DEFAULT_MODEL="lattice/gemma4:26b"

# Keep the fixture hermetic: the caller's XDG/OpenCode variables must not leak in.
unset XDG_CONFIG_HOME OPENCODE_CONFIG_DIR OPENCODE_CONFIG_FILE OPENCODE_TEMPLATE

TMP=$(mktemp -d "${TMPDIR:-/tmp}/opencode-config-test.XXXXXX")
cleanup() { rm -rf "$TMP"; }
trap cleanup EXIT

pass=0
fail=0

ok() {
  echo "PASS: $1"
  pass=$((pass + 1))
}

no() {
  echo "FAIL: $1" >&2
  fail=$((fail + 1))
}

# assert_eq <label> <expected> <actual>
assert_eq() {
  if [ "$2" = "$3" ]; then
    ok "$1"
  else
    no "$1 (expected $(printf '%q' "$2"), got $(printf '%q' "$3"))"
  fi
}

# assert_contains <label> <needle> <haystack>
assert_contains() {
  case "$3" in
    *"$2"*) ok "$1" ;;
    *) no "$1 (missing $(printf '%q' "$2") in output)" ;;
  esac
}

# run_apply <home> [args...]
run_apply() {
  home="$1"
  shift
  HOME="$home" "$APPLY" "$@"
}

# write_config <path> <json>
write_config() {
  printf '%s\n' "$2" > "$1"
}

# newest_backup <home> -> prints path
newest_backup() {
  ls -1t -- "$1/.config/opencode"/opencode.json.bak.* 2>/dev/null | head -n 1
}

echo "== template parses and is the only supported config =="
python3 - "$TEMPLATE" "$EXPECTED_BASE_URL" "$EXPECTED_DEFAULT_MODEL" <<'PY'
import json
import re
import sys

path, expected_base, expected_default = sys.argv[1:4]
with open(path, encoding="utf-8") as fh:
    raw = fh.read()
cfg = json.loads(raw)

allowed = {"gemma4:12b", "gemma4:26b", "gemma4:31b", "qwen3.8:27b"}
provider = cfg["provider"]["lattice"]
models = set(provider["models"])
assert models == allowed, "allowlist mismatch: %r" % (sorted(models),)
assert provider["options"]["baseURL"] == expected_base, provider["options"]["baseURL"]
assert cfg["model"] == expected_default, cfg["model"]
assert not [m for m in models if m.endswith(":cloud")], "cloud model present"

urls = [u for u in re.findall(r"https?://[^\s\"']+", raw) if not u.startswith("https://opencode.ai/")]
assert urls == [expected_base], urls
assert "11434" not in raw, "direct ollama port present"
print("template-ok")
PY

echo "== dry-run on an empty HOME creates nothing =="
H1="$TMP/home1"
mkdir -p "$H1"
out=$(run_apply "$H1" 2>&1) && rc=0 || rc=$?
assert_eq "dry-run exit" "0" "$rc"
assert_contains "dry-run says dry-run" "dry-run" "$out"
assert_contains "dry-run names the target" "$H1/.config/opencode/opencode.json" "$out"
if [ -e "$H1/.config/opencode/opencode.json" ]; then
  no "dry-run must not create the config"
else
  ok "dry-run must not create the config"
fi

echo "== --apply on an empty HOME installs the template =="
run_apply "$H1" --apply >/dev/null
CFG1="$H1/.config/opencode/opencode.json"
if [ -f "$CFG1" ]; then ok "--apply creates the config"; else no "--apply creates the config"; fi
if cmp -s "$CFG1" "$TEMPLATE"; then ok "--apply writes the template verbatim"; else no "--apply writes the template verbatim"; fi
out=$(run_apply "$H1" --apply 2>&1) && rc=0 || rc=$?
assert_eq "second --apply exit" "0" "$rc"
assert_contains "second --apply is a no-op" "already up to date" "$out"

echo "== --apply backs up an existing config with a UTC timestamp =="
write_config "$CFG1" '{"previous": true}'
run_apply "$H1" --apply >/dev/null
backup=$(newest_backup "$H1")
case "$backup" in
  "$H1/.config/opencode"/opencode.json.bak.[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]T[0-9][0-9][0-9][0-9][0-9][0-9]Z*)
    ok "backup has a timestamped name"
    ;;
  *)
    no "backup has a timestamped name (got $(printf '%q' "$backup"))"
    ;;
esac
if [ -f "$backup" ] && grep -q '"previous": true' "$backup"; then
  ok "backup contains the pre-apply config"
else
  no "backup contains the pre-apply config"
fi
if cmp -s "$CFG1" "$TEMPLATE"; then ok "post-backup config is the template"; else no "post-backup config is the template"; fi

echo "== --rollback restores the newest backup =="
run_apply "$H1" --rollback >/dev/null
if grep -q '"previous": true' "$CFG1"; then
  ok "--rollback restores the previous config"
else
  no "--rollback restores the previous config"
fi
pre_count=$(ls -1 "$H1/.config/opencode"/opencode.json.pre-rollback.* 2>/dev/null | wc -l | tr -d ' ')
assert_eq "rollback safety-copies the replaced config" "1" "$pre_count"

echo "== --rollback FILE restores an explicit backup =="
write_config "$CFG1" '{"current": true}'
run_apply "$H1" --rollback "$backup" >/dev/null
if grep -q '"previous": true' "$CFG1"; then
  ok "--rollback FILE restores that backup"
else
  no "--rollback FILE restores that backup"
fi

echo "== --rollback with no backup fails cleanly =="
H2="$TMP/home2"
mkdir -p "$H2"
if run_apply "$H2" --rollback >/dev/null 2>&1; then
  no "rollback without a backup must fail"
else
  ok "rollback without a backup must fail"
fi
if [ -e "$H2/.config/opencode/opencode.json" ]; then
  no "failed rollback must not create a config"
else
  ok "failed rollback must not create a config"
fi

echo "== a non-frontend base URL is rejected before any write =="
H3="$TMP/home3"
mkdir -p "$H3"
BAD="$TMP/bad.template.json"
cat > "$BAD" <<'JSON'
{
  "provider": {
    "lattice": {
      "options": { "baseURL": "http://127.0.0.1:11434/v1" },
      "models": {
        "gemma4:12b": {},
        "gemma4:26b": {},
        "gemma4:31b": {},
        "qwen3.8:27b": {}
      }
    }
  },
  "model": "lattice/gemma4:26b"
}
JSON
if HOME="$H3" OPENCODE_TEMPLATE="$BAD" "$APPLY" --apply >/dev/null 2>&1; then
  no "apply must reject a direct-gateway base URL"
else
  ok "apply must reject a direct-gateway base URL"
fi
if [ -e "$H3/.config/opencode/opencode.json" ]; then
  no "rejected template must not write a config"
else
  ok "rejected template must not write a config"
fi

echo "== a cloud-tagged model is rejected =="
BAD2="$TMP/bad-cloud.template.json"
cat > "$BAD2" <<'JSON'
{
  "provider": {
    "lattice": {
      "options": { "baseURL": "http://100.80.26.89:8080/v1" },
      "models": {
        "gemma4:12b": {},
        "gemma4:26b": {},
        "gemma4:31b": {},
        "qwen3.8:27b": {},
        "some-model:cloud": {}
      }
    }
  },
  "model": "lattice/gemma4:26b"
}
JSON
H4="$TMP/home4"
mkdir -p "$H4"
if HOME="$H4" OPENCODE_TEMPLATE="$BAD2" "$APPLY" --apply >/dev/null 2>&1; then
  no "apply must reject a cloud-tagged model"
else
  ok "apply must reject a cloud-tagged model"
fi

echo "== --help exits 0 =="
out=$(run_apply "$H1" --help 2>&1) && rc=0 || rc=$?
assert_eq "--help exit" "0" "$rc"
assert_contains "--help mentions rollback" "--rollback" "$out"

echo "== PATH note is present and actionable =="
if grep -q '\.opencode/bin' "$README"; then ok "README names the managed opencode bin dir"; else no "README names the managed opencode bin dir"; fi
if grep -q '/opt/homebrew/bin' "$README"; then ok "README names the stale Homebrew path"; else no "README names the stale Homebrew path"; fi
if grep -q '1.15.10' "$README"; then ok "README pins the stale version to recognise"; else no "README pins the stale version to recognise"; fi
if grep -q 'do not uninstall\|Do not uninstall\|never uninstall' "$README"; then ok "README says the Homebrew copy stays installed"; else no "README says the Homebrew copy stays installed"; fi

echo
echo "fixtures: $pass passed, $fail failed"
if [ "$fail" -ne 0 ]; then
  exit 1
fi
echo "test_apply_opencode_config: OK"
