# Provider compatibility corrections

**Unresolved.** Phase 3.5 found Gemini rejecting tool names beginning with digits. No global renaming or silent mapping was introduced. The production gateway still forwards authorized tool names; provider-specific reversible translation is not implemented. This is a documented limitation, not a fix.
