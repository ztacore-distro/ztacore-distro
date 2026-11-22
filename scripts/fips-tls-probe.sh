#!/usr/bin/env bash
set -euo pipefail

# FIPS-approved TLS policy (Go Cryptographic Module v1.26.0 / NIST SP 800-52r2 aligned).
# This is a best-effort probe policy; it does not constitute FIPS 140-3 certification.
ALLOWED_PROTOCOLS=("TLSv1.2" "TLSv1.3")
ALLOWED_CIPHERS=(
  "TLS_AES_128_GCM_SHA256"
  "TLS_AES_256_GCM_SHA384"
  "TLS_AES_128_CCM_SHA256"
  "TLS_AES_128_CCM_8_SHA256"
  "ECDHE-ECDSA-AES128-GCM-SHA256"
  "ECDHE-ECDSA-AES256-GCM-SHA384"
  "ECDHE-RSA-AES128-GCM-SHA256"
  "ECDHE-RSA-AES256-GCM-SHA384"
  "AES128-GCM-SHA256"
  "AES256-GCM-SHA384"
)

HOST="127.0.0.1"
PORT="443"
OUTPUT="dist/fips-tls-probe.json"
SERVERNAME=""
COMPONENT="tls-endpoint"
CHECK_ID=""

usage() {
  cat <<'USAGE'
usage: fips-tls-probe.sh [--host HOST] [--port PORT] [--output FILE] [--servername NAME] [--component NAME] [--id ID]

Best-effort read-only TLS probe. Emits JSON with protocol/cipher observation and
status: pass|fail|unknown|not_observed. Unavailable tools/endpoints are not_observed.
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --host) HOST="$2"; shift 2 ;;
    --port) PORT="$2"; shift 2 ;;
    --output) OUTPUT="$2"; shift 2 ;;
    --servername) SERVERNAME="$2"; shift 2 ;;
    --component) COMPONENT="$2"; shift 2 ;;
    --id) CHECK_ID="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown arg: $1" >&2; usage >&2; exit 2 ;;
  esac
done

mkdir -p "$(dirname "$OUTPUT")"

status="not_observed"
reason="openssl or endpoint unavailable"
protocol=""
cipher=""

has_value() {
  local needle="$1"; shift
  local v
  for v in "$@"; do
    if [[ "$v" == "$needle" ]]; then return 0; fi
  done
  return 1
}

if command -v openssl >/dev/null 2>&1; then
  args=(s_client -connect "$HOST:$PORT" -brief)
  if [[ -n "$SERVERNAME" ]]; then args+=( -servername "$SERVERNAME" ); fi
  out=$(printf '' | timeout 5 openssl "${args[@]}" 2>&1 || true)
  protocol=$(printf '%s\n' "$out" | sed -n 's/.*Protocol.*: *//p' | head -1 | tr -d '\r')
  cipher=$(printf '%s\n' "$out" | sed -n 's/.*Cipher.*: *//p' | head -1 | tr -d '\r')

  if [[ -n "$protocol" || -n "$cipher" ]]; then
    proto_ok=0
    cipher_ok=0
    if [[ -n "$protocol" ]] && has_value "$protocol" "${ALLOWED_PROTOCOLS[@]}"; then proto_ok=1; fi
    if [[ -n "$cipher" ]] && has_value "$cipher" "${ALLOWED_CIPHERS[@]}"; then cipher_ok=1; fi

    if [[ $proto_ok -eq 1 && $cipher_ok -eq 1 ]]; then
      status="pass"
      reason="protocol/cipher match configured FIPS allowlist"
    elif [[ -z "$protocol" || -z "$cipher" ]]; then
      status="unknown"
      reason="incomplete TLS observation; protocol or cipher missing"
    else
      status="fail"
      reason="protocol/cipher outside configured FIPS allowlist"
    fi
  else
    status="not_observed"
    reason="no TLS protocol/cipher observed"
  fi
fi

export FIPS_TLS_OUTPUT="$OUTPUT"
export FIPS_TLS_STATUS="$status"
export FIPS_TLS_REASON="$reason"
export FIPS_TLS_PROTOCOL="$protocol"
export FIPS_TLS_CIPHER="$cipher"
export FIPS_TLS_HOST="$HOST"
export FIPS_TLS_PORT="$PORT"
export FIPS_TLS_COMPONENT="$COMPONENT"
export FIPS_TLS_ID="${CHECK_ID:-tls.${HOST}.${PORT}}"
export FIPS_TLS_ALLOWED_PROTOCOLS="$(IFS=,; echo "${ALLOWED_PROTOCOLS[*]}")"
export FIPS_TLS_ALLOWED_CIPHERS="$(IFS=,; echo "${ALLOWED_CIPHERS[*]}")"

python3 - <<'PY'
import json, os, datetime
out = os.environ["FIPS_TLS_OUTPUT"]
d = {
    "component": os.environ["FIPS_TLS_COMPONENT"],
    "id": os.environ["FIPS_TLS_ID"],
    "level": "L2",
    "expected": "TLSv1.2+ with FIPS-approved cipher allowlist",
    "observed": f"{os.environ['FIPS_TLS_PROTOCOL']} {os.environ['FIPS_TLS_CIPHER']}".strip(),
    "status": os.environ["FIPS_TLS_STATUS"],
    "reason": os.environ["FIPS_TLS_REASON"],
    "protocol": os.environ["FIPS_TLS_PROTOCOL"],
    "cipher": os.environ["FIPS_TLS_CIPHER"],
    "target": {
        "host": os.environ["FIPS_TLS_HOST"],
        "port": int(os.environ["FIPS_TLS_PORT"]),
    },
    "policy": {
        "allowedProtocols": [p for p in os.environ["FIPS_TLS_ALLOWED_PROTOCOLS"].split(",") if p],
        "allowedCiphers": [c for c in os.environ["FIPS_TLS_ALLOWED_CIPHERS"].split(",") if c],
    },
    "generatedAt": datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
}
with open(out, "w", encoding="utf-8") as f:
    json.dump(d, f, indent=2, sort_keys=True)
    f.write("\n")
print(out)
PY
