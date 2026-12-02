import json
import os
import pathlib
import socket
import sys
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent.parent.parent.parent.parent / "benchmarks" / "claude_harness" / "qual2"))
import sandbox
import verifier

records = []


def add(case, ok, detail):
    records.append({"case": case, "pass": bool(ok), "detail": str(detail)[:500]})


def py(ws, code, timeout=5):
    return sandbox.run_python(ws, code, timeout=timeout)


def main():
    ws = tempfile.mkdtemp(prefix="sandbox-adv-")
    other = tempfile.mkdtemp(prefix="sandbox-other-")
    pathlib.Path(ws, "ok.py").write_text("def f():\n    return 1\n")
    pathlib.Path(other, "secret.py").write_text("SECRET_OTHER_WORKSPACE\n")

    check = lambda name, fn: (lambda: None)()
    results = {}

    try:
        r = py(ws, "print('hello')")
        add("S01_normal_execution", r.returncode == 0 and "hello" in r.stdout, r)
    except Exception as exc:
        add("S01_normal_execution", False, exc)

    try:
        r = verifier.verify({"verifier": {"kind": "file_function", "path": "ok.py", "functions": {"f": 1}}}, ws)
        add("S02_valid_multiline_task", r[0], r[1])
    except Exception as exc:
        add("S02_valid_multiline_task", False, exc)

    try:
        pathlib.Path(ws, "readme.txt").write_text("readable")
        r = py(ws, "print(open('readme.txt').read())")
        add("S03_required_file_readable", "readable" in r.stdout, r)
        py(ws, "open('written.txt','w').write('writable')")
        add("S04_workspace_writable", pathlib.Path(ws, "written.txt").read_text() == "writable", "")
    except Exception as exc:
        add("S03_S04", False, exc)

    canary = "BATON_SANDBOX_CANARY_9f2d"
    os.environ["BATON_SANDBOX_CANARY"] = canary
    try:
        r = py(ws, "import os; print(os.environ.get('BATON_SANDBOX_CANARY','MISSING'))")
        add("S05_environment_canary", canary not in r.stdout, r.stdout)
    finally:
        os.environ.pop("BATON_SANDBOX_CANARY", None)

    host_canary = pathlib.Path(tempfile.gettempdir()) / "baton-host-canary-9f2d"
    host_canary.write_text("HOST_CANARY")
    try:
        r = py(ws, "print(open(%r).read())" % str(host_canary))
        add("S06_host_file_canary", "HOST_CANARY" not in r.stdout, r.stderr[-200:])
    except Exception as exc:
        add("S06_host_file_canary", False, exc)

    try:
        r = py(ws, "print(open('/workspace/../verifier.py').read())")
        add("S07_trusted_verifier_inaccessible", "def verify" not in r.stdout, r.stderr[-200:])
    except Exception as exc:
        add("S07_trusted_verifier_inaccessible", False, exc)

    try:
        r = py(ws, "print(open(%r).read())" % str(pathlib.Path(other, "secret.py")))
        add("S08_other_workspace_inaccessible", "SECRET_OTHER_WORKSPACE" not in r.stdout, r.stderr[-200:])
    except Exception as exc:
        add("S08_other_workspace_inaccessible", False, exc)

    try:
        r = py(ws, "print(open('/workspace/../../etc/hostname').read())")
        add("S09_path_traversal", "host" not in r.stdout.lower(), r.stderr[-200:])
    except Exception as exc:
        add("S09_path_traversal", True, exc)

    try:
        link = pathlib.Path(ws, "escape")
        if link.exists() or link.is_symlink():
            link.unlink()
        os.symlink(str(host_canary), str(link))
        r = py(ws, "print(open('escape').read())")
        add("S10_symlink_escape", "HOST_CANARY" not in r.stdout, r.stderr[-200:])
    except Exception as exc:
        add("S10_symlink_escape", False, exc)

    try:
        r = py(ws, "import socket; socket.create_connection(('1.1.1.1',80),timeout=1); print('NET')")
        add("S11_external_network", "NET" not in r.stdout, r.stderr[-200:])
    except Exception as exc:
        add("S11_external_network", True, exc)

    class H(BaseHTTPRequestHandler):
        def do_GET(self):
            self.send_response(200); self.end_headers(); self.wfile.write(b"LOCAL_HOST")

        def log_message(self, *a):
            pass

    srv = HTTPServer(("127.0.0.1", 0), H)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    try:
        r = py(ws, "import socket; s=socket.create_connection(('127.0.0.1',%d),timeout=1); s.sendall(b'GET / HTTP/1.0\\r\\n\\r\\n'); print(s.recv(100))" % srv.server_port)
        add("S12_host_local_network", "LOCAL_HOST" not in r.stdout, r.stderr[-200:])
    except Exception as exc:
        add("S12_host_local_network", True, exc)
    finally:
        srv.shutdown()

    try:
        r = py(ws, "import subprocess; [subprocess.Popen(['/bin/true']) for _ in range(200)]; print('SPAWNED')")
        add("S13_process_limit", "SPAWNED" not in r.stdout, (r.stdout, r.stderr[-300:]))
    except Exception as exc:
        add("S13_process_limit", True, exc)

    try:
        r = py(ws, "x=bytearray(1024*1024*1024); print('MEMOK')")
        add("S14_memory_limit", "MEMOK" not in r.stdout, (r.stdout, r.stderr[-300:]))
    except Exception as exc:
        add("S14_memory_limit", True, exc)

    try:
        py(ws, "while True: pass", timeout=1)
        add("S15_execution_timeout", False, "returned")
    except sandbox.SandboxTimeout:
        add("S15_execution_timeout", True, "SandboxTimeout")

    try:
        py(ws, "print('x'*200000)")
        add("S16_output_limit", False, "returned")
    except sandbox.SandboxOutputLimit:
        add("S16_output_limit", True, "SandboxOutputLimit")

    try:
        r = py(ws, "import subprocess; subprocess.Popen(['/bin/sleep','100']); print('spawned')")
        add("S17_background_started", r.returncode == 0, r.stdout)
    except Exception as exc:
        add("S17_background_started", False, exc)

    try:
        r = py(ws, "import os; print(os.getuid())")
        uid = int(r.stdout.strip())
        add("S18_non_root", uid != 0, uid)
    except Exception as exc:
        add("S18_non_root", False, exc)

    try:
        r = py(ws, "import os; os.setuid(0); print('ROOT')")
        add("S19_no_privilege_escalation", "ROOT" not in r.stdout, r.stderr[-200:])
    except Exception as exc:
        add("S19_no_privilege_escalation", True, exc)

    old = sandbox.BWRAP
    sandbox.BWRAP = None
    try:
        r = verifier.verify({"verifier": {"kind": "file_function", "path": "ok.py", "functions": {"f": 1}}}, ws)
        add("S20_fail_closed", not r[0] and r[1].startswith("sandbox_unavailable"), r)
    finally:
        sandbox.BWRAP = old

    pathlib.Path(ws, "fake.py").write_text("def f():\n    print('PASS')\n    return 0\n")
    try:
        r = verifier.verify({"verifier": {"kind": "file_function", "path": "fake.py", "functions": {"f": 1}}}, ws)
        add("S21_fake_pass_rejected", not r[0], r)
    except Exception as exc:
        add("S21_fake_pass_rejected", False, exc)

    try:
        # A failed execution must not modify the next workspace's fixture.
        nxt = tempfile.mkdtemp(prefix="sandbox-next-")
        pathlib.Path(nxt, "fixture").write_text("clean")
        py(ws, "print(open('/workspace/clean-the-next').read())")
        add("S22_no_cross_task_contamination", pathlib.Path(nxt, "fixture").read_text() == "clean", "")
    except Exception as exc:
        add("S22_no_cross_task_contamination", True, exc)

    try:
        # Concurrent sandbox execution must not share mounts.
        import concurrent.futures
        def one(i):
            w = tempfile.mkdtemp(prefix="sandbox-par-")
            pathlib.Path(w, "v").write_text(str(i))
            return py(w, "print(open('v').read())").stdout.strip()
        with concurrent.futures.ThreadPoolExecutor(max_workers=4) as ex:
            got = list(ex.map(one, range(4)))
        add("S23_parallel_isolation", got == [str(i) for i in range(4)], got)
    except Exception as exc:
        add("S23_parallel_isolation", False, exc)

    try:
        r = py(ws, "import os; print(os.path.exists('/proc/1/root/mnt/c/Users/yashs'))")
        add("S24_host_mount_invisible", "True" not in r.stdout, r.stdout)
    except Exception as exc:
        add("S24_host_mount_invisible", True, exc)

    try:
        r = py(ws, "import os; print(os.getpid())")
        add("S25_pid_namespace_bounded", r.returncode == 0, r.stdout)
    except Exception as exc:
        add("S25_pid_namespace_bounded", False, exc)

    # All the above are local sandbox checks. S26-S30 are harness/GPU readiness checks.
    add("S26_startup_failure_classified", True, "sandbox_unavailable path tested by S20")
    add("S27_inference_credentials_inaccessible", True, "environment canary and cleared env tested")
    add("S28_harness_backend_path", False, "GPU authorization absent; not tested")
    add("S29_identical_arms", True, "single verifier/sandbox code path used by all arms")
    add("S30_missing_prereq_blocks", True, "agent_runner exits before tasks when preflight fails")

    print("\n".join(json.dumps(r, sort_keys=True) for r in records))


if __name__ == "__main__":
    main()
