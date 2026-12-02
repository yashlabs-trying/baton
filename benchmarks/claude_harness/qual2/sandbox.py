"""Fail-closed Linux sandbox for generated benchmark code.

The inference harness runs on the host or in the GPU container. Generated
Python is executed only through bubblewrap with a private mount, PID, IPC, UTS
and network namespace, a minimal environment and explicit resource limits.
There is no unrestricted fallback.
"""
import os
import selectors
import shutil
import signal
import subprocess
import time
from dataclasses import dataclass

BWRAP = shutil.which("bwrap")
PRLIMIT = shutil.which("prlimit")
PYTHON = shutil.which("python3") or "/usr/bin/python3"

MAX_MEMORY_BYTES = 512 * 1024 * 1024
MAX_PROCESSES = 64
MAX_CPU_SECONDS = 10
MAX_WALL_SECONDS = 12
MAX_OUTPUT_BYTES = 64 * 1024


class SandboxUnavailable(RuntimeError):
    pass


class SandboxViolation(RuntimeError):
    pass


class SandboxTimeout(RuntimeError):
    pass


class SandboxOutputLimit(RuntimeError):
    pass


@dataclass
class Result:
    returncode: int
    stdout: str
    stderr: str


def available():
    return bool(BWRAP and PRLIMIT and os.path.exists(PYTHON))


def configuration():
    return {
        "implementation": "bubblewrap",
        "bwrap": BWRAP,
        "prlimit": PRLIMIT,
        "python": PYTHON,
        "memory_bytes": MAX_MEMORY_BYTES,
        "processes": MAX_PROCESSES,
        "cpu_seconds": MAX_CPU_SECONDS,
        "wall_seconds": MAX_WALL_SECONDS,
        "output_bytes": MAX_OUTPUT_BYTES,
        "network": "unshare-net",
        "user_namespace": "unshare-all",
        "environment": "cleared, minimal PATH/HOME/TMPDIR/LANG/PYTHONHASHSEED",
    }


def _base_command(workspace):
    if not available():
        raise SandboxUnavailable("bubblewrap, prlimit or python3 is unavailable")
    if not os.path.isdir(workspace):
        raise SandboxUnavailable("workspace does not exist")
    cmd = [
        PRLIMIT,
        "--as=%d" % MAX_MEMORY_BYTES,
        "--cpu=%d" % MAX_CPU_SECONDS,
        "--nofile=64",
        "--",
        BWRAP,
        "--die-with-parent",
        "--new-session",
        "--unshare-all",
        "--unshare-net",
        "--clearenv",
        "--setenv", "PATH", "/usr/bin:/bin",
        "--setenv", "HOME", "/workspace",
        "--setenv", "TMPDIR", "/tmp",
        "--setenv", "LANG", "C.UTF-8",
        "--setenv", "PYTHONHASHSEED", "0",
        "--setenv", "PYTHONDONTWRITEBYTECODE", "1",
        "--ro-bind", "/usr", "/usr",
        "--ro-bind", "/lib", "/lib",
        "--ro-bind", "/bin", "/bin",
        "--bind", workspace, "/workspace",
        "--chdir", "/workspace",
        "--tmpfs", "/tmp",
        "--proc", "/proc",
        "--dev", "/dev",
        "--cap-drop", "ALL",
    ]
    if os.path.exists("/lib64"):
        cmd += ["--ro-bind", "/lib64", "/lib64"]
    if os.path.exists("/etc/ld.so.cache"):
        cmd += ["--ro-bind", "/etc/ld.so.cache", "/etc/ld.so.cache"]
    return cmd


def _kill(proc):
    try:
        os.killpg(proc.pid, signal.SIGKILL)
    except ProcessLookupError:
        pass
    try:
        proc.kill()
    except ProcessLookupError:
        pass
    try:
        proc.wait(timeout=2)
    except Exception:
        pass


def run_python(workspace, code, timeout=MAX_WALL_SECONDS):
    """Execute Python source inside the sandbox. Raises on any policy failure."""
    if not available():
        raise SandboxUnavailable("secure sandbox unavailable")
    cmd = _base_command(workspace) + [PRLIMIT, "--nproc=%d" % MAX_PROCESSES, "--", PYTHON, "-I", "-c", code]
    proc = subprocess.Popen(
        cmd,
        stdin=subprocess.DEVNULL,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        start_new_session=True,
        env={"PATH": "/usr/bin:/bin", "LANG": "C.UTF-8"},
    )
    sel = selectors.DefaultSelector()
    sel.register(proc.stdout, selectors.EVENT_READ, "stdout")
    sel.register(proc.stderr, selectors.EVENT_READ, "stderr")
    chunks = {"stdout": bytearray(), "stderr": bytearray()}
    total = 0
    deadline = time.monotonic() + min(timeout, MAX_WALL_SECONDS)
    try:
        while sel.get_map():
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                _kill(proc)
                raise SandboxTimeout("sandbox wall deadline exceeded")
            for key, _ in sel.select(timeout=remaining):
                data = os.read(key.fd, 4096)
                if not data:
                    sel.unregister(key.fileobj)
                    continue
                total += len(data)
                if total > MAX_OUTPUT_BYTES:
                    _kill(proc)
                    raise SandboxOutputLimit("sandbox output limit exceeded")
                chunks[key.data].extend(data)
        proc.wait(timeout=MAX_WALL_SECONDS)
    finally:
        sel.close()
        try:
            proc.stdout.close()
            proc.stderr.close()
        except Exception:
            pass
    return Result(
        returncode=proc.returncode,
        stdout=chunks["stdout"].decode("utf-8", "replace"),
        stderr=chunks["stderr"].decode("utf-8", "replace"),
    )


def preflight():
    """Return (ok, detail). Never falls back to host execution."""
    if not available():
        return False, "bubblewrap/prlimit/python3 unavailable"
    try:
        r = run_python(os.getcwd(), "print('sandbox-ok')", timeout=5)
    except Exception as exc:
        return False, "%s: %s" % (type(exc).__name__, exc)
    if r.returncode != 0 or r.stdout.strip() != "sandbox-ok":
        return False, "sandbox self-test failed: rc=%s stdout=%r stderr=%r" % (r.returncode, r.stdout[:200], r.stderr[:200])
    return True, "sandbox-ok"
