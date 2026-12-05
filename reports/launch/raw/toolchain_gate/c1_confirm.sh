#!/usr/bin/env bash
# Targeted confirmation of the gateway-only c=1 point: go1.24.13 build vs go1.26.11 build
# of the same Go code, 10 interleaved repetitions (ABBA), same mock, same config.
set -uo pipefail
G=/tmp/gate126; B=$G/bin; R=/tmp/c1confirm.jsonl; : > $R
export BATON_VERIFY_TOKEN=c1-confirm-token
cd /tmp/wt

$B/mockvllm -addr 127.0.0.1:19300 > /tmp/c1mock.log 2>&1 & MP=$!; sleep 0.5
for rep in $(seq 10); do
  order="rc1 final"; [ $((rep % 2)) = 0 ] && order="final rc1"
  for b in $order; do
    $B/baton-$b -config $G/perf_$b.yaml > /tmp/c1_$b.log 2>&1 & BP=$!
    for _ in $(seq 100); do curl -s -o /dev/null http://127.0.0.1:19310/healthz && break; sleep 0.1; done
    $B/loadgen -url http://127.0.0.1:19310/v1/chat/completions -body $G/b_small.json -c 1 -d 10s -warmup 1s \
      -label "$b/small/c1/r$rep" -H "Authorization: Bearer $BATON_VERIFY_TOKEN" >> $R
    kill $BP; wait $BP 2>/dev/null
  done
done
kill $MP
python3 - <<'PY'
import json,statistics as st
rows=[json.loads(l) for l in open('/tmp/c1confirm.jsonl')]
a=[r['rps'] for r in rows if r['label'].startswith('rc1/')]; b=[r['rps'] for r in rows if r['label'].startswith('final/')]
pa=[r['p50_ms'] for r in rows if r['label'].startswith('rc1/')]; pb=[r['p50_ms'] for r in rows if r['label'].startswith('final/')]
fa=sum(r.get('failed',0) for r in rows)
print(json.dumps({"n":len(a),"rc1_go1_24_13_median_rps":st.median(a),"final_go1_26_11_median_rps":st.median(b),"ratio":st.median(b)/st.median(a),
 "rc1_range":[min(a),max(a)],"final_range":[min(b),max(b)],"rc1_p50_median":st.median(pa),"final_p50_median":st.median(pb),"failed":fa},indent=1))
PY
