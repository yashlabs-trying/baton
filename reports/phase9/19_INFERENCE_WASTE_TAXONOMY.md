# Inference waste taxonomy

Q2 failed tasks: 43?67% of tokens by arm. Largest categories: import/execution failure and invalid JSON; both model/verifier-driven. Gateway-controllable: invalid tool calls (rejected), retry amplification, duplicate schema tokens, avoidable full re-encode. Not gateway-controllable: wrong code/reasoning. Do not count all failed tokens as avoidable.
