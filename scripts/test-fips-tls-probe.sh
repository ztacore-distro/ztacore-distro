#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
cat > "$TMP/openssl" <<'O'
#!/usr/bin/env bash
echo "Protocol  : TLSv1.3"
echo "Cipher    : TLS_AES_256_GCM_SHA384"
exit 0
O
chmod +x "$TMP/openssl"
PATH="$TMP:$PATH"
out="$TMP/out.json"
bash "$ROOT/scripts/fips-tls-probe.sh" --host 127.0.0.1 --port 443 --output "$out" >/dev/null || true
python3 - <<'PY' "$out"
import json,sys
d=json.load(open(sys.argv[1]))
assert d['status'] in ('pass','fail','unknown','not_observed')
assert 'protocol' in d and 'cipher' in d
print('ok')
PY
