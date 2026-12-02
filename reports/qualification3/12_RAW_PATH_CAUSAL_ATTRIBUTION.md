# Raw path causal attribution

## Frozen Q2 design

- Direct raw control used Baton's renderer with **object** tool arguments.
- Baton raw uses the same renderer; the only known difference at the time was
  history representation.
- Prompt parity for multi-turn history was not fully established.

## Results

| Comparison | Delta | Confidence |
|---|---:|---|
| Baton raw vs Baton native | +16.25 pp (26/0) | Strong in sample |
| Baton raw vs direct raw object | +16.25 pp (27/1) | Strong vs frozen control |
| Encoded history vs object (80 tasks) | +17.5 pp (25 vs 11) | Controlled ablation |
| Baton raw vs encoded direct raw (80 tasks) | +16.25 pp (38 vs 25) | Strong vs encoded control |

## Interpretation

The raw advantage is not a simple transport effect. History serialization
explains a material part of it on the tested coding subset. A residual +16.25 pp
over encoded direct raw remains, but prompt parity was not proven, so the
residual cannot be assigned to Baton transport.

## Q3 additions

- Encoded history is now an explicit profile option, default object.
- It is not enabled in the frozen candidate.
- A byte-identical prompt equivalence matrix exists for object vs encoded; they
  differ (`8cff269b...` vs `17ede018...`), as expected.

## Confidence labels

- History effect: **STRONG EVIDENCE on Q2 80-task subset**, not universal.
- Baton transport residual: **UNRESOLVED**.
- Gateway-induced improvement: **not shown**.
