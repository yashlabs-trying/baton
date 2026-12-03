#!/bin/bash
# mkconf.sh OUT ADDR BASEURL [extra yaml appended under backend:]
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../../.." && pwd)
sed -e "s#__ADDR__#$2#" -e "s#__BASEURL__#$3#" -e "s#__PROFILES__#$ROOT/profiles/models#" "$HERE/baton_fixture.yaml.tmpl" >"$1"
if [ $# -ge 4 ]; then
  python3 -I - "$1" "$4" <<'PY'
import sys
p, extra = sys.argv[1], sys.argv[2]
s = open(p).read().replace('  timeout: 600s\n', '  timeout: 600s\n' + ''.join('  ' + l + '\n' for l in extra.split(';')))
open(p, 'w').write(s)
PY
fi
