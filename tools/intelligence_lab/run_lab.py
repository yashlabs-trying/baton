#!/usr/bin/env python3
"""Launcher: python3 -I tools/intelligence_lab/run_lab.py <command> ... (see lab/cli.py)."""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import cli  # noqa: E402

sys.exit(cli.main(sys.argv[1:]) or 0)
