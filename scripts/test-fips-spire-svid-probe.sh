#!/usr/bin/env bash
set -euo pipefail
ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

pass=0
fail=0

run_case() {
  local name="$1"; shift
  if "$@"; then
    echo "ok - $name"
    pass=$((pass+1))
  else
    echo "FAIL - $name" >&2
    fail=$((fail+1))
  fi
}

fake_kubectl() {
  local dir="$1" pods="$2" exec_rc="$3" exec_stderr="${4:-}"
  mkdir -p "$dir"
  cat > "$dir/kubectl" <<K
#!/usr/bin/env bash
if [[ "\$1" == "get" && "\$2" == "pods" ]]; then
  printf '%s\n' "$pods"
  exit 0
fi
if [[ "\$1" == "exec" ]]; then
  if [[ -n '$exec_stderr' ]]; then
    printf '%s\n' '$exec_stderr' >&2
  fi
  exit $exec_rc
fi
echo "unexpected kubectl \$*" >&2
exit 1
K
  chmod +x "$dir/kubectl"
}

assert_check() {
  local file="$1" status="$2"
  python3 - "$file" "$status" <<'PY'
import json, sys
d = json.load(open(sys.argv[1]))
checks = d.get("checks", [])
assert len(checks) == 1, checks
c = checks[0]
assert c.get("id") == "spire-agent.workload-api.socket", c
assert c.get("level") == "L2", c
assert c.get("status") == sys.argv[2], c
print("ok")
PY
}

test_socket_present() {
  local dir="$TMP/present" out="$TMP/present/probe.json"
  fake_kubectl "$dir" "pod/spire-agent-abc" 0
  PATH="$dir:$PATH" bash "$ROOT_DIR/scripts/fips-spire-svid-probe.sh" --namespace spire --output "$out" >/dev/null
  assert_check "$out" "pass"
}

test_socket_missing() {
  local dir="$TMP/missing" out="$TMP/missing/probe.json"
  fake_kubectl "$dir" "pod/spire-agent-abc" 1
  PATH="$dir:$PATH" bash "$ROOT_DIR/scripts/fips-spire-svid-probe.sh" --namespace spire --output "$out" >/dev/null
  assert_check "$out" "fail"
}

test_rbac_denial() {
  local dir="$TMP/rbac-denial" out="$TMP/rbac-denial/probe.json"
  fake_kubectl "$dir" "pod/spire-agent-abc" 1 "Error from server (Forbidden): RBAC denial on pods/exec"
  PATH="$dir:$PATH" bash "$ROOT_DIR/scripts/fips-spire-svid-probe.sh" --namespace spire --output "$out" >/dev/null
  assert_check "$out" "not_observed"
}

test_no_agent_pod() {
  local dir="$TMP/no-pod" out="$TMP/no-pod/probe.json"
  fake_kubectl "$dir" "" 0
  PATH="$dir:$PATH" bash "$ROOT_DIR/scripts/fips-spire-svid-probe.sh" --namespace spire --output "$out" >/dev/null
  assert_check "$out" "not_observed"
}

test_no_kubectl() {
  local dir="$TMP/no-kubectl" out="$TMP/no-kubectl/probe.json"
  mkdir -p "$dir/bin"
  for cmd in bash mkdir dirname python3 env cat; do
    ln -s "$(command -v "$cmd")" "$dir/bin/$cmd" 2>/dev/null || true
  done
  PATH="$dir/bin" bash "$ROOT_DIR/scripts/fips-spire-svid-probe.sh" --namespace spire --output "$out" >/dev/null
  assert_check "$out" "not_observed"
}

run_case "socket present" test_socket_present
run_case "socket missing" test_socket_missing
run_case "RBAC denial on exec" test_rbac_denial
run_case "no spire-agent pod" test_no_agent_pod
run_case "kubectl absent" test_no_kubectl

echo "$pass passed, $fail failed"
[[ $fail -eq 0 ]]
