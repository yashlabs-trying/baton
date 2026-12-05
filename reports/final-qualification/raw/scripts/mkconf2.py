#!/usr/bin/env python3
"""Extra Baton configs for Phases F/G (derived from conf/baton_transparent.yaml)."""
import re
D = "/workspace/fq/conf"; base = open(f"{D}/baton_transparent.yaml").read()
canary_auth = base.replace('token: "local"', 'token: "tok-CANARY-7f3a9c"').replace('token: "tenant2"', 'token: "tok-CANARY-t2-55e1"')
def w(name, txt): open(f"{D}/{name}.yaml", "w").write(txt)
w("baton_idle90", base.replace("18002", "18006").replace("  timeout: 600s\n", "  timeout: 600s\n  idle_conn_timeout: 90s\n"))
w("baton_salt", base.replace("18002", "18007").replace("  connection_replay:", "  cache_isolation: {mode: tenant, key_env: BATON_SALT_KEY}\n  connection_replay:"))
w("baton_dead", canary_auth.replace("18002", "18008").replace("http://127.0.0.1:8000", "http://127.0.0.1:8999")
  .replace("  timeout: 600s\n", "  timeout: 600s\n  api_key: sk-CANARY-upstream-91b2\n"))
w("baton_limits", canary_auth.replace("18002", "18009").replace("  timeout: 600s\n", "  timeout: 3s\n  api_key: sk-CANARY-upstream-91b2\n")
  .replace("max_concurrent_per_tenant: 256", "max_concurrent_per_tenant: 2"))
print("ok")
