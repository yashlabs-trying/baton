# Architectural complexity report

Added ~2 new files for Gemini schema and Responses engine, one small protocol extension decoder, config field, error headers. No new dependency. No second transport/recovery loop. Provider definitions 115 (106 unique), one new experimental Responses provider. Binary Linux 19,209,940 B vs 19,167,033 B (+42,907 B, +0.22%). Modules unchanged at 28.

Largest complexity trade-off is strict Gemini rejection (382/1,000 schemas), which reduces provider breadth; approximation policy is deferred.
