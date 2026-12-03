# Known limitations and risks

```json
{
 "items": [
  "tool selector lacks live qualification and required-tool recall guard",
  "no provider tool-name translation; Gemini digit-prefixed names rejected",
  "no selective restoration/dependency implementation",
  "guided generation not integrated",
  "cache/compute/latency not measured",
  "race/fuzz/soak not run in this environment",
  "no container image",
  "full Windows test execution blocked by host policy"
 ]
}
```

Most important: no live Phase 14 qualification; selector recall/restoration incomplete; provider tool-name compatibility unresolved; no cache/compute or soak evidence; full test/race environment blocked; no container image.
