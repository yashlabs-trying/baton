# Transport reliability

- The lab stale-replay fix `9846f62` remains present: ambiguous replay is opt-in and documented as able to duplicate inference.
- Transport and gateway fault tests pass in the selected Linux suite.
- No live upstream fault matrix was run. Physical attempt accounting remains bounded by the shared transport/gateway ownership tests.
