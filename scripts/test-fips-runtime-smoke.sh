#!/usr/bin/env bash
set -euo pipefail
ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

# Fake kubectl
cat > "$TMP/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then
  echo "classification-labeler-abc 1/1 Running 0 1m"
  echo "policy-evidence-collector-abc 1/1 Running 0 1m"
  echo "spire-trust-bundle-sync-abc 1/1 Running 0 1m"
  exit 0
fi
if [[ "$1" == "logs" ]]; then
  echo '{"msg":"FIPS runtime status","fips.enabled":true,"fips.version":"v1.26.0"}'
  exit 0
fi
echo "unexpected kubectl $*" >&2
exit 1
K
chmod +x "$TMP/kubectl"
PATH="$TMP:$PATH"

out="$TMP/out.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode strict --output "$out" --namespace ztacore-system --expected-version v1.26.0 >/dev/null
python3 - <<'PY' "$out"
import json,sys
d=json.load(open(sys.argv[1]))
assert d['mode']=='strict'
assert d['summary']['fail']==0
print('ok')
PY

# TLS target not observable case
TMP2=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2"' EXIT
cat > "$TMP2/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then
  echo "classification-labeler-abc 1/1 Running 0 1m"
  echo "policy-evidence-collector-abc 1/1 Running 0 1m"
  echo "spire-trust-bundle-sync-abc 1/1 Running 0 1m"
  exit 0
fi
if [[ "$1" == "logs" ]]; then
  echo '{"msg":"FIPS runtime status","fips.enabled":true,"fips.version":"v1.26.0"}'
  exit 0
fi
exit 1
K
chmod +x "$TMP2/kubectl"
# no openssl in PATH
PATH="$TMP2:/usr/bin:/bin"
out2="$TMP2/out.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode observe --output "$out2" --namespace ztacore-system --expected-version v1.26.0 --tls-target 127.0.0.1:9 >/dev/null || true
python3 - <<'PY' "$out2"
import json,sys
d=json.load(open(sys.argv[1]))
statuses=[c['status'] for c in d['checks'] if c.get('component')=='tls-endpoint' or str(c.get('id','')).startswith('tls.')]
assert statuses and statuses[0] in ('not_observed','unknown','fail')
print('ok')
PY

# Multiple TLS targets
TMP3=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2" "$TMP3"' EXIT
cat > "$TMP3/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then
  echo "classification-labeler-abc 1/1 Running 0 1m"
  echo "policy-evidence-collector-abc 1/1 Running 0 1m"
  echo "spire-trust-bundle-sync-abc 1/1 Running 0 1m"
  exit 0
fi
if [[ "$1" == "logs" ]]; then
  echo '{"msg":"FIPS runtime status","fips.enabled":true,"fips.version":"v1.26.0"}'
  exit 0
fi
exit 1
K
chmod +x "$TMP3/kubectl"
cat > "$TMP3/openssl" <<'O'
#!/usr/bin/env bash
echo "Protocol  : TLSv1.3"
echo "Cipher    : TLS_AES_256_GCM_SHA384"
exit 0
O
chmod +x "$TMP3/openssl"
PATH="$TMP3:$PATH"
out3="$TMP3/out.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode observe --output "$out3" --namespace ztacore-system --expected-version v1.26.0 --tls-target 127.0.0.1:443 --tls-target 127.0.0.1:8443 >/dev/null || true
python3 - <<'PY' "$out3"
import json,sys,glob,os
d=json.load(open(sys.argv[1]))
tls_checks=[c for c in d['checks'] if c.get('component')=='tls-endpoint' or str(c.get('id','')).startswith('tls.')]
assert len(tls_checks)==2, tls_checks
assert all(c['status'] in ('pass','fail','unknown','not_observed') for c in tls_checks)
probe_files=glob.glob(os.path.join(os.path.dirname(sys.argv[1]), 'fips-tls-probe-*.json'))
assert len(probe_files)==2, probe_files
print('ok')
PY

# Targets file + pf not_observed
TMP4=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2" "$TMP3" "$TMP4"' EXIT
cat > "$TMP4/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then
  echo "classification-labeler-abc 1/1 Running 0 1m"
  echo "policy-evidence-collector-abc 1/1 Running 0 1m"
  echo "spire-trust-bundle-sync-abc 1/1 Running 0 1m"
  exit 0
fi
if [[ "$1" == "logs" ]]; then
  echo '{"msg":"FIPS runtime status","fips.enabled":true,"fips.version":"v1.26.0"}'
  exit 0
fi
if [[ "$1" == "port-forward" ]]; then sleep 2; exit 0; fi
exit 1
K
chmod +x "$TMP4/kubectl"
cat > "$TMP4/openssl" <<'O'
#!/usr/bin/env bash
echo "CONNECTED(00000003)"
exit 0
O
chmod +x "$TMP4/openssl"
cat > "$TMP4/targets.txt" <<'T'
# upstream targets
spire-server=pf:spire/spire-server:8081
T
PATH="$TMP4:$PATH"
out4="$TMP4/out.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode observe --output "$out4" --namespace ztacore-system --expected-version v1.26.0 --tls-targets-file "$TMP4/targets.txt" >/dev/null || true
python3 - <<'PY' "$out4"
import json,sys
d=json.load(open(sys.argv[1]))
tls=[c for c in d['checks'] if c.get('component')=='spire-server']
assert len(tls)==1, tls
assert tls[0]['status'] in ('not_observed','unknown','fail'), tls[0]
print('ok')
PY

# Strict mode: missing FIPS markers must fail
TMP5=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2" "$TMP3" "$TMP4" "$TMP5"' EXIT
cat > "$TMP5/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then
  echo "classification-labeler-abc 1/1 Running 0 1m"
  echo "policy-evidence-collector-abc 1/1 Running 0 1m"
  echo "spire-trust-bundle-sync-abc 1/1 Running 0 1m"
  exit 0
fi
if [[ "$1" == "logs" ]]; then
  echo '{"msg":"startup complete"}'
  exit 0
fi
exit 1
K
chmod +x "$TMP5/kubectl"
PATH="$TMP5:$PATH"
out5="$TMP5/out.json"
set +e
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode strict --output "$out5" --namespace ztacore-system --expected-version v1.26.0 >/dev/null 2>&1
rc=$?
set -e
if [[ $rc -eq 0 ]]; then
  echo "expected strict mode to fail when FIPS markers are missing" >&2
  exit 1
fi
python3 - <<'PY' "$out5"
import json,sys
d=json.load(open(sys.argv[1]))
assert d['mode']=='strict'
assert d['summary']['fail'] > 0, d['summary']
missing=[c for c in d['checks'] if c['status']=='fail']
assert missing, 'expected failed checks for missing markers'
print('ok')
PY

# Upstream component checks: present -> unknown, missing -> not_observed
TMP6=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2" "$TMP3" "$TMP4" "$TMP5" "$TMP6"' EXIT
cat > "$TMP6/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" && "$4" == "ztacore-system" ]]; then
  echo "classification-labeler-abc 1/1 Running 0 1m"
  echo "policy-evidence-collector-abc 1/1 Running 0 1m"
  echo "spire-trust-bundle-sync-abc 1/1 Running 0 1m"
  exit 0
fi
if [[ "$1" == "get" && "$2" == "pods" && "$4" == "spire" ]]; then
  echo "spire-server-0 2/2 Running 0 1m"
  exit 0
fi
if [[ "$1" == "get" && "$2" == "pods" ]]; then
  echo ""
  exit 0
fi
if [[ "$1" == "logs" ]]; then
  echo '{"msg":"FIPS runtime status","fips.enabled":true,"fips.version":"v1.26.0"}'
  exit 0
fi
exit 1
K
chmod +x "$TMP6/kubectl"
PATH="$TMP6:$PATH"
out6="$TMP6/out.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode observe --output "$out6" --namespace ztacore-system --expected-version v1.26.0 --upstream-component spire-server=spire --upstream-component gatekeeper-controller-manager=gatekeeper-system >/dev/null
python3 - <<'PY' "$out6"
import json,sys
d=json.load(open(sys.argv[1]))
by={c['component']:c for c in d['checks'] if c.get('id','').endswith('.runtime.presence')}
assert by['spire-server']['status']=='unknown', by['spire-server']
assert by['gatekeeper-controller-manager']['status']=='not_observed', by['gatekeeper-controller-manager']
print('ok')
PY

# False-positive guard: fips.enabled=false with expected version elsewhere must fail in strict mode
TMP7=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2" "$TMP3" "$TMP4" "$TMP5" "$TMP6" "$TMP7"' EXIT
cat > "$TMP7/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then
  echo "classification-labeler-abc 1/1 Running 0 1m"
  echo "policy-evidence-collector-abc 1/1 Running 0 1m"
  echo "spire-trust-bundle-sync-abc 1/1 Running 0 1m"
  exit 0
fi
if [[ "$1" == "logs" ]]; then
  echo '{"msg":"FIPS runtime status","fips.enabled":false,"fips.version":""}'
  echo 'some other log v1.26.0'
  exit 0
fi
exit 1
K
chmod +x "$TMP7/kubectl"
PATH="$TMP7:$PATH"
out7="$TMP7/out.json"
set +e
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode strict --output "$out7" --namespace ztacore-system --expected-version v1.26.0 >/dev/null 2>&1
rc=$?
set -e
if [[ $rc -eq 0 ]]; then
  echo "expected strict mode to fail when fips.enabled=false" >&2
  exit 1
fi
python3 - <<'PY' "$out7"
import json,sys
d=json.load(open(sys.argv[1]))
assert d['summary']['fail'] > 0
print('ok')
PY

# Owned CLI marker: pass / fail / not_observed
TMP8=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2" "$TMP3" "$TMP4" "$TMP5" "$TMP6" "$TMP7" "$TMP8"' EXIT
cat > "$TMP8/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then exit 0; fi
exit 1
K
cat > "$TMP8/fips-ztactl" <<'B'
#!/usr/bin/env bash
echo '{"fipsEnabled":true,"fipsVersion":"v1.26.0"}'
B
chmod +x "$TMP8/kubectl" "$TMP8/fips-ztactl"
PATH="$TMP8:$PATH"
out8="$TMP8/out.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode strict --output "$out8" \
  --namespace ztacore-system --expected-version v1.26.0 \
  --fips-binary "$TMP8/fips-ztactl" >/dev/null || true
python3 - <<'PY' "$out8"
import json,sys
d=json.load(open(sys.argv[1]))
by={c['id']:c for c in d['checks']}
assert by['ztactl.runtime.fips']['status']=='pass', by['ztactl.runtime.fips']
tls=[c for c in d['checks'] if c['id'].endswith('.runtime.tls-observability')]
assert len(tls)==3, tls
assert all(c['status']=='not_observed' for c in tls), tls
assert all(c['component']=='operator-tls-observability' for c in tls), tls
assert all(c['level']=='L2' for c in tls), tls
assert all(c['expected']=='explicit TLS endpoint observation' for c in tls), tls
assert all(c['observed']=='no custom TLS endpoint in operator entrypoint' for c in tls), tls
assert all('cluster-level TLS probes are authoritative' in c['reason'] for c in tls), tls
print('ok')
PY

# A CLI that emits valid JSON but exits non-zero must never be recorded as pass
cat > "$TMP8/fips-ztactl-exit1" <<'B'
#!/usr/bin/env bash
echo '{"fipsEnabled":true,"fipsVersion":"v1.26.0"}'
exit 1
B
chmod +x "$TMP8/fips-ztactl-exit1"
out8b="$TMP8/out8b.json"
set +e
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode strict --output "$out8b" \
  --namespace ztacore-system --expected-version v1.26.0 \
  --fips-binary "$TMP8/fips-ztactl-exit1" >/dev/null 2>&1
rc=$?
set -e
if [[ $rc -eq 0 ]]; then
  echo "expected strict mode to fail when FIPS CLI exits non-zero" >&2
  exit 1
fi
python3 - <<'PY' "$out8b"
import json,sys
d=json.load(open(sys.argv[1]))
c={x['id']:x for x in d['checks']}['ztactl.runtime.fips']
assert c['status']=='fail', c
assert 'exit' in str(c['observed']).lower(), c
print('ok')
PY

out9="$TMP8/out9.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode observe --output "$out9" \
  --namespace ztacore-system --expected-version v1.26.0 >/dev/null
python3 - <<'PY' "$out9"
import json,sys
d=json.load(open(sys.argv[1]))
by={c['id']:c for c in d['checks']}
assert by['ztactl.runtime.fips']['status']=='not_observed', by['ztactl.runtime.fips']
print('ok')
PY

# A successful SPIRE probe with no checks must still yield exactly one socket check
TMP9=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2" "$TMP3" "$TMP4" "$TMP5" "$TMP6" "$TMP7" "$TMP8" "$TMP9"' EXIT
mkdir -p "$TMP9/scripts"
cp "$ROOT_DIR/scripts/fips-runtime-smoke.sh" "$TMP9/scripts/fips-runtime-smoke.sh"
cat > "$TMP9/scripts/fips-spire-svid-probe.sh" <<'P'
#!/usr/bin/env bash
set -euo pipefail
out=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --output) out="$2"; shift 2 ;;
    *) shift ;;
  esac
done
printf '{"schemaVersion":1,"checks":%s}\n' "${FAKE_PROBE_CHECKS:-[]}" > "$out"
P
cat > "$TMP9/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then exit 0; fi
exit 1
K
chmod +x "$TMP9/scripts/fips-spire-svid-probe.sh" "$TMP9/kubectl"
PATH="$TMP9:$PATH"
out10="$TMP9/out-empty.json"
FAKE_PROBE_CHECKS='[]' bash "$TMP9/scripts/fips-runtime-smoke.sh" --mode observe --output "$out10" \
  --namespace ztacore-system --expected-version v1.26.0 >/dev/null
python3 - <<'PY' "$out10"
import json,sys
d=json.load(open(sys.argv[1]))
socket_checks=[c for c in d['checks'] if c.get('id')=='spire-agent.workload-api.socket']
assert len(socket_checks)==1, socket_checks
assert socket_checks[0]['status']=='not_observed', socket_checks[0]
reason=str(socket_checks[0].get('reason','')).lower()
assert 'probe' in reason and 'check' in reason, socket_checks[0]
assert d['summary']['not_observed']>0, d['summary']
print('ok')
PY

out11="$TMP9/out-present.json"
FAKE_PROBE_CHECKS='[{"id":"spire-agent.workload-api.socket","component":"spire-agent","level":"L2","expected":"SPIRE agent workload API socket","observed":"/run/spire/agent.sock","status":"pass"}]' \
  bash "$TMP9/scripts/fips-runtime-smoke.sh" --mode observe --output "$out11" \
  --namespace ztacore-system --expected-version v1.26.0 >/dev/null
python3 - <<'PY' "$out11"
import json,sys
d=json.load(open(sys.argv[1]))
socket_checks=[c for c in d['checks'] if c.get('id')=='spire-agent.workload-api.socket']
assert len(socket_checks)==1, socket_checks
assert socket_checks[0]['status']=='pass', socket_checks[0]
print('ok')
PY
