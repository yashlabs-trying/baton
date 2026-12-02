# MASI production binding correction

**Commit:** `fix(backend): forward raw body when model override equals requested model` (first Phase 11 commit; separately identifiable, 11 production lines).

## Root cause

`cmd/gateway/main.go` passes `profile.BackendModel` as `ModelOverride`. `OpenAIBackend.ForwardsRawBody` was `len(RawBody)>0 && modelOverride=="" && req.Model==b.model`, so any non-empty override disabled raw forwarding even when it equalled the requested model. `applySchemaIntelligence` requires `ForwardsRawBody` and abstained (`not_passthrough_path`); the backend re-encoded from the IR. Arm E in Phase 10.7 worked only because its profile copy had `backend_model: ""`. The existing MASI tests used `fwdMock`, which always returns true, so the defect was invisible to the suite.

## Fix

```go
if len(req.RawBody) == 0 || req.Model != b.model { return false }   // identity check unchanged
return b.modelOverride == "" || b.modelOverride == req.Model         // override only blocks when it would change "model"
```

Preserved: backend model identity (`req.Model == backend.model`), override behaviour (any request whose model differs from the override is re-encoded with the override), immutable client bytes (MASI edits a copy; the backend never mutates `RawBody`), original-schema enforcement (unchanged), runtime matching (`Name()` and profile/template checks unchanged). **Not broadened:** alias requests (`default`, `baton`, profile id when different) still re-encode and MASI still abstains — tested.

## Verification against recorded live evidence

`tools/phase11/masi_binding_replay` builds the gateway like `main.go` (real `OpenAIBackend`, `ModelOverride=profile.BackendModel`, **unmodified** production `profiles/models/qwen2.5-7b-instruct-awq/profile.yaml`, Arm E's YAML), replays the 16 unique historical first-turn client requests captured in Arm A, captures outbound bytes at a stand-in server that answers with the recorded live Arm E response.

| | MASI outcome | byte-equal live Arm F | byte-equal live Arm E | byte-equal live Arm D | HTTP 200 |
|---|---|---|---|---|---|
| Before fix | abstained 16/16 (`not_passthrough_path`) | 0/16 | 1/16* | **16/16** | 16/16 |
| After fix | applied 16/16 | **16/16** | **16/16** | 0/16 | 16/16 |

\*One recorded Arm E row was itself a re-encoded request. The before-fix row reproduces live Arm D exactly, which validates the replay harness: offline Baton reproduces the live wire bytes of both arms.

Tests (both fail on the old code): `TestRawBodyForwardingWithIdentityOverride`, `TestMASIActivatesWithProductionBackendModel`, plus `TestMASIAbstainsWhenModelRewriteRequired`.

## Residual interactions

- Regeneration on a MASI-applied request now forwards the transformed body with `tool_choice: "required"` patched in; that combination has no model evidence (MASI's evidence covers `tool_choice: auto`). Regeneration is off by default; keep it off with MASI until tested.
- A GPU re-run of the production profile on the historical partition (H11-5) is still required before promotion.
