#!/usr/bin/env bash
set -euo pipefail

MODE="strict"
OUTPUT="dist/fips-runtime-smoke.json"
NAMESPACE="ztacore-system"
EXPECTED_VERSION="v1.26.0"
TLS_TARGET=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --mode) MODE="$2"; shift 2 ;;
    --output) OUTPUT="$2"; shift 2 ;;
    --namespace) NAMESPACE="$2"; shift 2 ;;
    --expected-version) EXPECTED_VERSION="$2"; shift 2 ;;
    --tls-target) TLS_TARGET="$2"; shift 2 ;;
    -h|--help) echo "usage: $0 [--mode strict|observe] [--output file] [--namespace ns] [--expected-version v1.26.0] [--tls-target host:port]"; exit 0 ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
mkdir -p "$(dirname "$OUTPUT")"
export TLS_TARGET ROOT_DIR

components=(classification-labeler policy-evidence-collector spire-trust-bundle-sync)
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

python3 - "$OUTPUT" "$MODE" "$NAMESPACE" "$EXPECTED_VERSION" "${components[@]}" <<'PY'
import json, subprocess, sys, datetime, os
out, mode, ns, expected, *components = sys.argv[1:]
checks=[]
results=[]
for comp in components:
    pod_line = subprocess.run(["kubectl","get","pods","-n",ns,"-o","name"], capture_output=True, text=True)
    raw=[p.strip() for p in pod_line.stdout.splitlines() if p.strip()]
    pods=[]
    for p in raw:
        name=p.split('/',1)[1] if p.startswith('pod/') else p.split()[0]
        if name.startswith(f"{comp}-"):
            pods.append(name)
    status='fail'
    observed='pod not found'
    if pods:
        logs = subprocess.run(["kubectl","logs","-n",ns,pods[0],"--tail=200"], capture_output=True, text=True)
        txt=logs.stdout + logs.stderr
        has_marker='FIPS runtime status' in txt and 'fips.enabled' in txt
        has_version=expected in txt or f'fips.version\":\"{expected}\"' in txt or f"fips.version={expected}" in txt
        if has_marker and has_version:
            status='pass'
            observed='fips marker present'
        elif has_marker:
            status='fail'
            observed='fips marker present but expected version missing'
        else:
            status='fail'
            observed='fips marker missing'
    checks.append({"id":f"{comp}.runtime.fips","component":comp,"level":"L2","expected":expected,"observed":observed,"status":status})
    results.append({"name":comp,"status":status})
tls_target=os.environ.get('TLS_TARGET','')
if tls_target and ':' in tls_target:
    host,port=tls_target.rsplit(':',1)
    probe_out=os.path.join(os.path.dirname(out),'fips-tls-probe.json')
    subprocess.run(['bash',os.path.join(os.environ.get('ROOT_DIR','.'),'scripts/fips-tls-probe.sh'),'--host',host,'--port',port,'--output',probe_out], capture_output=True, text=True)
    try:
        td=json.load(open(probe_out))
        td['component']='tls-endpoint'
        checks.append(td)
        results.append({'name':'tls-endpoint','status':td.get('status','not_observed')})
    except Exception:
        checks.append({'id':'tls.probe','component':'tls-endpoint','level':'L2','expected':'TLS probe','observed':'probe failed','status':'not_observed','reason':'probe output unreadable'})
        results.append({'name':'tls-endpoint','status':'not_observed'})

summary={"pass":0,"fail":0,"unknown":0,"not_observed":0,"not_applicable":0}
for r in results:
    summary[r['status']]=summary.get(r['status'],0)+1
report={
  "schemaVersion":1,
  "generatedAt":datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat().replace('+00:00','Z'),
  "mode":mode,
  "namespace":ns,
  "disclaimer":"This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.",
  "components":results,
  "checks":checks,
  "summary":summary,
}
with open(out,'w',encoding='utf-8') as f:
    json.dump(report,f,indent=2,sort_keys=True); f.write('\n')
print(f"fips-runtime-smoke: wrote {out}")
if mode=='strict' and summary.get('fail',0)>0:
    raise SystemExit(1)
PY
