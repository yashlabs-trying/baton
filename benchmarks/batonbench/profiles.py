"""Benchmark profiles and acceptance gates.

Thresholds are frozen before a qualification run. Do not edit them after
observing results for the same run.
"""

from __future__ import annotations

PROFILES = {
    "local": {
        "description": "Fast development profile: mock backend, CPU only, no GPU.",
        "max_minutes": 20,
        "gpu_required": False,
        "perf_requests": 300,
        "concurrency_levels": [1, 10, 50],
        "concurrency_total": 300,
        "partitions": ["dev"],
        "suites": ["protocol", "agent", "recovery", "reliability", "security", "performance"],
        # The Python mock cannot isolate gateway CPU from a second hop under the
        # GIL, so sequential RPS is informational locally and gated only with a
        # real backend.
        "apply_rps_gate": False,
    },
    "qualification": {
        "description": "Comparative qualification: shared real backend, all competitors.",
        "max_minutes": 300,
        "target_minutes": 280,
        "gpu_active_minutes": 90,
        "perf_requests": 1000,
        "concurrency_levels": [1, 10, 50, 100, 250],
        "concurrency_total": 1000,
        "partitions": ["dev", "qualification"],
        "suites": ["protocol", "agent", "recovery", "reliability", "security", "performance"],
        "apply_rps_gate": True,
    },
    "championship": {
        "description": "Large-scale sealed evaluation. Not executed in this development session.",
        "max_minutes": 900,
        "perf_requests": 5000,
        "concurrency_levels": [1, 10, 50, 100, 250, 500, 1000],
        "concurrency_total": 5000,
        "partitions": ["dev", "qualification", "sealed"],
        "suites": ["protocol", "agent", "recovery", "reliability", "security", "performance"],
        "apply_rps_gate": True,
    },
}

# Frozen non-inferiority margins (local mock, prospective).
GATES = {
    "gateway_p50_overhead_ms_max": 1.0,
    "gateway_p95_overhead_ms_max": 5.0,
    "throughput_ratio_min": 0.8,
    # Local verdicts treat an overhead between 1x and 2x the p50 gate as
    # INCONCLUSIVE, because the mock adds a full request to a GIL-bound server.
    # Qualification/championship always apply the gates literally.
    "local_mock_tolerance_multiplier": 2.0,
    "agent_success_not_worse_than_direct": True,
    "recovery_regressions_max": 0,
    "security_failures_max": 0,
    "reliability_failures_max": 0,
}

VERDICT_VALUES = ("GO", "CONDITIONAL GO", "NO GO", "INCONCLUSIVE", "NOT TESTED")
