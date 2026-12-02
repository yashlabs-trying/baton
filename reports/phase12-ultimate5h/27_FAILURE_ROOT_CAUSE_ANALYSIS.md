# Failure root-cause analysis

Primary blocker: GPU SSH endpoint refused; no runtime identity or inference. Secondary blockers: Composio has zero connected accounts, so no real external workflow; LiteLLM/Bifrost was not installed; no GPU cache/cancellation measurements. Hosted tool calling itself worked across five models with exact Direct/Baton equivalence.
