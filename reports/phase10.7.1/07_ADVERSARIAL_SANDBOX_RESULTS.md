# Adversarial sandbox results

`evidence/adversarial_test_results.jsonl`: **29 pass, 1 not tested, 0 fail**.

Passing: normal execution, valid multiline task, required read/write, env canary absent, host file and verifier inaccessible, other workspace inaccessible, path traversal and symlink escape blocked, external and host-local network blocked, process/memory limits, timeout, output bound, background start, non-root, no privilege escalation, fail-closed, fake PASS rejection, cross-task/parallel isolation, host mount invisible, PID namespace, startup-failure classification, credential isolation, identical-arm sandbox, missing-prerequisite block.

S28 (harness can reach its authorized inference backend) is **NOT TESTED** because no GPU/backend was authorized.
