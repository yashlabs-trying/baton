#!/bin/bash
cd /mnt/c/Users/yashs/baton || exit 1
for f in configs/*.yaml; do
  if ! /tmp/batonctl configcheck -config "$f" >/dev/null; then
    echo "FAIL $f"
  fi
done
echo configs-ok
