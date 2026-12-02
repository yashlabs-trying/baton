# Long-session memory soak

The Phase 11 soak test is opt-in (`BATON_SOAK=1`) and was skipped in the normal suite. The table is hard-capped and the unit test measures the per-entry budget; a full 10/50/100/500-turn and thousands-of-session soak was **NOT RUN**. No unbounded table growth was found in code review.
