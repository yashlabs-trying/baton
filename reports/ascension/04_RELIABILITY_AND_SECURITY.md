# Operation Ascension — reliability and security qualification (Priority One)

## 1. The twelve HTTP 502s

**Status unchanged: not attributed.** The historical tunnel and Baton logs
from the championship run live in the WSL `/tmp` of the user's PC, which this
environment cannot reach (UNC/WSL paths are refused by the device bridge).
The P0 classification stands: most probable cause is an upstream-path
disruption on the shared SSH tunnel, surfaced by Baton as
`502 backend_unreachable` and correctly not replayed. **The incident is not
claimed solved.**

## 2. Diagnostics (ASC-002) — qualified

| Requirement | Evidence |
|---|---|
| Every gateway 5xx leaves one record | `TestGatewayLogsUpstreamFailure` (stream + non-stream); repro502 run: 1,335 `request_failed` records = 1,150 (S2) + 185 (S3) failures exactly |
| No credentials, upstream addresses or prompts in the record | `TestFailureLogNeverCarriesCredentialsOrUpstreamText`: an upstream error with a live-looking key in message, URL userinfo, query string and `code`, plus a client bearer token — none appears in the log |
| Free-text upstream `error.code` never forwarded | **New defect found and fixed**: the transport scrubbed upstream `message` but forwarded `code` verbatim to clients and logs, so a provider echoing a key in `code` leaked it. Codes are now forwarded only when they are short identifiers (`TestUpstreamErrorCodeWithFreeTextIsNotForwarded`) |
| 4xx not logged as failures | `TestGatewayDoesNotLogClientErrorsAsFailures` |

## 3. Idle-connection default (ASC-003) — qualified with a scope change

| Requirement | Result |
|---|---|
| 4 s appropriate for the declared runtime | vLLM/SGLang/uvicorn close idle keep-alive at 5 s. repro502 S3 (bursty, 40 ms one-way delay): 90 s → 185/960 (19.3%) 502; 4 s → 0/960 |
| Explicit configuration wins | `TestIdleConnTimeoutDefaultsBySelfHostedRuntime` |
| Other providers not affected unnecessarily | **Changed in this phase**: all upstreams share one pool, so the 4 s default now applies only when *every* configured upstream is self-hosted; a hosted provider in `providers:` keeps the 90 s default (`TestIdleConnTimeoutDefaultSkippedForMixedHostedProviders`) |
| Churn | Under steady load no extra connections (S1: 32 connections for every arm). In bursty traffic the 4 s bound reconnects after each ≥4 s pause (S3: 960 vs 717 connections), but the upstream closes those connections at 5 s anyway, so the added churn is confined to pauses between 4 and 5 s; p50 461 ms vs 464 ms |

## 4. Dispatch certainty and replay (ASC-013) — qualified

| Requirement | Evidence |
|---|---|
| Dispatch reported accurately | repro502 S2: every failure carried `X-Baton-Dispatch: dispatched_unknown`; upstream-started counts show ~31 of them had started inference |
| Unknown execution never reported as non-execution | `TestGatewayUnknownExecutionNotReplayedEndToEnd`: an upstream that reads the full request then drops the connection → `502`, `dispatched_unknown`, 1 physical attempt, **exactly one** upstream execution |
| No unsafe replay | default `connection_replay: off`; existing transport tests (`TestP137UnknownDispatchNotRetried`, `TestP137LateCloseOnReusedConnNotReplayed`, `TestLabReplayCanDuplicateExecution`) pass; repro502 shows no amplification (upstream work equal across arms) |

## 5. Escape repair safety

See `03_INTELLIGENCE_RESEARCH_AND_EXPERIMENTS.md` §1: the previously shipped
opt-in correction changed 14 real multi-line files in the held-out corpus;
the narrowed rule changes none. It remains opt-in.

## 6. Remaining

- Original incident attribution needs the WSL logs or a re-run with
  `transport_trace: true` and a tunnel `-v` log.
- The pprof listener (`BATON_PPROF_ADDR`) refuses non-loopback addresses
  unless `BATON_PPROF_ALLOW_REMOTE=1`; profiles expose memory, so keep it off
  in production.
