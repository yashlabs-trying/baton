#!/usr/bin/env bash
# Functional/integrity matrix: one row per (arm, mode, stream). Usage: functional.sh <armname> <port>
arm=$1; port=$2; out=results/functional/$arm.jsonl; : > $out
for mode in ok tool ptool ptool_noindex ptool_interleave badargs notdone midrst e429 e500 e503 rst; do
 for s in false true; do
  curl -s -X POST http://127.0.0.1:9000/reset >/dev/null
  flag=""; [ $s = true ] && flag="-stream"
  r=$(timeout 90 harness/bin/loadgen -url http://127.0.0.1:$port/v1/chat/completions -model $mode $flag -tools -n 2 -timeout 30s 2>/dev/null)
  att=$(curl -s http://127.0.0.1:9000/stats)
  python3 -c "
import json,sys
r=json.loads(sys.argv[1]); a=json.loads(sys.argv[2])
print(json.dumps({'arm':sys.argv[3],'mode':sys.argv[4],'stream':sys.argv[5]=='true','status':r['status'],'errors':r['errors'],'finish':r['finish'],'saw_done':r['saw_done'],'tool':r['tool'],'upstream_attempts':sum(a['attempts'].values()),'lat_p50':r['lat_ms']['p50']}))" "$r" "$att" $arm $mode $s >> $out
 done
done
echo wrote $out
