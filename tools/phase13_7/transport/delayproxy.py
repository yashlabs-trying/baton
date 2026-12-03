#!/usr/bin/env python3
"""ssh ProxyCommand that adds a fixed one-way delay in both directions.

Usage: ssh -o ProxyCommand="python3 -I delayproxy.py HOST PORT DELAY_MS" ...

It emulates WAN latency on the SSH transport so an `ssh -L` tunnel to a
local server behaves like the Phase 13.6 tunnel to a remote GPU pod: data,
channel EOF and channel close all arrive DELAY_MS later, in order.
Half-close is propagated after the same delay.
"""
import collections
import os
import socket
import sys
import threading
import time


def pump(read, write, close_write, delay):
    q = collections.deque()
    cv = threading.Condition()
    done = [False]

    def reader():
        while True:
            try:
                b = read()
            except OSError:
                b = b""
            with cv:
                q.append((time.monotonic() + delay, b))
                cv.notify()
            if not b:
                return

    def writer():
        while True:
            with cv:
                while not q:
                    cv.wait()
                due, b = q.popleft()
            wait = due - time.monotonic()
            if wait > 0:
                time.sleep(wait)
            if not b:
                close_write()
                done[0] = True
                return
            try:
                write(b)
            except OSError:
                return

    t1 = threading.Thread(target=reader, daemon=True)
    t2 = threading.Thread(target=writer, daemon=True)
    t1.start()
    t2.start()
    return t2


def main():
    host, port, delay_ms = sys.argv[1], int(sys.argv[2]), float(sys.argv[3])
    delay = delay_ms / 1000.0
    s = socket.create_connection((host, port))
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    stdin, stdout = sys.stdin.buffer.raw, sys.stdout.buffer.raw

    def out_write(b):
        mv = memoryview(b)
        while mv:
            n = stdout.write(mv)
            mv = mv[n:]

    def out_close():
        try:
            os.close(stdout.fileno())
        except OSError:
            pass

    def sock_close():
        try:
            s.shutdown(socket.SHUT_WR)
        except OSError:
            pass

    a = pump(lambda: stdin.read(65536), s.sendall, sock_close, delay)
    b = pump(lambda: s.recv(65536), out_write, out_close, delay)
    a.join()
    b.join()


if __name__ == "__main__":
    main()
