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
