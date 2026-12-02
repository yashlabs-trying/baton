# Trusted verifier integrity

The verifier remains outside the sandbox. Generated Python cannot see or modify `verifier.py` (S07). A generated file that prints `PASS` but returns the wrong value is rejected (S21). The verdict is derived by the trusted process from actual file content/behavior, never from model statements or stdout.

For `file_function`, the only untrusted execution is the bounded sandbox subprocess; its output is parsed as JSON and compared with the frozen expected functions. Other verifier kinds read files directly in the trusted process and do not execute generated code.
