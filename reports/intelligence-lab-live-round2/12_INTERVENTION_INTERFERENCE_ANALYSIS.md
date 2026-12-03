# Intervention interference analysis

- **JSON reminder + lexical pruning:** 23/24 vs lexical 23/24; one baseline success (N_lc00) became a failure. No benefit and a regression. Do not add reminder to catalog-only requests.
- **JSON reminder + field pruning:** 21/24 vs field 22/24; negative.
- **JSON reminder alone on large catalogs:** 9/24 vs 10/24; no benefit.
- **Normalization + JSON reminder:** not run as a combined live condition; normalization is response-side and reminder is request-side. The Stage C evidence already rejects the reminder.
- **Tool pruning + normalization:** not run on the same tool cohort. They target different surfaces; no additive claim.
- **Cache:** all tool pruning changes the prefix at every turn; no cached-token details were available. A production selector must measure cache loss, not only prompt-token reduction.
