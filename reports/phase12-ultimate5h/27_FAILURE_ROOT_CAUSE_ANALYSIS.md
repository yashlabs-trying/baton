# Failure root-cause analysis

Confirmed: A/D strict-schema generation produced literal-backslash syntax failures; a direct schema removal and production MASI both yielded 15/16. E/F effective inputs matched. Fresh failures were dominated by invented undeclared tools and task/model limitations; escape/general were floor-limited. Cache-routing and LiteLLM remain unresolved because the experiment was single-backend and LiteLLM was unavailable.
