# Independent architecture audit

The new features keep one request lifecycle: the gateway observes execution at admission, optional MASI runs before dispatch, a Pool implements the existing Backend interface, and the existing attempt/validation/delivery path is unchanged. Context observation is advisory and does not rewrite history (except MASI's authorized schema splice).

State is bounded: a fixed-capacity sharded affinity table (~121 B plus our completion-sequence field), per-replica atomics, and tenant salt memoization. No new dependency or service was added.

Main design risk remains that cache residency is inferred from placement and previous usage, not observed KV events. The code labels estimates as estimates.
