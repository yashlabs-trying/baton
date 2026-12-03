#!/bin/bash
set -e
cd /mnt/c/Users/yashs/baton-intelligence-lab
rm -rf reports/intelligence-lab-live-round1
mkdir -p reports/intelligence-lab-live-round1
exec python3 tools/intelligence_lab/run_lab.py run --auth reports/intelligence-lab-live-round1-auth.json --plan reports/intelligence-lab-live-round1-plan.json reports/intelligence-lab-live-round1
