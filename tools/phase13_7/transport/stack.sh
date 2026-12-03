#!/bin/bash
# Start one isolated fault stack:  upstream(uvicorn) <- ssh -L tunnel (WAN delay) <- client/gateway
# Usage: stack.sh NAME UPPORT TUNPORT KEEPALIVE DELAY_MS [FAULT]
# Requires a local sshd on 127.0.0.1:2222 accepting $SSHDIR/clientkey.
set -euo pipefail
NAME=$1 UP=$2 TUN=$3 KA=$4 DELAY=$5 FAULT=${6:-none}
HERE=$(cd "$(dirname "$0")" && pwd)
PY=${PY:-/home/claude/p13/litellm-venv/bin/python}
SSHDIR=${SSHDIR:-/home/claude/p137/ssh}
RUN=${RUN:-/home/claude/p137/run}
mkdir -p "$RUN"
"$PY" -I "$HERE/upstream.py" --port "$UP" --keepalive "$KA" --fault "$FAULT" >"$RUN/$NAME.upstream.log" 2>&1 &
echo $! >"$RUN/$NAME.upstream.pid"
if [ "$DELAY" != "none" ]; then
  ssh -N -o ExitOnForwardFailure=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile="$SSHDIR/kh" \
      -o ServerAliveInterval=0 -i "$SSHDIR/clientkey" -E "$RUN/$NAME.tunnel.log" -v \
      -o "ProxyCommand=python3 -I $HERE/delayproxy.py 127.0.0.1 2222 $DELAY" \
      -L "$TUN:127.0.0.1:$UP" -p 2222 root@127.0.0.1 &
  echo $! >"$RUN/$NAME.tunnel.pid"
fi
sleep 2
