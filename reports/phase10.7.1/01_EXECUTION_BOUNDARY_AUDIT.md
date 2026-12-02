# Execution boundary audit

Trusted: `agent_runner.py` inference loop, OpenAI client, `qual2_tools.py`, workspace initialization, `verifier.py` grading logic and result collection.

Untrusted: model-generated tool arguments, generated files, generated Python, process output.

Execution paths found in qual2:

- tool writes/reads: `agent_runner.execute_tool` → `safe_path` → workspace only;
- generated-code execution: `verifier.verify` file_function → `sandbox.run_python` → `prlimit` → bubblewrap → `/usr/bin/python3 -I`;
- grading: trusted verifier reads files after sandbox completion; it does not rely on model stdout.

No other generated-code subprocess path exists in the qual2 harness. Phase 6.5 scripts are outside the qualification harness.
