# Cross-gateway affinity

Claude used process-local `maphash` seeds for session and prefix-group keys, so independent gateway processes could not agree on rendezvous placement. The integrated candidate uses deterministic FNV-based `SessionKey`, `PrefixGroupKey`, and shape hashes.

Independent keyprobe run in two separate processes produced byte-identical session key, prefix key, tool hash and prefix hash (diff exit 0). This fixes the local determinism defect; actual multi-gateway routing remains untested.
