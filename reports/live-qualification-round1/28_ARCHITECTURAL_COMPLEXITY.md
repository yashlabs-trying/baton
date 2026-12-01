# Architectural complexity

The live evidence does not justify adding an MCP or tool-execution subsystem to Baton. Baton's gateway-only boundary kept the comparison clean. The strict unknown-field policy is a deliberate validation cost with an interoperability price. Provider auth specs assume native provider auth (x-api-key/x-goog-api-key), which does not match AICredits Bearer semantics; an adapter/config seam would be required, not a new protocol engine.
