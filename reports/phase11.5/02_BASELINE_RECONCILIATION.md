# Baseline reconciliation

Claude baseline `3c363a7`; our pre-integration `49bc1ec`. Production files are identical; only `benchmarks/agent/__pycache__/{gpu_agent_eval,sealed_tasks}.cpython-313.pyc` differ. Those generated files were removed from the integrated candidate.

The 14 patch commits were applied on a clean branch from `49bc1ec`; there were no source conflicts. The resulting production tree matches Claude's final tree except for our four independent fixes and the removed pycache files.
