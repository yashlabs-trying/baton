# Experimental integrity

- Frozen source `c30a255`; no production code changed; git clean before and after.
- Reused Round 1 budget controller, catalog, schemas and agent results.
- Round 2 budget: ?12 planned dispatch / ?15 authorized. Actual wallet delta **?0.14**.
- AICredits balance: 194.4834 -> 194.3417 INR; total usage 0.053027 USD.
- Native adapter tests used a local auth-only bridge because AICredits expects Bearer while Baton's Anthropic/Gemini specs use native headers. The bridge rewrites auth only; outbound bodies were captured.
- No secrets in repo/reports. Credentials read from the Round 1 temp env only.
- One direct Anthropic tool attempt used OpenAI-shaped tools and returned 400; corrected to Anthropic tools and rerun. Both preserved; the corrected run is the comparison.
