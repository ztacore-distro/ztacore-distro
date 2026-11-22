#!/usr/bin/env bash
set -euo pipefail
HOST="127.0.0.1"; PORT="443"; OUTPUT="dist/fips-tls-probe.json"; SERVERNAME=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --host) HOST="$2"; shift 2;;
    --port) PORT="$2"; shift 2;;
    --output) OUTPUT="$2"; shift 2;;
    --servername) SERVERNAME="$2"; shift 2;;
    *) shift;;
  esac
done
mkdir -p "$(dirname "$OUTPUT")"
status="not_observed"; reason="openssl or endpoint unavailable"; protocol=""; cipher=""
if command -v openssl >/dev/null 2>&1; then
  args=(s_client -connect "$HOST:$PORT" -brief)
  if [[ -n "$SERVERNAME" ]]; then args+=( -servername "$SERVERNAME" ); fi
  out=$(printf '' | timeout 5 openssl "${args[@]}" 2>&1 || true)
  protocol=$(printf '%s\n' "$out" | sed -n 's/.*Protocol.*: *//p' | head -1 | tr -d '\r')
  cipher=$(printf '%s\n' "$out" | sed -n 's/.*Cipher.*: *//p' | head -1 | tr -d '\r')
  if [[ -n "$protocol" || -n "$cipher" ]]; then
    status="unknown"; reason="tls observed; FIPS cipher policy evaluation not enforced in this probe"
    if [[ "$protocol" == "TLSv1.3" || "$protocol" == "TLSv1.2" ]]; then status="unknown"; fi
  else
    status="not_observed"; reason="no TLS protocol/cipher observed"
  fi
fi
python3 - "$OUTPUT" "$status" "$reason" "$protocol" "$cipher" "$HOST" "$PORT" <<'PY'
import json,sys,datetime
out,status,reason,protocol,cipher,host,port=sys.argv[1:]
d={"component":"tls-endpoint","id":f"tls.{host}.{port}","level":"L2","expected":"TLS1.2+/FIPS-approved cipher","observed":f"{protocol} {cipher}".strip(),"status":status,"reason":reason,"protocol":protocol,"cipher":cipher,"target":{"host":host,"port":int(port)},"generatedAt":datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat().replace('+00:00','Z')}
open(out,'w').write(json.dumps(d,indent=2,sort_keys=True)+'\n')
print(out)
PY
