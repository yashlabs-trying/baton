## What and why

<!-- What does this change do, and what problem does it solve? Link the issue. -->

## How it was tested

<!-- Commands you ran and what they showed. -->

## Checklist

- [ ] `make verify` passes (build, vet, tests, race detector) and `gofmt` reports nothing
- [ ] New behaviour has tests; parser/protocol changes have fixtures or fuzz coverage
- [ ] Hot-path changes include `make bench` results before and after
- [ ] New config keys have a default, validation, and an entry in `docs/configuration/reference.md`
- [ ] New features are off by default unless they are part of the core contract
- [ ] No prompt, completion, tool-argument or credential content in logs or metrics
- [ ] No new third-party dependency (or it was agreed in an issue first)
- [ ] Docs and `CHANGELOG.md` updated for user-visible changes
- [ ] Performance or correctness claims link to raw data and state setup and sample size
