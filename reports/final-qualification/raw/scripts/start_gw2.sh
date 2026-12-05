#!/bin/bash
cd /workspace/fq; export BATON_SALT_KEY=fq-salt-key-0123456789abcdef0123456789abcdef
for n in baton_idle90 baton_salt baton_dead baton_limits; do pkill -f "conf/$n.yaml"; nohup bin/baton -config conf/$n.yaml > logs/$n.log 2>&1 & done
sleep 3; for p in 18006 18007; do curl -s -m3 -o /dev/null -w "$p %{http_code}\n" -H "Authorization: Bearer local" 127.0.0.1:$p/v1/models; done
for p in 18008 18009; do curl -s -m3 -o /dev/null -w "$p %{http_code}\n" -H "Authorization: Bearer tok-CANARY-7f3a9c" 127.0.0.1:$p/v1/models; done
