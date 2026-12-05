#!/usr/bin/env bash
# Service control for the benchmark arms. Gateways pinned to CPU 0; mock + loadgen to CPU 1.
# Usage: svc.sh start <arm> | stop <arm> | stopall | pid <arm>
set -u
R=/home/claude/research
V=$R/venv-litellm
LOG=$R/logs; mkdir -p $LOG
CLEAN_ENV=(env -i PATH=/usr/bin:/bin:$V/bin HOME=/tmp/gwhome LANG=C.UTF-8
  LITELLM_LOCAL_MODEL_COST_MAP=True LITELLM_MODE=PRODUCTION LITELLM_LOG=ERROR
  DISABLE_SCHEMA_UPDATE=True LITELLM_DONT_SHOW_FEEDBACK_BOX=True)
mkdir -p /tmp/gwhome
port_of() { case $1 in mock) echo 9000;; goref) echo 4100;; rust) echo 4200;; *) echo 4000;; esac; }
wait_port() { for i in $(seq 1 240); do curl -s -o /dev/null "http://127.0.0.1:$1/" && return 0; sleep 0.5; done; echo "timeout waiting $1"; return 1; }
start() {
  arm=$1; shift
  case $arm in
    mock)  taskset -c 1 $R/harness/bin/mock -addr 127.0.0.1:9000 >$LOG/mock.log 2>&1 & ;;
    goref) taskset -c 0 "${CLEAN_ENV[@]}" GOMAXPROCS=1 $R/harness/bin/goref -addr 127.0.0.1:4100 -routes $R/configs/goref_routes.json >$LOG/goref.log 2>&1 & ;;
    rust)  taskset -c 0 "${CLEAN_ENV[@]}" TOKIO_WORKER_THREADS=1 PORT=4200 HOST=127.0.0.1 LITELLM_CONFIG=$R/configs/rust_gateway.yaml RUST_LOG=warn $V/bin/litellm-gateway >$LOG/rust.log 2>&1 & ;;
    litellm_*) cfg=$R/configs/${arm#litellm_}.yaml
           taskset -c 0 "${CLEAN_ENV[@]}" "$@" $V/bin/litellm --config $cfg --host 127.0.0.1 --port 4000 --num_workers 1 >$LOG/$arm.log 2>&1 & ;;
  esac
  echo $! > $LOG/$arm.pid
  wait_port $(port_of $arm)
}
stop() { [ -f $LOG/$1.pid ] && { pkill -P $(cat $LOG/$1.pid) 2>/dev/null; kill $(cat $LOG/$1.pid) 2>/dev/null; rm -f $LOG/$1.pid; }; sleep 1; }
case $1 in
  start) shift; start "$@";;
  stop) stop $2;;
  stopall) for f in $LOG/*.pid; do [ -f "$f" ] && stop $(basename $f .pid); done; pkill -f 'bin/litellm' ; pkill -f harness/bin/ ; true;;
  pid) cat $LOG/$2.pid;;
esac
