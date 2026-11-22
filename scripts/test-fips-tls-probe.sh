#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)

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

make_fake_openssl() {
  local dir="$1" protocol="$2" cipher="$3" rc="${4:-0}"
  cat > "$dir/openssl" <<O
#!/usr/bin/env bash
printf 'Protocol  : %s\n' "$protocol"
printf 'Cipher    : %s\n' "$cipher"
exit $rc
O
  chmod +x "$dir/openssl"
}

assert_json() {
  local file="$1" expr="$2"
  python3 - "$file" "$expr" <<'PY'
import json, sys
d = json.load(open(sys.argv[1]))
expr = sys.argv[2]
ok = eval(expr, {"d": d})
if not ok:
    print(json.dumps(d, indent=2, sort_keys=True))
    raise SystemExit(1)
PY
}

test_pass_tls13() {
  local tmp out
  tmp=$(mktemp -d); trap 'rm -rf "${tmp:-}"' RETURN
  make_fake_openssl "$tmp" "TLSv1.3" "TLS_AES_256_GCM_SHA384"
  out="$tmp/out.json"
  PATH="$tmp:$PATH" bash "$ROOT/scripts/fips-tls-probe.sh" --host 127.0.0.1 --port 443 --output "$out" >/dev/null
  assert_json "$out" "d['status']=='pass' and d['protocol']=='TLSv1.3' and d['cipher']=='TLS_AES_256_GCM_SHA384'"
  assert_json "$out" "'TLSv1.3' in d['policy']['allowedProtocols'] and 'TLS_AES_256_GCM_SHA384' in d['policy']['allowedCiphers']"
}

test_pass_tls12() {
  local tmp out
  tmp=$(mktemp -d); trap 'rm -rf "${tmp:-}"' RETURN
  make_fake_openssl "$tmp" "TLSv1.2" "ECDHE-RSA-AES128-GCM-SHA256"
  out="$tmp/out.json"
  PATH="$tmp:$PATH" bash "$ROOT/scripts/fips-tls-probe.sh" --host example.test --port 8443 --output "$out" >/dev/null
  assert_json "$out" "d['status']=='pass' and d['target']['host']=='example.test' and d['target']['port']==8443"
}

test_fail_disallowed_cipher() {
  local tmp out
  tmp=$(mktemp -d); trap 'rm -rf "${tmp:-}"' RETURN
  make_fake_openssl "$tmp" "TLSv1.3" "TLS_CHACHA20_POLY1305_SHA256"
  out="$tmp/out.json"
  PATH="$tmp:$PATH" bash "$ROOT/scripts/fips-tls-probe.sh" --output "$out" >/dev/null
  assert_json "$out" "d['status']=='fail' and 'allowlist' in d['reason']"
}

test_fail_disallowed_protocol() {
  local tmp out
  tmp=$(mktemp -d); trap 'rm -rf "${tmp:-}"' RETURN
  make_fake_openssl "$tmp" "TLSv1.0" "AES128-SHA"
  out="$tmp/out.json"
  PATH="$tmp:$PATH" bash "$ROOT/scripts/fips-tls-probe.sh" --output "$out" >/dev/null
  assert_json "$out" "d['status']=='fail'"
}

test_not_observed_no_openssl() {
  local tmp out
  tmp=$(mktemp -d); trap 'rm -rf "${tmp:-}"' RETURN
  # provide only minimal required commands
  mkdir -p "$tmp/bin"
  for cmd in bash env cat mkdir dirname printf sed head tr timeout python3; do
    ln -s "$(command -v "$cmd")" "$tmp/bin/$cmd" 2>/dev/null || true
  done
  out="$tmp/out.json"
  PATH="$tmp/bin" bash "$ROOT/scripts/fips-tls-probe.sh" --output "$out" >/dev/null
  assert_json "$out" "d['status']=='not_observed'"
}

test_not_observed_no_protocol() {
  local tmp out
  tmp=$(mktemp -d); trap 'rm -rf "${tmp:-}"' RETURN
  cat > "$tmp/openssl" <<'O'
#!/usr/bin/env bash
echo "CONNECTED(00000003)"
exit 0
O
  chmod +x "$tmp/openssl"
  out="$tmp/out.json"
  PATH="$tmp:$PATH" bash "$ROOT/scripts/fips-tls-probe.sh" --output "$out" >/dev/null
  assert_json "$out" "d['status']=='not_observed' and d['protocol']=='' and d['cipher']==''"
}

test_unknown_incomplete_observation() {
  local tmp out
  tmp=$(mktemp -d); trap 'rm -rf "${tmp:-}"' RETURN
  cat > "$tmp/openssl" <<'O'
#!/usr/bin/env bash
echo "Protocol  : TLSv1.3"
exit 0
O
  chmod +x "$tmp/openssl"
  out="$tmp/out.json"
  PATH="$tmp:$PATH" bash "$ROOT/scripts/fips-tls-probe.sh" --output "$out" >/dev/null
  assert_json "$out" "d['status']=='unknown'"
}

test_not_observed_port_forward_no_kubectl() {
  local tmp out
  tmp=$(mktemp -d); trap 'rm -rf "${tmp:-}"' RETURN
  mkdir -p "$tmp/bin"
  for cmd in bash env cat mkdir dirname printf sed head tr timeout python3 sleep; do
    ln -s "$(command -v "$cmd")" "$tmp/bin/$cmd" 2>/dev/null || true
  done
  cat > "$tmp/bin/openssl" <<'O'
#!/usr/bin/env bash
echo "Protocol  : TLSv1.3"
echo "Cipher    : TLS_AES_256_GCM_SHA384"
exit 0
O
  chmod +x "$tmp/bin/openssl"
  out="$tmp/out.json"
  PATH="$tmp/bin" bash "$ROOT/scripts/fips-tls-probe.sh" --port-forward spire/spire-server:8081 --output "$out" >/dev/null
  assert_json "$out" "d['status']=='not_observed' and 'kubectl' in d['reason']"
}

run_case "pass tls1.3 approved cipher" test_pass_tls13
run_case "pass tls1.2 approved cipher" test_pass_tls12
run_case "fail disallowed cipher" test_fail_disallowed_cipher
run_case "fail disallowed protocol" test_fail_disallowed_protocol
run_case "not_observed when openssl missing" test_not_observed_no_openssl
run_case "not_observed when no protocol/cipher" test_not_observed_no_protocol
run_case "unknown on incomplete observation" test_unknown_incomplete_observation
run_case "not_observed port-forward without kubectl" test_not_observed_port_forward_no_kubectl

echo "$pass passed, $fail failed"
[[ $fail -eq 0 ]]
