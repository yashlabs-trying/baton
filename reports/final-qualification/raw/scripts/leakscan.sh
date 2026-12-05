#!/bin/bash
# credential leakage scan across every gateway log and trace written during qualification
cd /workspace/fq
echo "canary hits in logs:"; grep -l "CANARY" logs/*.log || echo "none"
echo "Authorization/Bearer values in baton logs:"; grep -ho "Bearer [A-Za-z0-9._-]*" logs/baton_*.log | sort | uniq -c || true
grep -c '"tok-\|sk-CANARY\|tenant2\|"local"' logs/baton_*.log
echo "transport_trace sample:"; grep -m2 -h "transport" logs/baton_transparent.log | cut -c1-400
echo "request_failed sample:"; grep -m3 -h "request_failed" logs/baton_*.log | cut -c1-500
