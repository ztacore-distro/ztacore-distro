#!/usr/bin/env bash
set -euo pipefail

MODE="strict"
OUTPUT="dist/fips-runtime-smoke.json"
NAMESPACE="ztacore-system"
EXPECTED_VERSION="v1.26.0"
TLS_TARGETS=()
TLS_TARGETS_FILES=()

while [[ $# -gt 0 ]]; do
  case "$1" in
    --mode) MODE="$2"; shift 2 ;;
    --output) OUTPUT="$2"; shift 2 ;;
    --namespace) NAMESPACE="$2"; shift 2 ;;
    --expected-version) EXPECTED_VERSION="$2"; shift 2 ;;
    --tls-target) TLS_TARGETS+=("$2"); shift 2 ;;
    --tls-targets-file) TLS_TARGETS_FILES+=("$2"); shift 2 ;;
    -h|--help) echo "usage: $0 [--mode strict|observe] [--output file] [--namespace ns] [--expected-version v1.26.0] [--tls-target [name=]host:port|[name=]pf:ns/svc:port]... [--tls-targets-file file]..."; exit 0 ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
mkdir -p "$(dirname "$OUTPUT")"
if [[ ${#TLS_TARGETS_FILES[@]} -gt 0 ]]; then
  for tf in "${TLS_TARGETS_FILES[@]}"; do
    if [[ -f "$tf" ]]; then
      while IFS= read -r line || [[ -n "$line" ]]; do
        line="${line%%#*}"
        line="$(echo "$line" | xargs)"
        [[ -z "$line" ]] && continue
        TLS_TARGETS+=("$line")
      done < "$tf"
    else
      echo "fips-runtime-smoke: WARN: tls targets file not found: $tf" >&2
    fi
  done
fi
TLS_TARGETS_CSV="$(IFS=,; echo "${TLS_TARGETS[*]-}")"
export TLS_TARGETS_CSV ROOT_DIR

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
tls_targets_csv=os.environ.get('TLS_TARGETS_CSV','')
tls_targets=[t.strip() for t in tls_targets_csv.split(',') if t.strip()]
for idx, tls_target in enumerate(tls_targets):
    component_name='tls-endpoint'
    target_spec=tls_target
    if '=' in tls_target and not tls_target.startswith('pf:'):
        maybe_name, maybe_target = tls_target.split('=',1)
        if maybe_name and (':' in maybe_target):
            component_name, target_spec = maybe_name, maybe_target
    safe=target_spec.replace(':','_').replace('/','_').replace('=','_')
    probe_out=os.path.join(os.path.dirname(out), f'fips-tls-probe-{safe}.json' if len(tls_targets)>1 else 'fips-tls-probe.json')
    if target_spec.startswith('pf:'):
        pf_spec = target_spec[3:]  # ns/svc:port
        check_id=f'tls.{component_name}.{safe}' if component_name!='tls-endpoint' else f'tls.{safe}'
        cmd=['bash',os.path.join(os.environ.get('ROOT_DIR','.'),'scripts/fips-tls-probe.sh'),'--port-forward',pf_spec,'--output',probe_out,'--component',component_name,'--id',check_id]
        subprocess.run(cmd, capture_output=True, text=True)
        try:
            td=json.load(open(probe_out))
            td['component']=td.get('component',component_name)
            td.setdefault('id', check_id)
            checks.append(td)
            results.append({'name':td.get('id',f'tls-endpoint-{idx}'),'status':td.get('status','not_observed')})
        except Exception:
            checks.append({'id':check_id,'component':component_name,'level':'L2','expected':'TLS probe via port-forward','observed':'probe failed','status':'not_observed','reason':'probe output unreadable'})
            results.append({'name':check_id,'status':'not_observed'})
    elif ':' in target_spec:
        host,port=target_spec.rsplit(':',1)
        check_id=f'tls.{component_name}.{host}.{port}' if component_name!='tls-endpoint' else f'tls.{host}.{port}'
        cmd=['bash',os.path.join(os.environ.get('ROOT_DIR','.'),'scripts/fips-tls-probe.sh'),'--host',host,'--port',port,'--output',probe_out,'--component',component_name,'--id',check_id]
        subprocess.run(cmd, capture_output=True, text=True)
        try:
            td=json.load(open(probe_out))
            td['component']=td.get('component',component_name)
            td.setdefault('id', check_id)
            checks.append(td)
            results.append({'name':td.get('id',f'tls-endpoint-{idx}'),'status':td.get('status','not_observed')})
        except Exception:
            checks.append({'id':check_id,'component':component_name,'level':'L2','expected':'TLS probe','observed':'probe failed','status':'not_observed','reason':'probe output unreadable','target':{'host':host,'port':int(port)}})
            results.append({'name':check_id,'status':'not_observed'})
    else:
        checks.append({'id':f'tls.invalid.{idx}','component':component_name,'level':'L2','expected':'[name=]host:port or [name=]pf:ns/svc:port','observed':tls_target,'status':'fail','reason':'invalid --tls-target format, expected [name=]host:port or [name=]pf:ns/svc:port'})
        results.append({'name':f'tls.invalid.{idx}','status':'fail'})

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
