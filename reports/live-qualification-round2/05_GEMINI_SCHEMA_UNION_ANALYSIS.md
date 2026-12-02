# Gemini schema union analysis

- Source tool: **ABLY_PUBLISH_PUSH_NOTIFICATION**.
- Original: `additionalProperties` under `push.fcm/web/apns` is a schema containing `anyOf` of string/integer/boolean/object/array.
- Baton Gemini path: `internal/compat/proto_gemini.go:cleanSchema` deletes `additionalProperties` entirely. The union and the value constraint disappear; the parent remains `type:object`.
- Classification: documented protocol approximation with **silent constraint loss**, not a name/required/property loss.
- Recommendation: strict policy should reject schemas whose `additionalProperties` is a schema (not bool) for Gemini, or emit an explicit warning/label. Do not claim preservation. `anyOf` cannot simply replace `oneOf` without semantic proof.
