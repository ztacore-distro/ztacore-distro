#!/usr/bin/env bash
set -euo pipefail

MODE="strict"
OUTPUT="dist/fips-runtime-smoke.json"
NAMESPACE="ztacore-system"
SPIRE_NS="spire"
EXPECTED_VERSION="v1.26.0"
FIPS_BINARY=""
TLS_TARGETS=()
TLS_TARGETS_FILES=()
UPSTREAM_COMPONENTS=()

while [[ $# -gt 0 ]]; do
  case "$1" in
    --mode) MODE="$2"; shift 2 ;;
    --output) OUTPUT="$2"; shift 2 ;;
    --namespace) NAMESPACE="$2"; shift 2 ;;
    --spire-namespace) SPIRE_NS="$2"; shift 2 ;;
    --expected-version) EXPECTED_VERSION="$2"; shift 2 ;;
    --fips-binary) FIPS_BINARY="$2"; shift 2 ;;
    --tls-target) TLS_TARGETS+=("$2"); shift 2 ;;
    --tls-targets-file) TLS_TARGETS_FILES+=("$2"); shift 2 ;;
    --upstream-component) UPSTREAM_COMPONENTS+=("$2"); shift 2 ;;
    -h|--help) echo "usage: $0 [--mode strict|observe] [--output file] [--namespace ns] [--spire-namespace ns] [--expected-version v1.26.0] [--fips-binary path] [--tls-target [name=]host:port|[name=]pf:ns/svc:port]... [--tls-targets-file file]... [--upstream-component name=namespace[:pod-prefix]]..."; exit 0 ;;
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
UPSTREAM_COMPONENTS_CSV="$(IFS=,; echo "${UPSTREAM_COMPONENTS[*]-}")"
export TLS_TARGETS_CSV UPSTREAM_COMPONENTS_CSV ROOT_DIR FIPS_BINARY SPIRE_NS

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
        marker_seen = False
        marker_enabled = False
        marker_version = ''
        for line in txt.splitlines():
            if 'FIPS runtime status' not in line or 'fips.enabled' not in line:
                continue
            marker_seen = True
            enabled = None
            if '"fips.enabled":true' in line or 'fips.enabled=true' in line:
                enabled = True
            elif '"fips.enabled":false' in line or 'fips.enabled=false' in line:
                enabled = False
            version = ''
            for pat in [f'"fips.version":"{expected}"', f'fips.version={expected}', f'fips.version":"{expected}"']:
                if pat in line:
                    version = expected
                    break
            if version == '':
                # capture any observed version value best-effort
                for key in ['"fips.version":"', 'fips.version=']:
                    if key in line:
                        rest = line.split(key,1)[1]
                        if key.startswith('"'):
                            version = rest.split('"',1)[0]
                        else:
                            version = rest.split()[0].rstrip(',}')
                        break
            if enabled is True and version == expected:
                marker_enabled = True
                marker_version = version
                break
            if enabled is not None and marker_version == '':
                marker_version = version
            if enabled is True:
                marker_enabled = True
        if marker_enabled and marker_version == expected:
            status='pass'
            observed='fips marker present'
        elif marker_seen and marker_enabled:
            status='fail'
            observed=f'fips marker present but expected version missing (observed {marker_version!r})'
        elif marker_seen:
            status='fail'
            observed=f'fips marker present but not enabled or version mismatch (observed {marker_version!r})'
        else:
            status='fail'
            observed='fips marker missing'
    checks.append({"id":f"{comp}.runtime.fips","component":comp,"level":"L2","expected":expected,"observed":observed,"status":status})
    results.append({"name":comp,"status":status})
    checks.append({"id":f"{comp}.runtime.tls-observability","component":"operator-tls-observability","level":"L2","expected":"explicit TLS endpoint observation","observed":"no custom TLS endpoint in operator entrypoint","status":"not_observed","reason":"Operator exposes no custom TLS server; cluster-level TLS probes are authoritative"})
fips_status='not_observed'
fips_observed=''
fips_bin=os.environ.get('FIPS_BINARY','')
if fips_bin and os.path.isfile(fips_bin):
    try:
        proc=subprocess.run([fips_bin,'version','--json'],capture_output=True,text=True,timeout=60)
        if proc.returncode != 0:
            fips_status='fail'
            fips_observed=f'CLI exit {proc.returncode}'
        else:
            data=json.loads(proc.stdout)
            fips_enabled=data.get('fipsEnabled') is True
            fips_version=data.get('fipsVersion')
            fips_observed=fips_version if isinstance(fips_version,str) else json.dumps(data)
            fips_status='pass' if (fips_enabled and fips_version==expected) else 'fail'
    except Exception:
        fips_status='fail'
        fips_observed='unparseable'
checks.append({"id":"ztactl.runtime.fips","component":"ztactl","level":"L2","expected":expected,"observed":fips_observed,"status":fips_status})
results.append({"name":"ztactl","status":fips_status})
upstream_csv=os.environ.get('UPSTREAM_COMPONENTS_CSV','')
upstream_specs=[u.strip() for u in upstream_csv.split(',') if u.strip()]
for spec in upstream_specs:
    # format: name=namespace[:pod-prefix]
    if '=' not in spec:
        checks.append({"id":f"upstream.{spec}.runtime","component":spec,"level":"L2","expected":"name=namespace[:pod-prefix]","observed":spec,"status":"fail","reason":"invalid --upstream-component format"})
        results.append({"name":spec,"status":"fail"})
        continue
    name, rest = spec.split('=',1)
    if ':' in rest:
        uns, pod_prefix = rest.split(':',1)
    else:
        uns, pod_prefix = rest, name
    pod_line = subprocess.run(["kubectl","get","pods","-n",uns,"-o","name"], capture_output=True, text=True)
    raw=[p.strip() for p in pod_line.stdout.splitlines() if p.strip()]
    pods=[]
    for p in raw:
        pname=p.split('/',1)[1] if p.startswith('pod/') else p.split()[0]
        if pname.startswith(pod_prefix):
            pods.append(pname)
    if not pods:
        checks.append({"id":f"{name}.runtime.presence","component":name,"level":"L2","expected":f"pod prefix {pod_prefix} in ns {uns}","observed":"pod not found","status":"not_observed","reason":"upstream component not deployed or not observable"})
        results.append({"name":name,"status":"not_observed"})
    else:
        checks.append({"id":f"{name}.runtime.presence","component":name,"level":"L2","expected":f"upstream pod running with vetted FIPS-capable image/provenance","observed":f"pod present: {pods[0]}","status":"unknown","reason":"upstream component present; owned FIPS runtime marker not applicable, vendor/probe validation required"})
        results.append({"name":name,"status":"unknown"})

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

spire_probe_out=os.path.join(os.path.dirname(out), 'fips-spire-svid-probe.json')
spire_probe_cmd=[os.path.join(os.environ.get('ROOT_DIR','.'),'scripts/fips-spire-svid-probe.sh'),'--namespace',os.environ.get('SPIRE_NS','spire'),'--output',spire_probe_out]
spire_probe_data=None
try:
    probe_proc=subprocess.run(spire_probe_cmd, capture_output=True, text=True, timeout=60)
    if probe_proc.returncode==0:
        with open(spire_probe_out, encoding='utf-8') as pf:
            spire_probe_data=json.load(pf)
except Exception:
    spire_probe_data=None
if spire_probe_data is not None:
    for c in spire_probe_data.get('checks', []):
        c.setdefault('status','not_observed')
        checks.append(c)
        results.append({'name':c.get('id','spire-agent.workload-api.socket'),'status':c['status']})
else:
    c={'id':'spire-agent.workload-api.socket','component':'spire-agent','level':'L2','expected':'SPIRE agent workload API socket','observed':'probe failed','status':'not_observed','reason':'probe unavailable'}
    checks.append(c)
    results.append({'name':c['id'],'status':'not_observed'})
if not any(c.get('id')=='spire-agent.workload-api.socket' for c in checks):
    c={'id':'spire-agent.workload-api.socket','component':'spire-agent','level':'L2','expected':'SPIRE agent workload API socket','observed':'probe returned no checks','status':'not_observed','reason':'probe returned no checks'}
    checks.append(c)
    results.append({'name':c['id'],'status':'not_observed'})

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
