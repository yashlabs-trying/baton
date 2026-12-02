# Architectural complexity

Production delta from baseline: 15 non-test files, +1,564/?36 lines (net +1,528), no new dependency. Claude reported +1,486 net; our fixes add approximately 42 net lines. Added state is bounded; no new service, transport or inference runtime. The dominant complexity is the new affinity table/pool plus the existing multi-pass JSON path; the latter is unchanged.
