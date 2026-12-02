# Model catalog and pricing

- 560 models returned by `GET /api/models`.
- Wallet: 200.00 INR before, 194.48 after; total usage 0.0517 USD.
- Selected: Gemini 2.5 Flash-Lite (?9.7e-6 in / ?3.88e-5 out per token), Claude Haiku 5.5, DeepSeek v3.2, GPT-6 Luna, Claude Sonnet 5.5, Mistral Small (no tool support at AICredits).
- AICredits returns `usage.cost` in INR for many models; Baton's normalized response drops this field, so Baton cost is estimated from catalog rates.
- Full snapshot: `evidence/pricing_snapshot.json`; catalog: `evidence/model_catalog.json`.
